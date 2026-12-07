package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type fakeKeyEvent struct {
	code   string
	down   bool
	repeat bool
}

type fakeMouse struct {
	mu       sync.Mutex
	bounds   screenBounds
	input    inputStatus
	moves    [][2]float64
	relMoves [][2]int
	buttons  [][2]int
	wheels   [][2]int
	keys     []fakeKeyEvent
}

func newFakeMouse() *fakeMouse {
	return &fakeMouse{
		bounds: screenBounds{Left: -100, Top: 50, Width: 1000, Height: 800},
		input:  inputStatus{Available: true},
	}
}

func (f *fakeMouse) Info() hostInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return hostInfo{Screen: f.bounds, Cursor: cursorPosition{X: 0, Y: 0}, Input: f.input}
}

func (f *fakeMouse) Bounds() screenBounds {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bounds
}

func (f *fakeMouse) MoveNormalized(nx, ny float64) (int, int) {
	f.mu.Lock()
	f.moves = append(f.moves, [2]float64{nx, ny})
	f.mu.Unlock()
	return mapNormalized(nx, ny, f.bounds)
}

func (f *fakeMouse) MoveRelative(dx, dy int) bool {
	f.mu.Lock()
	f.relMoves = append(f.relMoves, [2]int{dx, dy})
	f.mu.Unlock()
	return true
}

func (f *fakeMouse) Button(button int, down bool) bool {
	f.mu.Lock()
	state := 0
	if down {
		state = 1
	}
	f.buttons = append(f.buttons, [2]int{button, state})
	f.mu.Unlock()
	return true
}

func (f *fakeMouse) Wheel(delta int, horizontal bool) bool {
	f.mu.Lock()
	h := 0
	if horizontal {
		h = 1
	}
	f.wheels = append(f.wheels, [2]int{delta, h})
	f.mu.Unlock()
	return true
}

func (f *fakeMouse) Key(code string, down, repeat bool) bool {
	f.mu.Lock()
	f.keys = append(f.keys, fakeKeyEvent{code: code, down: down, repeat: repeat})
	f.mu.Unlock()
	return true
}

func (f *fakeMouse) ReleaseKeys() bool {
	return true
}

func (f *fakeMouse) snapshotKeys() []fakeKeyEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeKeyEvent(nil), f.keys...)
}

func (f *fakeMouse) snapshotRelative() [][2]int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][2]int(nil), f.relMoves...)
}

func (f *fakeMouse) snapshot() (moves [][2]float64, buttons [][2]int, wheels [][2]int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][2]float64(nil), f.moves...),
		append([][2]int(nil), f.buttons...),
		append([][2]int(nil), f.wheels...)
}

func newTestServer(t *testing.T) (*fakeMouse, *bridgeServer, *httptest.Server) {
	t.Helper()
	mouse := newFakeMouse()
	srv, err := newBridgeServer(mouse)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(func() {
		ts.Close()
		srv.releaseInput()
	})
	return mouse, srv, ts
}

func dialWS(t *testing.T, ts *httptest.Server, origin string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
	header := http.Header{}
	if origin != "" {
		header.Set("Origin", origin)
	}
	conn, _, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	return conn
}

func readWSJSON(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var message map[string]any
	if err := conn.ReadJSON(&message); err != nil {
		t.Fatalf("read websocket JSON: %v", err)
	}
	return message
}

func waitFor(t *testing.T, what string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestStaticAndInfo(t *testing.T) {
	mouse, _, ts := newTestServer(t)

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /: %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "OPENMOUTH") {
		t.Fatal("index page was not served")
	}
	if got := resp.Header.Get("Content-Security-Policy"); got == "" {
		t.Fatal("missing CSP header")
	}

	resp, err = http.Get(ts.URL + "/api/info")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var info map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		t.Fatal(err)
	}
	if info["name"] != appName || info["version"] != appVersion {
		t.Fatalf("unexpected info: %#v", info)
	}
	screen := info["screen"].(map[string]any)
	if got := screen["width"]; got != float64(mouse.bounds.Width) {
		t.Fatalf("screen width = %v", got)
	}
	if got := info["input"].(map[string]any)["available"]; got != true {
		t.Fatalf("input available = %v", got)
	}

	resp, err = http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	health, _ := io.ReadAll(resp.Body)
	if strings.TrimSpace(string(health)) != "ok" {
		t.Fatalf("health = %q", health)
	}
}

func TestRelativeMouseAndCursorlessInput(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	defer conn.Close()
	_ = readWSJSON(t, conn)

	if err := conn.WriteJSON(map[string]any{"type": "move_rel", "dx": 12, "dy": -7}); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(map[string]any{"type": "button", "button": 0, "action": "down"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(map[string]any{"type": "button", "button": 0, "action": "up"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(map[string]any{"type": "wheel", "delta": -120}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "relative input", func() bool {
		_, buttons, wheels := mouse.snapshot()
		return len(mouse.snapshotRelative()) == 1 && len(buttons) == 2 && len(wheels) == 1
	})
	if got := mouse.snapshotRelative()[0]; got != [2]int{12, -7} {
		t.Fatalf("relative move = %v", got)
	}
	_, buttons, wheels := mouse.snapshot()
	if buttons[0] != [2]int{0, 1} || buttons[1] != [2]int{0, 0} {
		t.Fatalf("button events = %v", buttons)
	}
	if wheels[0] != [2]int{-120, 0} {
		t.Fatalf("wheel events = %v", wheels)
	}
}

func TestMouseSideButtons(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	defer conn.Close()
	_ = readWSJSON(t, conn)

	for _, button := range []int{3, 4} {
		for _, action := range []string{"down", "up"} {
			if err := conn.WriteJSON(map[string]any{
				"type": "button", "x": 0.5, "y": 0.5, "button": button, "action": action,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	waitFor(t, "side button events", func() bool {
		_, buttons, _ := mouse.snapshot()
		return len(buttons) >= 4
	})
	_, buttons, _ := mouse.snapshot()
	want := [][2]int{{3, 1}, {3, 0}, {4, 1}, {4, 0}}
	for i := range want {
		if buttons[i] != want[i] {
			t.Fatalf("button event %d = %v, want %v", i, buttons[i], want[i])
		}
	}

	if err := conn.WriteJSON(map[string]any{
		"type": "button", "x": 0.5, "y": 0.5, "button": 5, "action": "down",
	}); err != nil {
		t.Fatal(err)
	}
	if err := readWSJSON(t, conn); err["type"] != "error" {
		t.Fatalf("invalid side button response = %#v", err)
	}
}

func TestWebSocketProtocol(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	defer conn.Close()

	welcome := readWSJSON(t, conn)
	if welcome["type"] != "welcome" {
		t.Fatalf("welcome = %#v", welcome)
	}

	if err := conn.WriteJSON(map[string]any{"type": "hello", "viewport": map[string]any{"width": 390, "height": 844}}); err != nil {
		t.Fatal(err)
	}
	hello := readWSJSON(t, conn)
	if hello["type"] != "hello" {
		t.Fatalf("hello = %#v", hello)
	}

	if err := conn.WriteJSON(map[string]any{"type": "ping", "t": 1234}); err != nil {
		t.Fatal(err)
	}
	pong := readWSJSON(t, conn)
	if pong["type"] != "pong" || pong["t"] != float64(1234) {
		t.Fatalf("pong = %#v", pong)
	}

	if err := conn.WriteJSON(map[string]any{"type": "move", "x": 0.25, "y": 0.75}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "move", func() bool {
		moves, _, _ := mouse.snapshot()
		return len(moves) > 0
	})

	if err := conn.WriteJSON(map[string]any{"type": "button", "x": 0.5, "y": 0.5, "button": 0, "action": "down"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(map[string]any{"type": "button", "x": 0.5, "y": 0.5, "button": 0, "action": "up"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(map[string]any{"type": "wheel", "x": 0.5, "y": 0.5, "delta": -120}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "buttons and wheel", func() bool {
		_, buttons, wheels := mouse.snapshot()
		return len(buttons) >= 2 && len(wheels) >= 1
	})

	moves, buttons, wheels := mouse.snapshot()
	if moves[0] != [2]float64{0.25, 0.75} {
		t.Fatalf("move = %v", moves[0])
	}
	if buttons[0] != [2]int{0, 1} || buttons[1] != [2]int{0, 0} {
		t.Fatalf("buttons = %v", buttons)
	}
	if wheels[0] != [2]int{-120, 0} {
		t.Fatalf("wheel = %v", wheels[0])
	}
}

func TestWebSocketRejectsCrossOrigin(t *testing.T) {
	_, _, ts := newTestServer(t)
	url := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
	header := http.Header{"Origin": []string{"http://evil.example"}}
	conn, resp, err := websocket.DefaultDialer.Dial(url, header)
	if conn != nil {
		conn.Close()
	}
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin dial: err=%v resp=%v", err, resp)
	}
}

func TestDisconnectReleasesButtons(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	_ = readWSJSON(t, conn)
	if err := conn.WriteJSON(map[string]any{"type": "button", "x": 0.4, "y": 0.4, "button": 2, "action": "down"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "button down", func() bool {
		_, buttons, _ := mouse.snapshot()
		return len(buttons) > 0
	})
	_ = conn.Close()
	waitFor(t, "button release", func() bool {
		_, buttons, _ := mouse.snapshot()
		for _, b := range buttons {
			if b == [2]int{2, 0} {
				return true
			}
		}
		return false
	})
}
