package main

import (
	"testing"
)

func TestKeyMap(t *testing.T) {
	tests := []struct {
		code string
		vk   uint16
		ext  bool
	}{
		{"KeyA", 0x41, false},
		{"KeyZ", 0x5A, false},
		{"Digit1", 0x31, false},
		{"F12", 0x7B, false},
		{"Enter", 0x0D, false},
		{"Backspace", 0x08, false},
		{"Tab", 0x09, false},
		{"Space", 0x20, false},
		{"ArrowLeft", 0x25, true},
		{"ArrowDown", 0x28, true},
		{"ControlLeft", 0xA2, false},
		{"ControlRight", 0xA3, true},
		{"ShiftLeft", 0xA0, false},
		{"AltRight", 0xA5, true},
		{"MetaLeft", 0x5B, true},
		{"NumpadEnter", 0x0D, true},
		{"Semicolon", 0xBA, false},
		{"Slash", 0xBF, false},
	}
	for _, tt := range tests {
		info, ok := keyInfoFor(tt.code)
		if !ok {
			t.Fatalf("%s not mapped", tt.code)
		}
		if info.vk != tt.vk || info.extended != tt.ext {
			t.Errorf("%s = %#v, want vk=%#x extended=%v", tt.code, info, tt.vk, tt.ext)
		}
	}
	if _, ok := keyInfoFor("NotAKey"); ok {
		t.Fatal("unknown code was mapped")
	}
}

func TestWebSocketKeyboardEvents(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	defer conn.Close()
	_ = readWSJSON(t, conn)

	for _, msg := range []map[string]any{
		{"type": "key", "action": "down", "code": "KeyA"},
		{"type": "key", "action": "down", "code": "KeyA", "repeat": true},
		{"type": "key", "action": "up", "code": "KeyA"},
		{"type": "key", "action": "down", "code": "ShiftLeft"},
		{"type": "key", "action": "down", "code": "KeyC"},
		{"type": "key", "action": "up", "code": "KeyC"},
		{"type": "key", "action": "up", "code": "ShiftLeft"},
	} {
		if err := conn.WriteJSON(msg); err != nil {
			t.Fatal(err)
		}
	}
	waitFor(t, "key events", func() bool {
		return len(mouse.snapshotKeys()) >= 7
	})
	got := mouse.snapshotKeys()
	want := []fakeKeyEvent{
		{"KeyA", true, false},
		{"KeyA", true, true},
		{"KeyA", false, false},
		{"ShiftLeft", true, false},
		{"KeyC", true, false},
		{"KeyC", false, false},
		{"ShiftLeft", false, false},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("key event %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestKeyboardUnknownCode(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	defer conn.Close()
	_ = readWSJSON(t, conn)

	if err := conn.WriteJSON(map[string]any{"type": "key", "action": "down", "code": "NotAKey"}); err != nil {
		t.Fatal(err)
	}
	message := readWSJSON(t, conn)
	if message["type"] != "error" {
		t.Fatalf("message = %#v", message)
	}
	if len(mouse.snapshotKeys()) != 0 {
		t.Fatal("unknown key was forwarded")
	}
}

func TestKeyboardReleaseOnDisconnect(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	_ = readWSJSON(t, conn)
	if err := conn.WriteJSON(map[string]any{"type": "key", "action": "down", "code": "KeyA"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "keydown", func() bool {
		return len(mouse.snapshotKeys()) > 0
	})
	_ = conn.Close()
	waitFor(t, "keyup on disconnect", func() bool {
		for _, event := range mouse.snapshotKeys() {
			if event == (fakeKeyEvent{"KeyA", false, false}) {
				return true
			}
		}
		return false
	})
}

func TestKeyboardReset(t *testing.T) {
	mouse, _, ts := newTestServer(t)
	conn := dialWS(t, ts, ts.URL)
	defer conn.Close()
	_ = readWSJSON(t, conn)

	for _, code := range []string{"ControlLeft", "KeyA"} {
		if err := conn.WriteJSON(map[string]any{"type": "key", "action": "down", "code": code}); err != nil {
			t.Fatal(err)
		}
	}
	waitFor(t, "keydowns", func() bool { return len(mouse.snapshotKeys()) >= 2 })
	if err := conn.WriteJSON(map[string]any{"type": "key_reset"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "key reset", func() bool {
		ups := 0
		for _, event := range mouse.snapshotKeys() {
			if !event.down {
				ups++
			}
		}
		return ups == 2
	})
}
