package main

import "time"

// inputRateLimiter is a small per-connection token bucket for input messages.
// Normal mouse input peaks around 120 messages/s; the limits leave ample room
// while bounding abusive or buggy clients.
type inputRateLimiter struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func newInputRateLimiter() *inputRateLimiter {
	return &inputRateLimiter{
		rate:   600,
		burst:  300,
		tokens: 300,
		last:   time.Now(),
	}
}

func (l *inputRateLimiter) allow() bool {
	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()
	l.last = now
	l.tokens += elapsed * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
