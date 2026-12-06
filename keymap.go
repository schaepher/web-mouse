package main

import "strconv"

// keyInfo is the Windows virtual-key code for a browser KeyboardEvent.code
// value. extended marks keys that Windows identifies with the extended-key
// flag, such as the arrow keys and the right-hand modifiers.
type keyInfo struct {
	vk       uint16
	extended bool
}

const (
	vkBack      = 0x08
	vkTab       = 0x09
	vkReturn    = 0x0D
	vkPause     = 0x13
	vkCaps      = 0x14
	vkEscape    = 0x1B
	vkSpace     = 0x20
	vkPageUp    = 0x21
	vkPageDn    = 0x22
	vkEnd       = 0x23
	vkHome      = 0x24
	vkLeft      = 0x25
	vkUp        = 0x26
	vkRight     = 0x27
	vkDown      = 0x28
	vkPrint     = 0x2C
	vkInsert    = 0x2D
	vkDelete    = 0x2E
	vkLWin      = 0x5B
	vkRWin      = 0x5C
	vkApps      = 0x5D
	vkNumpad0   = 0x60
	vkMultiply  = 0x6A
	vkAdd       = 0x6B
	vkSubtract  = 0x6D
	vkDecimal   = 0x6E
	vkDivide    = 0x6F
	vkNumLock   = 0x90
	vkScroll    = 0x91
	vkLShift    = 0xA0
	vkRShift    = 0xA1
	vkLControl  = 0xA2
	vkRControl  = 0xA3
	vkLMenu     = 0xA4
	vkRMenu     = 0xA5
	vkOEM1      = 0xBA
	vkOEMPlus   = 0xBB
	vkOEMComma  = 0xBC
	vkOEMMinus  = 0xBD
	vkOEMPeriod = 0xBE
	vkOEM2      = 0xBF
	vkOEM3      = 0xC0
	vkOEM4      = 0xDB
	vkOEM5      = 0xDC
	vkOEM6      = 0xDD
	vkOEM7      = 0xDE
	vkOEM102    = 0xE2
)

var keyMap = func() map[string]keyInfo {
	m := map[string]keyInfo{
		"Backspace":      {vk: vkBack},
		"Tab":            {vk: vkTab},
		"Enter":          {vk: vkReturn},
		"Pause":          {vk: vkPause},
		"CapsLock":       {vk: vkCaps},
		"Escape":         {vk: vkEscape},
		"Space":          {vk: vkSpace},
		"PageUp":         {vk: vkPageUp, extended: true},
		"PageDown":       {vk: vkPageDn, extended: true},
		"End":            {vk: vkEnd, extended: true},
		"Home":           {vk: vkHome, extended: true},
		"ArrowLeft":      {vk: vkLeft, extended: true},
		"ArrowUp":        {vk: vkUp, extended: true},
		"ArrowRight":     {vk: vkRight, extended: true},
		"ArrowDown":      {vk: vkDown, extended: true},
		"PrintScreen":    {vk: vkPrint, extended: true},
		"Insert":         {vk: vkInsert, extended: true},
		"Delete":         {vk: vkDelete, extended: true},
		"ContextMenu":    {vk: vkApps, extended: true},
		"ShiftLeft":      {vk: vkLShift},
		"ShiftRight":     {vk: vkRShift},
		"ControlLeft":    {vk: vkLControl},
		"ControlRight":   {vk: vkRControl, extended: true},
		"AltLeft":        {vk: vkLMenu},
		"AltRight":       {vk: vkRMenu, extended: true},
		"MetaLeft":       {vk: vkLWin, extended: true},
		"MetaRight":      {vk: vkRWin, extended: true},
		"OSLeft":         {vk: vkLWin, extended: true},
		"OSRight":        {vk: vkRWin, extended: true},
		"NumLock":        {vk: vkNumLock, extended: true},
		"ScrollLock":     {vk: vkScroll},
		"NumpadMultiply": {vk: vkMultiply},
		"NumpadAdd":      {vk: vkAdd},
		"NumpadSubtract": {vk: vkSubtract},
		"NumpadDecimal":  {vk: vkDecimal},
		"NumpadDivide":   {vk: vkDivide, extended: true},
		"NumpadEnter":    {vk: vkReturn, extended: true},
		"Backquote":      {vk: vkOEM3},
		"Minus":          {vk: vkOEMMinus},
		"Equal":          {vk: vkOEMPlus},
		"BracketLeft":    {vk: vkOEM4},
		"BracketRight":   {vk: vkOEM6},
		"Backslash":      {vk: vkOEM5},
		"Semicolon":      {vk: vkOEM1},
		"Quote":          {vk: vkOEM7},
		"Comma":          {vk: vkOEMComma},
		"Period":         {vk: vkOEMPeriod},
		"Slash":          {vk: vkOEM2},
		"IntlBackslash":  {vk: vkOEM102},
	}

	for c := 'A'; c <= 'Z'; c++ {
		m["Key"+string(c)] = keyInfo{vk: uint16(c)}
	}
	for d := '0'; d <= '9'; d++ {
		m["Digit"+string(d)] = keyInfo{vk: uint16(d)}
	}
	for n := 0; n <= 9; n++ {
		m["Numpad"+string(rune('0'+n))] = keyInfo{vk: uint16(vkNumpad0 + n)}
	}
	for f := 1; f <= 12; f++ {
		code := "F" + strconv.Itoa(f)
		m[code] = keyInfo{vk: uint16(0x70 + f - 1)}
	}
	return m
}()

func keyInfoFor(code string) (keyInfo, bool) {
	info, ok := keyMap[code]
	return info, ok
}
