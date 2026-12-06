package main

import (
	"testing"
	"time"
)

type slowMouse struct {
	*fakeMouse
	delay time.Duration
}

func (m *slowMouse) MoveNormalized(nx, ny float64) (int, int) {
	time.Sleep(m.delay)
	return m.fakeMouse.MoveNormalized(nx, ny)
}

func TestInputDispatcherCoalescesMoves(t *testing.T) {
	mouse := &slowMouse{fakeMouse: newFakeMouse(), delay: 40 * time.Millisecond}
	dispatcher := newInputDispatcher(mouse)
	defer dispatcher.Close()

	for i := 0; i < 100; i++ {
		dispatcher.Send(inputEvent{kind: inputMove, x: float64(i) / 100, y: 0.5})
	}
	waitFor(t, "coalesced move", func() bool {
		moves, _, _ := mouse.snapshot()
		return len(moves) >= 1
	})
	time.Sleep(40 * time.Millisecond)
	moves, _, _ := mouse.snapshot()
	if len(moves) >= 100 {
		t.Fatalf("moves were not coalesced: %d", len(moves))
	}
	if last := moves[len(moves)-1]; last[0] < 0.98 {
		t.Fatalf("latest move was not kept: %v", last)
	}
}
