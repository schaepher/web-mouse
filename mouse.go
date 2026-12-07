package main

import "math"

// screenBounds describes the Windows virtual desktop in physical pixels.
type screenBounds struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type cursorPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type inputStatus struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
}

type hostInfo struct {
	Screen screenBounds   `json:"screen"`
	Cursor cursorPosition `json:"cursor"`
	Input  inputStatus    `json:"input"`
}

// inputController is the mouse and keyboard backend used by the bridge server.
type inputController interface {
	Info() hostInfo
	Bounds() screenBounds
	MoveNormalized(nx, ny float64) (int, int)
	MoveRelative(dx, dy int) bool
	Button(button int, down bool) bool
	Wheel(delta int, horizontal bool) bool
	Key(code string, down, repeat bool) bool
	ReleaseKeys() bool
}

// mapNormalized maps a normalized page position onto the virtual desktop.
// (0,0) is the top-left pixel and (1,1) the bottom-right pixel.
func mapNormalized(nx, ny float64, b screenBounds) (int, int) {
	if math.IsNaN(nx) || math.IsInf(nx, 0) {
		nx = 0.5
	}
	if math.IsNaN(ny) || math.IsInf(ny, 0) {
		ny = 0.5
	}
	nx = math.Max(0, math.Min(1, nx))
	ny = math.Max(0, math.Min(1, ny))
	w := max(1, b.Width)
	h := max(1, b.Height)
	x := b.Left + int(math.Floor(nx*float64(w-1)+0.5))
	y := b.Top + int(math.Floor(ny*float64(h-1)+0.5))
	return x, y
}

func clampNormalized(v float64) (float64, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return math.Max(0, math.Min(1, v)), true
}
