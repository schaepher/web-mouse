package main

import (
	"testing"
	"time"
)

func TestInputRateLimiterBurstAndRefill(t *testing.T) {
	limiter := &inputRateLimiter{rate: 100, burst: 3, tokens: 3, last: time.Now()}
	for i := 0; i < 3; i++ {
		if !limiter.allow() {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	if limiter.allow() {
		t.Fatal("burst should be exhausted")
	}
	time.Sleep(25 * time.Millisecond)
	if !limiter.allow() {
		t.Fatal("tokens should refill")
	}
}

func TestOnlyOneController(t *testing.T) {
	_, srv, ts := newTestServer(t)
	first := dialWS(t, ts, ts.URL)
	_ = readWSJSON(t, first)

	second := dialWS(t, ts, ts.URL)
	defer second.Close()
	message := readWSJSON(t, second)
	if message["type"] != "busy" {
		t.Fatalf("second client message = %#v, want busy", message)
	}

	if err := first.WriteJSON(map[string]any{"type": "ping", "t": 1}); err != nil {
		t.Fatal(err)
	}
	if pong := readWSJSON(t, first); pong["type"] != "pong" {
		t.Fatalf("first client lost control: %#v", pong)
	}

	_ = first.Close()
	waitFor(t, "controller slot release", func() bool {
		return srv.clientCount() == 0 && len(srv.controllerSlot) == 0
	})
	third := dialWS(t, ts, ts.URL)
	defer third.Close()
	if welcome := readWSJSON(t, third); welcome["type"] != "welcome" {
		t.Fatalf("third client message = %#v, want welcome", welcome)
	}
}
