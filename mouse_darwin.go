//go:build darwin

package main

import (
	"fmt"
	"log"
	"math"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// CoreGraphics uses a "flipped" global display coordinate space whose origin
// is the top-left corner of the main display. CGEventCreateMouseEvent and
// CGEventGetLocation use the same space.
type cgPoint struct {
	X float64
	Y float64
}

type cgSize struct {
	Width  float64
	Height float64
}

type cgRect struct {
	Origin cgPoint
	Size   cgSize
}

const (
	cgEventLeftMouseDown  uint32 = 1
	cgEventLeftMouseUp    uint32 = 2
	cgEventRightMouseDown uint32 = 3
	cgEventRightMouseUp   uint32 = 4
	cgEventMouseMoved     uint32 = 5
	cgEventLeftMouseDrag  uint32 = 6
	cgEventRightMouseDrag uint32 = 7
	cgEventOtherMouseDown uint32 = 25
	cgEventOtherMouseUp   uint32 = 26
	cgEventOtherMouseDrag uint32 = 27

	cgMouseButtonLeft   uint32 = 0
	cgMouseButtonRight  uint32 = 1
	cgMouseButtonCenter uint32 = 2

	cgScrollEventUnitLine uint32 = 1
	cgHIDEventTap         uint32 = 0
	cgKeyboardAutorepeat  uint32 = 8

	cgEventFlagShift   uint64 = 1 << 17
	cgEventFlagControl uint64 = 1 << 18
	cgEventFlagOption  uint64 = 1 << 19
	cgEventFlagCommand uint64 = 1 << 20
)

var (
	darwinFrameworksOnce sync.Once
	darwinFrameworksErr  error

	cgEventCreate            func(unsafe.Pointer) unsafe.Pointer
	cgEventCreateMouseEvent  func(unsafe.Pointer, uint32, cgPoint, uint32) unsafe.Pointer
	cgEventCreateKey         func(unsafe.Pointer, uint16, bool) unsafe.Pointer
	cgEventCreateScrollWheel func(unsafe.Pointer, uint32, uint32, int32, int32, int32) unsafe.Pointer
	cgEventGetLocation       func(unsafe.Pointer) cgPoint
	cgEventSetFlags          func(unsafe.Pointer, uint64)
	cgEventSetIntField       func(unsafe.Pointer, uint32, int64)
	cgEventPost              func(uint32, unsafe.Pointer)
	cgMainDisplayID          func() uint32
	cgDisplayBounds          func(uint32) cgRect
	cgGetActiveDisplayList   func(uint32, *uint32, *uint32) int32
	cfRelease                func(unsafe.Pointer)
	axIsProcessTrusted       func() uint8
)

func registerDarwinFunc(fptr any, handle uintptr, name string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("register %s: %v", name, recovered)
		}
	}()
	purego.RegisterLibFunc(fptr, handle, name)
	return nil
}

func loadDarwinFrameworks() error {
	darwinFrameworksOnce.Do(func() {
		coreGraphics, err := purego.Dlopen(
			"/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics",
			purego.RTLD_NOW,
		)
		if err != nil {
			darwinFrameworksErr = fmt.Errorf("load CoreGraphics: %w", err)
			return
		}
		coreFoundation, err := purego.Dlopen(
			"/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation",
			purego.RTLD_NOW,
		)
		if err != nil {
			darwinFrameworksErr = fmt.Errorf("load CoreFoundation: %w", err)
			return
		}
		applicationServices, err := purego.Dlopen(
			"/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices",
			purego.RTLD_NOW,
		)
		if err != nil {
			darwinFrameworksErr = fmt.Errorf("load ApplicationServices: %w", err)
			return
		}

		functions := []struct {
			fptr   any
			handle uintptr
			name   string
		}{
			{&cgEventCreate, coreGraphics, "CGEventCreate"},
			{&cgEventCreateMouseEvent, coreGraphics, "CGEventCreateMouseEvent"},
			{&cgEventCreateKey, coreGraphics, "CGEventCreateKeyboardEvent"},
			{&cgEventCreateScrollWheel, coreGraphics, "CGEventCreateScrollWheelEvent2"},
			{&cgEventGetLocation, coreGraphics, "CGEventGetLocation"},
			{&cgEventSetFlags, coreGraphics, "CGEventSetFlags"},
			{&cgEventSetIntField, coreGraphics, "CGEventSetIntegerValueField"},
			{&cgEventPost, coreGraphics, "CGEventPost"},
			{&cgMainDisplayID, coreGraphics, "CGMainDisplayID"},
			{&cgDisplayBounds, coreGraphics, "CGDisplayBounds"},
			{&cgGetActiveDisplayList, coreGraphics, "CGGetActiveDisplayList"},
			{&cfRelease, coreFoundation, "CFRelease"},
			{&axIsProcessTrusted, applicationServices, "AXIsProcessTrusted"},
		}
		for _, function := range functions {
			if err := registerDarwinFunc(function.fptr, function.handle, function.name); err != nil {
				darwinFrameworksErr = err
				return
			}
		}
	})
	return darwinFrameworksErr
}

func darwinInputTrusted() bool {
	return axIsProcessTrusted != nil && axIsProcessTrusted() != 0
}

type darwinMouse struct {
	mu      sync.Mutex
	buttons uint8
	keys    map[string]bool
}

func newInputController() (inputController, error) {
	if err := loadDarwinFrameworks(); err != nil {
		return nil, err
	}
	return &darwinMouse{keys: make(map[string]bool)}, nil
}

func (m *darwinMouse) Info() hostInfo {
	trusted := darwinInputTrusted()
	status := inputStatus{Available: trusted}
	if !trusted {
		status.Reason = "需要为 OpenMouth 开启「辅助功能」权限：系统设置 → 隐私与安全性 → 辅助功能"
	}
	return hostInfo{
		Screen: m.Bounds(),
		Cursor: m.cursorPosition(),
		Input:  status,
	}
}

func (m *darwinMouse) Bounds() screenBounds {
	var displays [32]uint32
	var count uint32
	if cgGetActiveDisplayList(uint32(len(displays)), &displays[0], &count) != 0 || count == 0 {
		return darwinBoundsFromRect(cgDisplayBounds(cgMainDisplayID()))
	}

	left := math.Inf(1)
	top := math.Inf(1)
	right := math.Inf(-1)
	bottom := math.Inf(-1)
	for index := uint32(0); index < count && index < uint32(len(displays)); index++ {
		rect := cgDisplayBounds(displays[index])
		left = math.Min(left, rect.Origin.X)
		top = math.Min(top, rect.Origin.Y)
		right = math.Max(right, rect.Origin.X+rect.Size.Width)
		bottom = math.Max(bottom, rect.Origin.Y+rect.Size.Height)
	}
	if !isFinite(left) || !isFinite(top) || !isFinite(right) || !isFinite(bottom) {
		return darwinBoundsFromRect(cgDisplayBounds(cgMainDisplayID()))
	}
	return screenBounds{
		Left:   int(math.Floor(left)),
		Top:    int(math.Floor(top)),
		Width:  max(1, int(math.Ceil(right))-int(math.Floor(left))),
		Height: max(1, int(math.Ceil(bottom))-int(math.Floor(top))),
	}
}

func darwinBoundsFromRect(rect cgRect) screenBounds {
	left := int(math.Floor(rect.Origin.X))
	top := int(math.Floor(rect.Origin.Y))
	right := int(math.Ceil(rect.Origin.X + rect.Size.Width))
	bottom := int(math.Ceil(rect.Origin.Y + rect.Size.Height))
	return screenBounds{
		Left:   left,
		Top:    top,
		Width:  max(1, right-left),
		Height: max(1, bottom-top),
	}
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (m *darwinMouse) cursorPosition() cursorPosition {
	m.mu.Lock()
	defer m.mu.Unlock()
	point := m.cursorLocked()
	return cursorPosition{X: int(math.Round(point.X)), Y: int(math.Round(point.Y))}
}

func (m *darwinMouse) cursorLocked() cgPoint {
	event := cgEventCreate(nil)
	if event == nil {
		return cgPoint{}
	}
	point := cgEventGetLocation(event)
	cfRelease(event)
	return point
}

func (m *darwinMouse) MoveNormalized(nx, ny float64) (int, int) {
	bounds := m.Bounds()
	x, y := mapNormalized(nx, ny, bounds)
	m.mu.Lock()
	defer m.mu.Unlock()
	if darwinInputTrusted() {
		m.postMoveLocked(x, y)
	}
	return x, y
}

func (m *darwinMouse) MoveRelative(dx, dy int) bool {
	if !darwinInputTrusted() {
		return false
	}
	bounds := m.Bounds()
	m.mu.Lock()
	defer m.mu.Unlock()
	point := m.cursorLocked()
	x := int(math.Round(point.X)) + dx
	y := int(math.Round(point.Y)) + dy
	x = max(bounds.Left, min(bounds.Left+bounds.Width-1, x))
	y = max(bounds.Top, min(bounds.Top+bounds.Height-1, y))
	return m.postMoveLocked(x, y)
}

func (m *darwinMouse) moveEventLocked() (uint32, uint32) {
	if m.buttons&(1<<0) != 0 {
		return cgEventLeftMouseDrag, cgMouseButtonLeft
	}
	if m.buttons&(1<<2) != 0 {
		return cgEventRightMouseDrag, cgMouseButtonRight
	}
	for _, button := range []int{1, 3, 4} {
		if m.buttons&(1<<uint(button)) != 0 {
			return cgEventOtherMouseDrag, darwinButtonNumber(button)
		}
	}
	return cgEventMouseMoved, cgMouseButtonLeft
}

func (m *darwinMouse) postMoveLocked(x, y int) bool {
	eventType, mouseButton := m.moveEventLocked()
	return m.postMouseLocked(eventType, cgPoint{X: float64(x), Y: float64(y)}, mouseButton)
}

func (m *darwinMouse) postMouseLocked(eventType uint32, point cgPoint, mouseButton uint32) bool {
	event := cgEventCreateMouseEvent(nil, eventType, point, mouseButton)
	if event == nil {
		return false
	}
	cgEventSetFlags(event, m.keyFlagsLocked())
	cgEventPost(cgHIDEventTap, event)
	cfRelease(event)
	return true
}

func darwinButtonNumber(button int) uint32 {
	switch button {
	case 0:
		return cgMouseButtonLeft
	case 1:
		return cgMouseButtonCenter
	case 2:
		return cgMouseButtonRight
	default:
		return uint32(button)
	}
}

func (m *darwinMouse) Button(button int, down bool) bool {
	if !darwinInputTrusted() || button < 0 || button > 4 {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	point := m.cursorLocked()

	var eventType uint32
	var mouseButton uint32
	switch button {
	case 0:
		mouseButton = cgMouseButtonLeft
		if down {
			eventType = cgEventLeftMouseDown
		} else {
			eventType = cgEventLeftMouseUp
		}
	case 1:
		mouseButton = cgMouseButtonCenter
		if down {
			eventType = cgEventOtherMouseDown
		} else {
			eventType = cgEventOtherMouseUp
		}
	case 2:
		mouseButton = cgMouseButtonRight
		if down {
			eventType = cgEventRightMouseDown
		} else {
			eventType = cgEventRightMouseUp
		}
	case 3, 4:
		mouseButton = uint32(button)
		if down {
			eventType = cgEventOtherMouseDown
		} else {
			eventType = cgEventOtherMouseUp
		}
	}

	if !m.postMouseLocked(eventType, point, mouseButton) {
		return false
	}
	if down {
		m.buttons |= 1 << uint(button)
	} else {
		m.buttons &^= 1 << uint(button)
	}
	return true
}

func (m *darwinMouse) Wheel(delta int, horizontal bool) bool {
	if !darwinInputTrusted() || delta == 0 {
		return false
	}
	lines := delta / 120
	if lines == 0 {
		if delta > 0 {
			lines = 1
		} else {
			lines = -1
		}
	}
	lines = max(-20, min(20, lines))
	var vertical, horizontalDelta int32
	if horizontal {
		// CoreGraphics uses positive horizontal values for leftward scrolling.
		horizontalDelta = int32(-lines)
	} else {
		vertical = int32(lines)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	event := cgEventCreateScrollWheel(nil, cgScrollEventUnitLine, 2, vertical, horizontalDelta, 0)
	if event == nil {
		return false
	}
	cgEventPost(cgHIDEventTap, event)
	cfRelease(event)
	return true
}

func (m *darwinMouse) Key(code string, down, repeat bool) bool {
	if !darwinInputTrusted() {
		return false
	}
	keyCode, ok := darwinKeyCodes[code]
	if !ok {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if down {
		m.keys[code] = true
	} else {
		delete(m.keys, code)
	}
	event := cgEventCreateKey(nil, keyCode, down)
	if event == nil {
		return false
	}
	if down && repeat {
		cgEventSetIntField(event, cgKeyboardAutorepeat, 1)
	}
	cgEventSetFlags(event, m.keyFlagsLocked())
	cgEventPost(cgHIDEventTap, event)
	cfRelease(event)
	return true
}

func (m *darwinMouse) ReleaseKeys() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	codes := make([]string, 0, len(m.keys))
	for code := range m.keys {
		codes = append(codes, code)
	}
	m.keys = make(map[string]bool)
	for _, code := range codes {
		keyCode, ok := darwinKeyCodes[code]
		if !ok {
			continue
		}
		event := cgEventCreateKey(nil, keyCode, false)
		if event == nil {
			continue
		}
		cgEventPost(cgHIDEventTap, event)
		cfRelease(event)
	}
	return true
}

func (m *darwinMouse) keyFlagsLocked() uint64 {
	var flags uint64
	if m.keys["ShiftLeft"] || m.keys["ShiftRight"] {
		flags |= cgEventFlagShift
	}
	if m.keys["ControlLeft"] || m.keys["ControlRight"] {
		flags |= cgEventFlagControl
	}
	if m.keys["AltLeft"] || m.keys["AltRight"] {
		flags |= cgEventFlagOption
	}
	if m.keys["MetaLeft"] || m.keys["MetaRight"] || m.keys["OSLeft"] || m.keys["OSRight"] {
		flags |= cgEventFlagCommand
	}
	return flags
}

func showError(title, message string) {
	log.Printf("%s: %s", title, message)
}
