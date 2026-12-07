package main

// darwinKeyCodes maps browser KeyboardEvent.code values to macOS virtual
// keycodes (Carbon kVK_* values). The numeric values are stable across
// Apple Silicon and Intel Macs.
var darwinKeyCodes = map[string]uint16{
	"Backspace":   51,
	"Tab":         48,
	"Enter":       36,
	"NumpadEnter": 76,
	"CapsLock":    57,
	"Escape":      53,
	"Space":       49,
	"PageUp":      116,
	"PageDown":    121,
	"End":         119,
	"Home":        115,
	"ArrowLeft":   123,
	"ArrowUp":     126,
	"ArrowRight":  124,
	"ArrowDown":   125,
	"Insert":      114,
	"Delete":      117,
	"ContextMenu": 110,

	"ShiftLeft":    56,
	"ShiftRight":   60,
	"ControlLeft":  59,
	"ControlRight": 62,
	"AltLeft":      58,
	"AltRight":     61,
	"MetaLeft":     55,
	"MetaRight":    54,
	"OSLeft":       55,
	"OSRight":      54,

	"Backquote":     50,
	"Minus":         27,
	"Equal":         24,
	"BracketLeft":   33,
	"BracketRight":  30,
	"Backslash":     42,
	"Semicolon":     41,
	"Quote":         39,
	"Comma":         43,
	"Period":        47,
	"Slash":         44,
	"IntlBackslash": 10,

	"Numpad0":        82,
	"Numpad1":        83,
	"Numpad2":        84,
	"Numpad3":        85,
	"Numpad4":        86,
	"Numpad5":        87,
	"Numpad6":        88,
	"Numpad7":        89,
	"Numpad8":        91,
	"Numpad9":        92,
	"NumpadMultiply": 67,
	"NumpadAdd":      69,
	"NumpadSubtract": 78,
	"NumpadDecimal":  65,
	"NumpadDivide":   75,
	"NumLock":        71,

	"F1":  122,
	"F2":  120,
	"F3":  99,
	"F4":  118,
	"F5":  96,
	"F6":  97,
	"F7":  98,
	"F8":  100,
	"F9":  101,
	"F10": 109,
	"F11": 103,
	"F12": 111,
}

func init() {
	letters := map[string]uint16{
		"KeyA": 0, "KeyS": 1, "KeyD": 2, "KeyF": 3, "KeyH": 4, "KeyG": 5,
		"KeyZ": 6, "KeyX": 7, "KeyC": 8, "KeyV": 9, "KeyB": 11,
		"KeyQ": 12, "KeyW": 13, "KeyE": 14, "KeyR": 15, "KeyY": 16, "KeyT": 17,
		"KeyO": 31, "KeyU": 32, "KeyI": 34, "KeyP": 35, "KeyL": 37,
		"KeyJ": 38, "KeyK": 40, "KeyN": 45, "KeyM": 46,
	}
	for code, keyCode := range letters {
		darwinKeyCodes[code] = keyCode
	}
	digits := map[string]uint16{
		"Digit1": 18, "Digit2": 19, "Digit3": 20, "Digit4": 21, "Digit6": 22,
		"Digit5": 23, "Digit9": 25, "Digit7": 26, "Digit8": 28, "Digit0": 29,
	}
	for code, keyCode := range digits {
		darwinKeyCodes[code] = keyCode
	}
}
