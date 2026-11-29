package main

import (
	"encoding/binary"
	"errors"
	"strings"
	"time"
)

// Protocol: reverse-engineered by Sylvain Munaut
// (github.com/smunaut/blackmagic-misc, Apache-2.0).

const (
	usbVID = 0x1EDB // Blackmagic Design; product-ID's per apparaat in devtypes.go
)

var keyNames = map[uint16]string{
	0x01: "SMART_INSRT", 0x02: "APPND", 0x03: "RIPL_OWR", 0x04: "CLOSE_UP",
	0x05: "PLACE_ON_TOP", 0x06: "SRC_OWR", 0x07: "IN", 0x08: "OUT",
	0x09: "TRIM_IN", 0x0A: "TRIM_OUT", 0x0B: "ROLL", 0x0C: "SLIP_SRC",
	0x0D: "SLIP_DEST", 0x0E: "TRANS_DUR", 0x0F: "CUT", 0x10: "DIS",
	0x11: "SMTH_CUT", 0x1A: "SOURCE", 0x1B: "TIMELINE", 0x1C: "SHTL",
	0x1D: "JOG", 0x1E: "SCRL", 0x1F: "SYNC_BIN", 0x22: "TRANS",
	0x25: "VIDEO_ONLY", 0x26: "AUDIO_ONLY", 0x2B: "RIPL_DEL",
	0x2C: "AUDIO_LEVEL", 0x2D: "FULL_VIEW", 0x2E: "SNAP", 0x2F: "SPLIT",
	0x30: "LIVE_OWR", 0x31: "ESC", 0x33: "CAM1", 0x34: "CAM2", 0x35: "CAM3",
	0x36: "CAM4", 0x37: "CAM5", 0x38: "CAM6", 0x39: "CAM7", 0x3A: "CAM8",
	0x3B: "CAM9", 0x3C: "STOP_PLAY",
}

var ledBits = map[string]uint{
	"CLOSE_UP": 0, "CUT": 1, "DIS": 2, "SMTH_CUT": 3, "TRANS": 4, "SNAP": 5,
	"CAM7": 6, "CAM8": 7, "CAM9": 8, "LIVE_OWR": 9, "CAM4": 10, "CAM5": 11,
	"CAM6": 12, "VIDEO_ONLY": 13, "CAM1": 14, "CAM2": 15, "CAM3": 16,
	"AUDIO_ONLY": 17,
}

var jogLeds = map[string]byte{"JOG": 1, "SHTL": 2, "SCRL": 4}

func rol8(v uint64) uint64 { return (v << 56) | (v >> 8) }

func authResponse(ch uint64) uint64 {
	even := [8]uint64{0x3AE1206F97C10BC8, 0x2A9AB32BEBF244C6, 0x20A6F8B8DF9ADF0A,
		0xAF80ECE52CFC1719, 0xEC2EE2F7414FD151, 0xB055ADFD73344A15,
		0xA63D2E3059001187, 0x751BF623F42E0DDE}
	odd := [8]uint64{0x3E22B34F502E7FDE, 0x24656B981875AB1C, 0xA17F3456DF7BF8C3,
		0x6DF72E1941AEF698, 0x72226F011E66AB94, 0x3831A3C606296B42,
		0xFD7FF81881332C89, 0x61A3F6474FF236C6}
	const mask = 0xA79A63F585D37BF0
	n := ch & 7
	v := ch
	for i := uint64(0); i < n; i++ {
		v = rol8(v)
	}
	var k uint64
	if (v & 1) == ((0x78 >> n) & 1) {
		k = even[n]
	} else {
		v = v ^ rol8(v)
		k = odd[n]
	}
	return v ^ (rol8(v) & mask) ^ k
}

// HIDDevice is implemented per platform.
type HIDDevice interface {
	SetFeature(data []byte) error
	GetFeature(id byte, n int) ([]byte, error)
	Write(data []byte) error
	Read(timeout time.Duration) ([]byte, error) // nil, nil on timeout
	Close() error
	Kind() string // "usb" of "bluetooth"
}

type SpeedEditor struct {
	dev       HIDDevice
	id        string // zie deviceID
	authUntil time.Time
}

// errNotUsable: HID-interface van de Speed Editor zonder feature-rapporten (niet de bedieningsinterface).
var errNotUsable = errors.New("geen bruikbare interface")

func (s *SpeedEditor) Authenticate() error {
	z := make([]byte, 8)
	if err := s.dev.SetFeature(append([]byte{6, 0}, z...)); err != nil {
		return err
	}
	d, err := s.dev.GetFeature(6, 10)
	if err != nil || len(d) < 10 || d[0] != 6 || d[1] != 0 {
		return errors.New("auth: geen challenge")
	}
	ch := binary.LittleEndian.Uint64(d[2:10])
	if err := s.dev.SetFeature(append([]byte{6, 1}, z...)); err != nil {
		return err
	}
	d, err = s.dev.GetFeature(6, 10)
	if err != nil || len(d) < 2 || d[1] != 2 {
		return errors.New("auth: geen response")
	}
	r := make([]byte, 8)
	binary.LittleEndian.PutUint64(r, authResponse(ch))
	if err := s.dev.SetFeature(append([]byte{6, 3}, r...)); err != nil {
		return err
	}
	d, err = s.dev.GetFeature(6, 10)
	if err != nil || len(d) < 4 || d[1] != 4 {
		return errors.New("auth: geweigerd")
	}
	t := int(binary.LittleEndian.Uint16(d[2:4]))
	if t == 0 {
		t = 600
	}
	if t-60 < 30 {
		t = 90
	}
	s.authUntil = time.Now().Add(time.Duration(t-60) * time.Second)
	return nil
}

func (s *SpeedEditor) SetLeds(mask uint32) error {
	b := make([]byte, 5)
	b[0] = 2
	binary.LittleEndian.PutUint32(b[1:], mask)
	return s.dev.Write(b)
}

func (s *SpeedEditor) SetJogLeds(mask byte) error { return s.dev.Write([]byte{4, mask}) }

func (s *SpeedEditor) SetJogModeRelative() error {
	return s.dev.Write([]byte{3, 0, 0, 0, 0, 0, 255})
}

func (s *SpeedEditor) Close() {
	s.SetLeds(0)
	s.SetJogLeds(0)
	s.dev.Close()
}

func connKind(path string) string {
	p := strings.ToLower(path)
	if strings.Contains(p, "{00001812-0000-1000-8000-00805f9b34fb}") || strings.Contains(p, "bthle") ||
		strings.Contains(p, "bthenum") || strings.Contains(p, "vid&02") {
		return "bluetooth"
	}
	return "usb"
}
