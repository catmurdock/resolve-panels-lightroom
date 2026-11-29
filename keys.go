package main

import (
	"fmt"
	"strings"
)

type Combo []uint16

var vkByName = func() map[string]uint16 {
	m := map[string]uint16{
		"CTRL": 0x11, "CONTROL": 0x11, "SHIFT": 0x10, "ALT": 0x12, "WIN": 0x5B,
		"LEFT": 0x25, "UP": 0x26, "RIGHT": 0x27, "DOWN": 0x28,
		"SPACE": 0x20, "ENTER": 0x0D, "ESC": 0x1B, "TAB": 0x09,
		"BACKSPACE": 0x08, "DELETE": 0x2E, "DEL": 0x2E, "INSERT": 0x2D,
		"HOME": 0x24, "END": 0x23, "PAGEUP": 0x21, "PAGEDOWN": 0x22,
		"CAPSLOCK": 0x14,
		";":        0xBA, "=": 0xBB, ",": 0xBC, "-": 0xBD, ".": 0xBE, "/": 0xBF,
		"`": 0xC0, "[": 0xDB, "\\": 0xDC, "]": 0xDD, "'": 0xDE,
	}
	for c := '0'; c <= '9'; c++ {
		m[string(c)] = uint16(c)
	}
	for c := 'A'; c <= 'Z'; c++ {
		m[string(c)] = uint16(c)
	}
	for i := 1; i <= 24; i++ {
		m[fmt.Sprintf("F%d", i)] = uint16(0x6F + i)
	}
	return m
}()

// ParseCombo: "Ctrl+Shift+C", "Shift+1", "Right", "Ctrl+[", "Ctrl++" niet ondersteund.
func ParseCombo(s string) (Combo, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var c Combo
	for _, p := range strings.Split(s, "+") {
		p = strings.ToUpper(strings.TrimSpace(p))
		vk, ok := vkByName[p]
		if !ok {
			return nil, fmt.Errorf("onbekende toets %q", p)
		}
		c = append(c, vk)
	}
	return c, nil
}
