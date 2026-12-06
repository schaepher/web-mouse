package main

import (
	"math"
	"testing"
)

func TestMapNormalized(t *testing.T) {
	b := screenBounds{Left: -1920, Top: 120, Width: 1920, Height: 1080}
	tests := []struct {
		nx, ny float64
		wantX  int
		wantY  int
	}{
		{0, 0, -1920, 120},
		{1, 1, -1, 1199},
		{0.5, 0.5, -960, 660},
		{-2, 3, -1920, 1199},
		{math.NaN(), math.Inf(1), -960, 660},
	}
	for _, tt := range tests {
		x, y := mapNormalized(tt.nx, tt.ny, b)
		if x != tt.wantX || y != tt.wantY {
			t.Errorf("mapNormalized(%v,%v) = %d,%d; want %d,%d", tt.nx, tt.ny, x, y, tt.wantX, tt.wantY)
		}
	}
}

func TestMapNormalizedSinglePixel(t *testing.T) {
	x, y := mapNormalized(1, 1, screenBounds{Left: 10, Top: 20, Width: 1, Height: 1})
	if x != 10 || y != 20 {
		t.Fatalf("got %d,%d", x, y)
	}
}

func TestClampNormalized(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(-1), math.Inf(1)} {
		if _, ok := clampNormalized(v); ok {
			t.Fatalf("clampNormalized(%v) accepted non-finite", v)
		}
	}
	if v, ok := clampNormalized(2); !ok || v != 1 {
		t.Fatalf("clampNormalized(2) = %v,%v", v, ok)
	}
}
