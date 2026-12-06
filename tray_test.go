package main

import (
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func httpStatus(url string) int {
	client := http.Client{Timeout: 700 * time.Millisecond}
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestApplyConfigRestartsServer(t *testing.T) {
	oldPort := freePort(t)
	newPort := freePort(t)
	mouse := newFakeMouse()

	var saved appConfig
	app := &trayApp{
		host:  "127.0.0.1",
		port:  oldPort,
		mouse: mouse,
		saveConfig: func(cfg appConfig) error {
			saved = cfg
			return nil
		},
	}

	server, err := app.startServer("127.0.0.1", oldPort)
	if err != nil {
		t.Fatal(err)
	}
	app.server = server
	t.Cleanup(func() {
		app.mu.Lock()
		server := app.server
		app.server = nil
		app.mu.Unlock()
		stopBridgeServer(server)
	})

	if got := httpStatus(fmt.Sprintf("http://127.0.0.1:%d/health", oldPort)); got != http.StatusOK {
		t.Fatalf("old server health = %d", got)
	}

	if err := app.applyConfig("127.0.0.1", newPort); err != nil {
		t.Fatal(err)
	}

	host, port := app.listenValues()
	if host != "127.0.0.1" || port != newPort {
		t.Fatalf("listen values = %s:%d", host, port)
	}
	if saved.Host != "127.0.0.1" || saved.Port != newPort {
		t.Fatalf("saved config = %+v", saved)
	}
	if got := httpStatus(fmt.Sprintf("http://127.0.0.1:%d/health", newPort)); got != http.StatusOK {
		t.Fatalf("new server health = %d", got)
	}
	if got := httpStatus(fmt.Sprintf("http://127.0.0.1:%d/health", oldPort)); got != 0 {
		t.Fatalf("old server still answered: %d", got)
	}
}
