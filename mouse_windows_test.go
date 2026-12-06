//go:build windows

package main

import "testing"

func TestMouseButtonInput(t *testing.T) {
	tests := []struct {
		button int
		down   bool
		flags  uint32
		data   uint32
	}{
		{0, true, mouseEventLeftDown, 0},
		{0, false, mouseEventLeftUp, 0},
		{1, true, mouseEventMiddleDown, 0},
		{2, true, mouseEventRightDown, 0},
		{3, true, mouseEventXDown, xButton1},
		{3, false, mouseEventXUp, xButton1},
		{4, true, mouseEventXDown, xButton2},
		{4, false, mouseEventXUp, xButton2},
	}
	for _, tt := range tests {
		action, ok := mouseButtonInput(tt.button, tt.down)
		if !ok {
			t.Fatalf("button %d not mapped", tt.button)
		}
		if action.flags != tt.flags || action.data != tt.data {
			t.Errorf("button %d down=%v = %#v, want flags=%#x data=%#x", tt.button, tt.down, action, tt.flags, tt.data)
		}
	}
	if _, ok := mouseButtonInput(5, true); ok {
		t.Fatal("button 5 should be rejected")
	}
}
