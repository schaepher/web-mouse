//go:build windows

package main

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCVirtualScreen  = 78
	smCVirtualScreenH = 79

	inputMouse    = 0
	inputKeyboard = 1

	keyEventExtended = 0x0001
	keyEventKeyUp    = 0x0002

	mouseEventLeftDown   = 0x0002
	mouseEventLeftUp     = 0x0004
	mouseEventRightDown  = 0x0008
	mouseEventRightUp    = 0x0010
	mouseEventMiddleDown = 0x0020
	mouseEventMiddleUp   = 0x0040
	mouseEventXDown      = 0x0080
	mouseEventXUp        = 0x0100
	mouseEventWheel      = 0x0800
	mouseEventHWheel     = 0x1000

	xButton1 = 0x0001
	xButton2 = 0x0002
)

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos       = user32.NewProc("SetCursorPos")
	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procSendInput          = user32.NewProc("SendInput")
	procGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	procSetDpiAwareness    = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	procMessageBoxW        = user32.NewProc("MessageBoxW")
)

type winPoint struct {
	X int32
	Y int32
}

type winMouseInput struct {
	Dx        int32
	Dy        int32
	MouseData uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type winInput struct {
	Type uint32
	Mi   winMouseInput
}

type winKeyboardInput struct {
	Vk        uint16
	Scan      uint16
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type windowsMouse struct {
	mu          sync.Mutex
	bounds      screenBounds
	boundsAt    time.Time
	available   bool
	reason      string
	lastWarning time.Time
	pressedKeys map[string]bool
}

func newInputController() (inputController, error) {
	for name, proc := range map[string]*syscall.LazyProc{
		"SetCursorPos":     procSetCursorPos,
		"GetCursorPos":     procGetCursorPos,
		"SendInput":        procSendInput,
		"GetSystemMetrics": procGetSystemMetrics,
	} {
		if err := proc.Find(); err != nil {
			return nil, fmt.Errorf("user32!%s: %w", name, err)
		}
	}

	// Per-monitor v2 DPI awareness: Windows must report physical pixels.
	if procSetDpiAwareness.Find() == nil {
		_, _, _ = procSetDpiAwareness.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	} else if procSetProcessDPIAware.Find() == nil {
		_, _, _ = procSetProcessDPIAware.Call()
	}

	m := &windowsMouse{
		available:   true,
		pressedKeys: make(map[string]bool),
	}
	m.bounds = m.readBounds()
	m.boundsAt = time.Now()
	m.probe()
	return m, nil
}

func (m *windowsMouse) readBounds() screenBounds {
	metric := func(index int) int {
		r, _, _ := procGetSystemMetrics.Call(uintptr(index))
		return int(int32(r))
	}
	b := screenBounds{
		Left:   metric(smXVirtualScreen),
		Top:    metric(smYVirtualScreen),
		Width:  metric(smCVirtualScreen),
		Height: metric(smCVirtualScreenH),
	}
	if b.Width <= 0 || b.Height <= 0 {
		b.Left = 0
		b.Top = 0
		b.Width = max(1, metric(0))
		b.Height = max(1, metric(1))
	}
	return b
}

func (m *windowsMouse) refreshBoundsLocked() {
	if time.Since(m.boundsAt) < 2*time.Second {
		return
	}
	m.bounds = m.readBounds()
	m.boundsAt = time.Now()
}

func (m *windowsMouse) cursorPos() (winPoint, error) {
	var p winPoint
	r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	if r == 0 {
		return p, win32Error("GetCursorPos", err)
	}
	return p, nil
}

func (m *windowsMouse) setCursorPos(x, y int32) error {
	r, _, err := procSetCursorPos.Call(uintptr(x), uintptr(y))
	if r == 0 {
		return win32Error("SetCursorPos", err)
	}
	return nil
}

func (m *windowsMouse) probe() {
	p, err := m.cursorPos()
	if err != nil {
		m.setInjectionResult(err)
		return
	}
	m.setInjectionResult(m.setCursorPos(p.X, p.Y))
}

func (m *windowsMouse) setInjectionResult(err error) {
	if err == nil {
		m.available = true
		m.reason = ""
		return
	}
	m.available = false
	m.reason = err.Error()
	now := time.Now()
	if now.Sub(m.lastWarning) > 5*time.Second {
		m.lastWarning = now
		log.Printf("mouse injection unavailable: %v", err)
	}
}

func (m *windowsMouse) markFailure(err error) {
	m.setInjectionResult(err)
}

func (m *windowsMouse) Info() hostInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshBoundsLocked()
	p, err := m.cursorPos()
	cursor := cursorPosition{X: -1, Y: -1}
	if err == nil {
		cursor = cursorPosition{X: int(p.X), Y: int(p.Y)}
	}
	return hostInfo{
		Screen: m.bounds,
		Cursor: cursor,
		Input:  inputStatus{Available: m.available, Reason: m.reason},
	}
}

func (m *windowsMouse) Bounds() screenBounds {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshBoundsLocked()
	return m.bounds
}

func (m *windowsMouse) MoveNormalized(nx, ny float64) (int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshBoundsLocked()
	x, y := mapNormalized(nx, ny, m.bounds)
	err := m.setCursorPos(int32(x), int32(y))
	if err != nil {
		m.setInjectionResult(err)
	} else {
		m.setInjectionResult(nil)
	}
	return x, y
}

type mouseButtonAction struct {
	flags uint32
	data  uint32
}

var buttonActions = [5]mouseButtonAction{
	{flags: mouseEventLeftDown},
	{flags: mouseEventMiddleDown},
	{flags: mouseEventRightDown},
	{flags: mouseEventXDown, data: xButton1},
	{flags: mouseEventXDown, data: xButton2},
}

var buttonReleaseActions = [5]mouseButtonAction{
	{flags: mouseEventLeftUp},
	{flags: mouseEventMiddleUp},
	{flags: mouseEventRightUp},
	{flags: mouseEventXUp, data: xButton1},
	{flags: mouseEventXUp, data: xButton2},
}

func mouseButtonInput(button int, down bool) (mouseButtonAction, bool) {
	if button < 0 || button >= len(buttonActions) {
		return mouseButtonAction{}, false
	}
	if down {
		return buttonActions[button], true
	}
	return buttonReleaseActions[button], true
}

func (m *windowsMouse) Button(button int, down bool) bool {
	action, ok := mouseButtonInput(button, down)
	if !ok {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.sendInput(action.flags, action.data)
	m.setInjectionResult(err)
	return err == nil
}

func (m *windowsMouse) Wheel(delta int, horizontal bool) bool {
	flags := uint32(mouseEventWheel)
	if horizontal {
		flags = mouseEventHWheel
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.sendInput(flags, uint32(int32(delta)))
	m.setInjectionResult(err)
	return err == nil
}

func (m *windowsMouse) MoveRelative(dx, dy int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	var current winPoint
	if r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&current))); r == 0 {
		m.setInjectionResult(win32Error("GetCursorPos", err))
		return false
	}
	r, _, err := procSetCursorPos.Call(
		uintptr(current.X+int32(dx)),
		uintptr(current.Y+int32(dy)),
	)
	var moveErr error
	if r == 0 {
		moveErr = win32Error("SetCursorPos", err)
	}
	m.setInjectionResult(moveErr)
	return moveErr == nil
}

func (m *windowsMouse) sendInput(flags uint32, data uint32) error {
	return m.sendMouseInput(winMouseInput{
		MouseData: data,
		Flags:     flags,
	})
}

func (m *windowsMouse) sendMouseInput(mi winMouseInput) error {
	in := winInput{
		Type: inputMouse,
		Mi:   mi,
	}
	r, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&in)),
		unsafe.Sizeof(in),
	)
	if r != 1 {
		return win32Error("SendInput", err)
	}
	return nil
}

func (m *windowsMouse) Key(code string, down, repeat bool) bool {
	info, ok := keyInfoFor(code)
	if !ok {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.sendKeyboard(info, down)
	if err == nil && down {
		m.pressedKeys[code] = true
	}
	if !down {
		delete(m.pressedKeys, code)
	}
	m.setInjectionResult(err)
	return err == nil
}

func (m *windowsMouse) ReleaseKeys() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	var firstErr error
	for code := range m.pressedKeys {
		info, ok := keyInfoFor(code)
		if !ok {
			continue
		}
		if err := m.sendKeyboard(info, false); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	m.pressedKeys = make(map[string]bool)
	m.setInjectionResult(firstErr)
	return firstErr == nil
}

func (m *windowsMouse) sendKeyboard(info keyInfo, down bool) error {
	var flags uint32
	if !down {
		flags |= keyEventKeyUp
	}
	if info.extended {
		flags |= keyEventExtended
	}
	var in winInput
	in.Type = inputKeyboard
	ki := (*winKeyboardInput)(unsafe.Pointer(&in.Mi))
	ki.Vk = info.vk
	ki.Flags = flags
	r, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&in)),
		unsafe.Sizeof(in),
	)
	if r != 1 {
		return win32Error("SendInput", err)
	}
	return nil
}

func win32Error(operation string, err error) error {
	var errno syscall.Errno
	if errors.As(err, &errno) && errno != 0 {
		return fmt.Errorf("%s failed (WinError %d)", operation, uint32(errno))
	}
	return fmt.Errorf("%s failed (WinError 0)", operation)
}

func showError(title, message string) {
	t, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	b, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	_, _, _ = procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(b)),
		uintptr(unsafe.Pointer(t)),
		0x00000010, // MB_ICONERROR
	)
}
