package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	wsIdleTimeout = 75 * time.Second
	maxWSMessage  = 16 * 1024
)

type bridgeServer struct {
	mouse      inputController
	input      *inputDispatcher
	httpServer *http.Server
	static     http.Handler
	upgrader   websocket.Upgrader

	controllerSlot chan struct{}

	clientsMu sync.Mutex
	clients   map[*websocket.Conn]struct{}
}

func newBridgeServer(m inputController) (*bridgeServer, error) {
	sub, err := fs.Sub(embeddedStatic, "static")
	if err != nil {
		return nil, err
	}
	s := &bridgeServer{
		mouse:          m,
		input:          newInputDispatcher(m),
		static:         newStaticServer(sub),
		clients:        make(map[*websocket.Conn]struct{}),
		controllerSlot: make(chan struct{}, 1),
	}
	s.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     wsOriginAllowed,
	}
	return s, nil
}

func (s *bridgeServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWS)
	mux.HandleFunc("/api/info", s.handleInfo)
	mux.HandleFunc("/health", s.handleHealth)
	mux.Handle("/", s.static)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "fullscreen=(self), wake-lock=(self)")
		h.Set("Content-Security-Policy",
			"default-src 'self'; connect-src 'self' ws: wss:; "+
				"img-src 'self' data:; style-src 'self' 'unsafe-inline'; "+
				"script-src 'self'; base-uri 'none'; form-action 'none'; "+
				"frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func wsOriginAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func (s *bridgeServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("ok\n"))
}

func (s *bridgeServer) handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	info := s.mouse.Info()
	writeJSON(w, http.StatusOK, map[string]any{
		"name":    appName,
		"version": appVersion,
		"screen":  info.Screen,
		"cursor":  info.Cursor,
		"input":   info.Input,
		"clients": s.clientCount(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

type clientMessage struct {
	Type             string          `json:"type"`
	X                *float64        `json:"x"`
	Y                *float64        `json:"y"`
	Dx               *int            `json:"dx"`
	Dy               *int            `json:"dy"`
	Button           *int            `json:"button"`
	Action           string          `json:"action"`
	Code             string          `json:"code"`
	Repeat           bool            `json:"repeat"`
	Delta            int             `json:"delta"`
	Horizontal       bool            `json:"horizontal"`
	T                json.RawMessage `json:"t"`
	Viewport         json.RawMessage `json:"viewport"`
	DevicePixelRatio float64         `json:"devicePixelRatio"`
}

func (s *bridgeServer) handleWS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.claimController() {
		s.rejectBusy(w, r)
		return
	}
	defer s.releaseController()

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.addClient(conn)
	pressed := make(map[int]bool)
	pressedKeys := make(map[string]bool)
	limiter := newInputRateLimiter()
	defer func() {
		for code := range pressedKeys {
			s.input.Send(inputEvent{kind: inputKey, code: code})
		}
		for button := range pressed {
			s.input.Send(inputEvent{kind: inputButton, button: button})
		}
		s.removeClient(conn)
		_ = conn.Close()
	}()

	conn.SetReadLimit(maxWSMessage)
	info := s.mouse.Info()
	if err := s.writeJSON(conn, map[string]any{
		"type":    "welcome",
		"name":    appName,
		"version": appVersion,
		"screen":  info.Screen,
		"input":   info.Input,
	}); err != nil {
		return
	}

	for {
		_ = conn.SetReadDeadline(time.Now().Add(wsIdleTimeout))
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if mt != websocket.TextMessage {
			continue
		}
		var msg clientMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			_ = s.writeJSON(conn, map[string]any{"type": "error", "message": "invalid JSON"})
			continue
		}
		if isInputMessage(msg.Type) && !limiter.allow() {
			continue
		}
		if err := s.handleClientMessage(conn, &msg, pressed, pressedKeys); err != nil {
			_ = conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseUnsupportedData, err.Error()),
				time.Now().Add(2*time.Second),
			)
			return
		}
	}
}

func (s *bridgeServer) handleClientMessage(conn *websocket.Conn, msg *clientMessage, pressed map[int]bool, pressedKeys map[string]bool) error {
	switch msg.Type {
	case "ping":
		return s.writeJSON(conn, map[string]any{"type": "pong", "t": msg.T})
	case "hello":
		info := s.mouse.Info()
		return s.writeJSON(conn, map[string]any{
			"type":    "hello",
			"screen":  info.Screen,
			"input":   info.Input,
			"clients": s.clientCount(),
		})
	case "key":
		if msg.Action != "down" && msg.Action != "up" {
			return s.sendError(conn, "invalid key action")
		}
		code := strings.TrimSpace(msg.Code)
		if _, ok := keyInfoFor(code); !ok {
			return s.sendError(conn, "unsupported key code")
		}
		down := msg.Action == "down"
		if s.input.Send(inputEvent{kind: inputKey, code: code, down: down, repeat: msg.Repeat}) {
			if down {
				pressedKeys[code] = true
			} else {
				delete(pressedKeys, code)
			}
		}
		return nil
	case "key_reset":
		for code := range pressedKeys {
			s.input.Send(inputEvent{kind: inputKey, code: code})
			delete(pressedKeys, code)
		}
		return nil
	case "move":
		x, y, ok := coordinates(msg)
		if !ok {
			return s.sendError(conn, "invalid coordinates")
		}
		s.input.Send(inputEvent{kind: inputMove, x: x, y: y})
		return nil
	case "move_rel":
		if msg.Dx == nil || msg.Dy == nil {
			return s.sendError(conn, "invalid relative movement")
		}
		dx := max(-4000, min(4000, *msg.Dx))
		dy := max(-4000, min(4000, *msg.Dy))
		if dx != 0 || dy != 0 {
			s.input.Send(inputEvent{kind: inputRelative, dx: dx, dy: dy})
		}
		return nil
	case "button":
		if msg.Button == nil || *msg.Button < 0 || *msg.Button > 4 {
			return s.sendError(conn, "invalid button")
		}
		if msg.Action != "down" && msg.Action != "up" {
			return s.sendError(conn, "invalid button action")
		}
		button := *msg.Button
		down := msg.Action == "down"
		hasCoordinates := msg.X != nil || msg.Y != nil
		x, y, pointOK := coordinates(msg)
		if hasCoordinates && !pointOK {
			return s.sendError(conn, "invalid coordinates")
		}
		ev := inputEvent{
			kind:     inputButton,
			button:   button,
			down:     down,
			x:        x,
			y:        y,
			hasPoint: hasCoordinates && pointOK,
		}
		if s.input.Send(ev) {
			if down {
				pressed[button] = true
			} else {
				delete(pressed, button)
			}
		}
		return nil
	case "wheel":
		hasCoordinates := msg.X != nil || msg.Y != nil
		x, y, pointOK := coordinates(msg)
		if hasCoordinates && !pointOK {
			return s.sendError(conn, "invalid coordinates")
		}
		delta := max(-1200, min(1200, msg.Delta))
		if delta != 0 {
			s.input.Send(inputEvent{
				kind:       inputWheel,
				x:          x,
				y:          y,
				hasPoint:   hasCoordinates && pointOK,
				delta:      delta,
				horizontal: msg.Horizontal,
			})
		}
		return nil
	default:
		return s.sendError(conn, fmt.Sprintf("unknown type %q", msg.Type))
	}
}

func coordinates(msg *clientMessage) (float64, float64, bool) {
	if msg.X == nil || msg.Y == nil {
		return 0, 0, false
	}
	x, okX := clampNormalized(*msg.X)
	y, okY := clampNormalized(*msg.Y)
	if !okX || !okY {
		return 0, 0, false
	}
	return x, y, true
}

func (s *bridgeServer) sendError(conn *websocket.Conn, message string) error {
	return s.writeJSON(conn, map[string]any{"type": "error", "message": message})
}

func (s *bridgeServer) writeJSON(conn *websocket.Conn, v any) error {
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return conn.WriteJSON(v)
}

func (s *bridgeServer) addClient(conn *websocket.Conn) {
	s.clientsMu.Lock()
	s.clients[conn] = struct{}{}
	s.clientsMu.Unlock()
}

func (s *bridgeServer) removeClient(conn *websocket.Conn) {
	s.clientsMu.Lock()
	delete(s.clients, conn)
	s.clientsMu.Unlock()
}

func (s *bridgeServer) clientCount() int {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	return len(s.clients)
}

func (s *bridgeServer) Start(host string, port int) error {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.httpServer = &http.Server{
		Handler:           s.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		if err := s.httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server stopped: %v", err)
		}
	}()
	return nil
}

func (s *bridgeServer) Shutdown(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}
	return s.httpServer.Shutdown(ctx)
}

func (s *bridgeServer) releaseInput() {
	s.input.Close()
	s.mouse.ReleaseKeys()
	for button := 0; button < 5; button++ {
		_ = s.mouse.Button(button, false)
	}
}

func (s *bridgeServer) claimController() bool {
	select {
	case s.controllerSlot <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *bridgeServer) releaseController() {
	select {
	case <-s.controllerSlot:
	default:
	}
}

func (s *bridgeServer) rejectBusy(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	_ = s.writeJSON(conn, map[string]any{
		"type":    "busy",
		"message": "另一台设备正在控制，请先断开该设备。",
	})
	_ = conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(4000, "controller busy"),
		time.Now().Add(2*time.Second),
	)
	_ = conn.Close()
}

func isInputMessage(messageType string) bool {
	switch messageType {
	case "move", "move_rel", "button", "wheel", "key":
		return true
	default:
		return false
	}
}

func (s *bridgeServer) CloseClients() {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	for conn := range s.clients {
		_ = conn.Close()
	}
}

func localURL(host string, port int) string {
	h := host
	if h == "" || h == "0.0.0.0" || h == "::" {
		h = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(h, strconv.Itoa(port)) + "/"
}

func phoneURL(host string, port int) string {
	if host != "" && host != "0.0.0.0" && host != "::" {
		return "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/"
	}
	ip := lanIPv4()
	if ip == nil {
		ip = net.ParseIP("127.0.0.1")
	}
	return "http://" + net.JoinHostPort(ip.String(), strconv.Itoa(port)) + "/"
}

func lanIPv4() net.IP {
	if conn, err := net.Dial("udp4", "8.8.8.8:80"); err == nil {
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			_ = conn.Close()
			if ip := addr.IP.To4(); ip != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
				return ip
			}
		} else {
			_ = conn.Close()
		}
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var fallback net.IP
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipNet.IP.To4()
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		if ip.IsPrivate() {
			return ip
		}
		if fallback == nil {
			fallback = ip
		}
	}
	return fallback
}
