//go:build !windows

package main

import (
	"encoding/binary"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// authDev: nagebootste Speed Editor die het aanmelden doorloopt.
type authDev struct {
	fakeDev
	serial, kind string
	step         byte
	qmu          sync.Mutex
	queue        [][]byte
	closed       bool
}

func (d *authDev) SetFeature(b []byte) error { d.step = b[1]; return nil }
func (d *authDev) GetFeature(byte, int) ([]byte, error) {
	switch d.step {
	case 0:
		b := make([]byte, 10)
		b[0] = 6
		binary.LittleEndian.PutUint64(b[2:], 0x1122334455667788)
		return b, nil
	case 1:
		return []byte{6, 2, 0, 0, 0, 0, 0, 0, 0, 0}, nil
	}
	return []byte{6, 4, 0x58, 0x02, 0, 0, 0, 0, 0, 0}, nil
}
func (d *authDev) Read(time.Duration) ([]byte, error) {
	d.qmu.Lock()
	defer d.qmu.Unlock()
	if len(d.queue) > 0 {
		r := d.queue[0]
		d.queue = d.queue[1:]
		return r, nil
	}
	d.qmu.Unlock()
	time.Sleep(5 * time.Millisecond)
	d.qmu.Lock()
	return nil, nil
}
func (d *authDev) push(r []byte)  { d.qmu.Lock(); d.queue = append(d.queue, r); d.qmu.Unlock() }
func (d *authDev) Serial() string { return d.serial }
func (d *authDev) Kind() string   { return d.kind }
func (d *authDev) Close() error   { d.qmu.Lock(); d.closed = true; d.qmu.Unlock(); return nil }
func (d *authDev) blinks() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := 0
	for _, w := range d.writes {
		if w[0] == 2 && binary.LittleEndian.Uint32(w[1:]) == allLeds() {
			n++
		}
	}
	return n
}

func waitUntil(t *testing.T, what string, f func() bool) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("time-out: %s", what)
}

func TestMultipleEditors(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cs := &ConfigStore{cfg: defaultConfig(), path: filepath.Join(t.TempDir(), "c.json")}
	r := NewRunner(cs, nil)
	r.osd = startOSD()
	r.enabled.Store(true)

	a := &authDev{serial: "A1", kind: "usb"}
	b := &authDev{serial: "B2", kind: "bluetooth"}
	dup := &authDev{serial: "a1", kind: "bluetooth"} // zelfde als a, via Bluetooth
	const (
		pX     = `\\?\hid#vid_1edb&pid_da0e&mi_00&col02#8&1&0&0001#{4d1e55b2-f16f-11cf-88cb-001111000030}`
		pA     = `\\?\hid#vid_1edb&pid_da0e&mi_00#8&2&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`
		pDup   = `\\?\hid#{00001812-0000-1000-8000-00805f9b34fb}_dev_vid&021edb_pid&da0e_rev&0001_aa#9&3&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`
		pB     = `\\?\hid#{00001812-0000-1000-8000-00805f9b34fb}_dev_vid&021edb_pid&da0e_rev&0001_bb#9&4&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`
		pKbd   = `\\?\hid#vid_1edb&pid_da0b&mi_00#8&5&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`
		pOther = `\\?\hid#vid_046d&pid_c52b&mi_00#8&6&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`
	)
	devs := map[string]HIDDevice{pA: a, pB: b, pDup: dup}
	var kbdMu sync.Mutex
	kbdOn := true
	oldL, oldO := listEditors, openEditor
	defer func() { listEditors, openEditor = oldL, oldO }()
	listEditors = func() []string {
		l := []string{pX, pA, pDup, pB, pOther}
		kbdMu.Lock()
		if kbdOn {
			l = append(l, pKbd)
		}
		kbdMu.Unlock()
		return l
	}
	openEditor = func(p string) (HIDDevice, error) {
		switch p {
		case pX:
			return nil, errNotUsable
		case pKbd, pOther:
			t.Errorf("niet-ondersteund apparaat mag niet geopend worden: %s", p)
			return nil, errNotUsable
		}
		return devs[p], nil
	}
	go r.Run()
	defer r.quit.Store(true)

	waitUntil(t, "twee actieve Speed Editors + toetsenbord", func() bool {
		n := 0
		for _, d := range r.Devices() {
			if d.Status == "active" {
				n++
			}
		}
		return n == 2 && len(r.Devices()) == 3
	})
	all := r.Devices()
	var d []DevInfo
	var kbd DevInfo
	for _, x := range all {
		if x.Supported {
			d = append(d, x)
		} else {
			kbd = x
		}
	}
	if d[0].Name != "Speed Editor 1" || d[1].Name != "Speed Editor 2" || d[0].Kind != "usb" || d[1].Kind != "bluetooth" {
		t.Fatalf("apparaten: %+v", all)
	}
	if kbd.Type != "editorkeyboard" || kbd.Name != "Editor Keyboard" || kbd.Status != "unsupported" {
		t.Fatalf("toetsenbord: %+v", kbd)
	}
	// toetsenbord los: kaart weg
	kbdMu.Lock()
	kbdOn = false
	kbdMu.Unlock()
	waitUntil(t, "toetsenbord weg", func() bool { return len(r.Devices()) == 2 })
	if !dup.closed {
		t.Fatal("dubbel apparaat (zelfde serienummer) niet gesloten")
	}
	if r.Status() != "active" {
		t.Fatalf("status %q", r.Status())
	}

	// batterij per apparaat
	b.push([]byte{0x07, 0, 42})
	waitUntil(t, "batterij b", func() bool { return r.Devices()[1].Battery == 42 })
	if r.Devices()[0].Battery != -1 {
		t.Fatalf("batterij van a mag niet veranderen: %+v", r.Devices()[0])
	}
	if _, batt, _ := r.Summary(); batt != 42 {
		t.Fatalf("laagste batterij %d", batt)
	}

	// eigen naam
	c := cs.Get()
	c.DeviceNames = map[string]string{d[1].ID: "Bureau"}
	cs.Set(c)
	if r.Devices()[1].Name != "Bureau" {
		t.Fatalf("naam: %+v", r.Devices()[1])
	}

	// identificeren: alleen a knippert
	if !r.Identify(d[0].ID) {
		t.Fatal("identify")
	}
	waitUntil(t, "a knippert", func() bool { return a.blinks() > 0 })
	if b.blinks() != 0 {
		t.Fatal("b mag niet knipperen")
	}

	// batterij onthouden voor de volgende keer
	if lvl, _, ok := loadBattery(d[1].ID); !ok || lvl != 42 {
		t.Fatalf("batterij niet onthouden: %d %v", lvl, ok)
	}

	// uitzetten: alles losgelaten
	r.enabled.Store(false)
	waitUntil(t, "losgelaten", func() bool { return len(r.Devices()) == 0 })
	if r.Status() != "off" {
		t.Fatalf("status na uitzetten %q", r.Status())
	}
	waitUntil(t, "a en b gesloten", func() bool { return a.closed && b.closed })
}

func TestTypeForPath(t *testing.T) {
	for p, want := range map[string]string{
		`\\?\hid#vid_1edb&pid_da0e&mi_00#8&2#{x}`:                                           "speededitor",
		`\\?\HID#{00001812-0000-1000-8000-00805F9B34FB}_Dev_VID&021edb_PID&da0e_REV&0001_x`: "speededitor",
		`\\?\hid#vid_1edb&pid_da10&mi_00#8&2#{x}`:                                           "editorkeyboard",
		`\\?\hid#vid_1edb&pid_da11&mi_00#8&2#{x}`:                                           "replayeditor",
		`\\?\hid#vid_1edb&pid_ffff&mi_00#8&2#{x}`:                                           "",
		`\\?\hid#vid_046d&pid_da0e&mi_00#8&2#{x}`:                                           "",
	} {
		ty, ok := typeForPath(p)
		if (want == "") == ok || ty.ID != want {
			t.Errorf("%s: %q %v, verwacht %q", p, ty.ID, ok, want)
		}
	}
}
