package main

import (
	"regexp"
	"strconv"
	"strings"
)

// Blackmagic-apparaten voor DaVinci Resolve. Alleen "Supported" typen worden
// echt bediend; de andere worden herkend en als kaart getoond, zodat er later
// ondersteuning bij kan komen (zie README: "Nieuw apparaattype toevoegen").
//
// Product-ID's: Windows-hardware-ID's USB\VID_1EDB&PID_xxxx.
type DevType struct {
	ID        string
	Name      string
	PIDs      []uint16
	Supported bool
}

var devTypes = []DevType{
	{ID: "speededitor", Name: "Speed Editor", PIDs: []uint16{0xDA0E}, Supported: true},
	// Zelfde protocolfamilie als de Speed Editor (CommandPost ondersteunt beide),
	// maar andere knoppen; nog niet getest met een echt exemplaar.
	{ID: "editorkeyboard", Name: "Editor Keyboard", PIDs: []uint16{0xDA0B, 0xDA10}},
	{ID: "replayeditor", Name: "Replay Editor", PIDs: []uint16{0xDA11}},
}

var (
	reVID = regexp.MustCompile(`vid[&_](?:02)?([0-9a-f]{4})`)
	rePID = regexp.MustCompile(`pid[&_]([0-9a-f]{4})`)
)

// typeForPath haalt VID/PID uit een HID-pad (USB of Bluetooth) en zoekt het type.
func typeForPath(path string) (DevType, bool) {
	p := strings.ToLower(path)
	v, pm := reVID.FindStringSubmatch(p), rePID.FindStringSubmatch(p)
	if v == nil || pm == nil {
		return DevType{}, false
	}
	vid, _ := strconv.ParseUint(v[1], 16, 16)
	pid, _ := strconv.ParseUint(pm[1], 16, 16)
	if vid != usbVID {
		return DevType{}, false
	}
	for _, t := range devTypes {
		for _, x := range t.PIDs {
			if uint64(x) == pid {
				return t, true
			}
		}
	}
	return DevType{}, false
}

func devTypeByID(id string) DevType {
	for _, t := range devTypes {
		if t.ID == id {
			return t
		}
	}
	return DevType{ID: id, Name: id}
}
