package main

import (
	"sync"
	"time"
)

type inputEventKind uint8

const (
	inputMove inputEventKind = iota
	inputRelative
	inputButton
	inputWheel
	inputKey
)

type inputEvent struct {
	kind       inputEventKind
	x, y       float64
	dx, dy     int
	hasPoint   bool
	button     int
	down       bool
	code       string
	repeat     bool
	delta      int
	horizontal bool
}

// inputDispatcher serializes input and coalesces bursts of mouse moves.
// Commands are never reordered; a pending move is applied just before the
// first following command.
type inputDispatcher struct {
	input     inputController
	queue     chan inputEvent
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

func newInputDispatcher(input inputController) *inputDispatcher {
	d := &inputDispatcher{
		input: input,
		queue: make(chan inputEvent, 512),
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	go d.loop()
	return d
}

func (d *inputDispatcher) Send(ev inputEvent) bool {
	select {
	case <-d.stop:
		return false
	default:
	}
	if ev.kind == inputMove {
		select {
		case d.queue <- ev:
			return true
		case <-d.stop:
			return false
		default:
			return false
		}
	}
	timer := time.NewTimer(100 * time.Millisecond)
	defer timer.Stop()
	select {
	case d.queue <- ev:
		return true
	case <-d.stop:
		return false
	case <-timer.C:
		return false
	}
}

func (d *inputDispatcher) Close() {
	d.closeOnce.Do(func() {
		close(d.stop)
		<-d.done
	})
}

func (d *inputDispatcher) loop() {
	defer close(d.done)
	for {
		select {
		case <-d.stop:
			return
		case first := <-d.queue:
			if !d.processBatch(first) {
				return
			}
		}
	}
}

func (d *inputDispatcher) processBatch(first inputEvent) bool {
	var pending inputEvent
	hasPendingMove := false
	ev := first
	for {
		if ev.kind == inputMove {
			pending = ev
			hasPendingMove = true
		} else {
			if hasPendingMove {
				d.apply(pending)
				hasPendingMove = false
			}
			d.apply(ev)
		}

		select {
		case ev = <-d.queue:
			continue
		case <-d.stop:
			return false
		default:
			if hasPendingMove {
				d.apply(pending)
			}
			return true
		}
	}
}

func (d *inputDispatcher) apply(ev inputEvent) {
	switch ev.kind {
	case inputMove:
		d.input.MoveNormalized(ev.x, ev.y)
	case inputRelative:
		d.input.MoveRelative(ev.dx, ev.dy)
	case inputButton:
		if ev.hasPoint {
			d.input.MoveNormalized(ev.x, ev.y)
		}
		d.input.Button(ev.button, ev.down)
	case inputWheel:
		if ev.hasPoint {
			d.input.MoveNormalized(ev.x, ev.y)
		}
		d.input.Wheel(ev.delta, ev.horizontal)
	case inputKey:
		d.input.Key(ev.code, ev.down, ev.repeat)
	}
}
