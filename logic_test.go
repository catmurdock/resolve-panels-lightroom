//go:build !windows

package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- hulpmiddelen ----

type fakeDev struct {
	mu     sync.Mutex
	writes [][]byte
}

func (d *fakeDev) SetFeature([]byte) error              { return nil }
func (d *fakeDev) GetFeature(byte, int) ([]byte, error) { return nil, nil }
func (d *fakeDev) Read(time.Duration) ([]byte, error)   { return nil, nil }
func (d *fakeDev) Close() error                         { return nil }
func (d *fakeDev) Write(b []byte) error {
	d.mu.Lock()
	d.writes = append(d.writes, append([]byte{}, b...))
	d.mu.Unlock()
	return nil
}
func (d *fakeDev) lastLeds() uint32 {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := len(d.writes) - 1; i >= 0; i-- {
		if d.writes[i][0] == 2 {
			return binary.LittleEndian.Uint32(d.writes[i][1:])
		}
	}
	return 0
}

var titles = map[string]string{
	"library": "Cat - Adobe Photoshop Lightroom Classic - Library",
	"develop": "Cat - Adobe Photoshop Lightroom Classic - Develop",
}

// inModule: de nagebootste Lightroom-venstertitel op een module zetten.
func inModule(r *Runner, m string) {
	stubFgText = titles[m]
	r.setDetected(m)
}

func newTestBridge(t *testing.T, lr *LRLink) (*bridge, *Runner, *fakeDev) {
	cs := &ConfigStore{cfg: defaultConfig(), path: filepath.Join(t.TempDir(), "c.json")}
	r := NewRunner(cs, lr)
	r.osd = startOSD()
	dev := &fakeDev{}
	b := newBridge(r, &SpeedEditor{dev: dev})
	resetStub()
	return b, r, dev
}

func resetStub() {
	stubMu.Lock()
	stubSent, stubOSD = nil, nil
	stubMu.Unlock()
}

func sent() []string {
	stubMu.Lock()
	defer stubMu.Unlock()
	var out []string
	for _, c := range stubSent {
		out = append(out, comboStr(c))
	}
	return out
}

func comboStr(c Combo) string {
	names := map[uint16]string{0x10: "Shift", 0x11: "Ctrl", 0x12: "Alt", 0x25: "Left", 0x27: "Right", 0xBB: "=", 0xBD: "-", 0xBC: ",", 0xBE: "."}
	var p []string
	for _, v := range c {
		if n, ok := names[v]; ok {
			p = append(p, n)
		} else {
			p = append(p, string(rune(v)))
		}
	}
	return strings.Join(p, "+")
}

func press(b *bridge, keys ...string) { b.onKeys(keys) }

// ---- configuratie ----

func TestDefaultsValid(t *testing.T) {
	c := defaultConfig()
	check := func(where string, l Layer) {
		for _, set := range []map[string]string{l.Keymap, l.Long} {
			for k, v := range set {
				if err := validAction(v); err != nil {
					t.Fatalf("%s%s: %v", where, k, err)
				}
			}
		}
		for _, set := range []map[string]JogMode{l.JogModes, l.Hold} {
			for k, m := range set {
				for _, v := range []string{m.Left, m.Right} {
					if err := validAction(v); err != nil {
						t.Fatalf("%s%s: %v", where, k, err)
					}
				}
			}
		}
	}
	check("", c.Layer)
	for id, l := range c.Pages {
		check(id+"/", l)
	}
	for _, w := range wheelPresets {
		if validAction(w.Mode.Left) != nil || validAction(w.Mode.Right) != nil {
			t.Fatal("wielpreset", w.NL)
		}
	}
	for _, g := range presetGroups {
		for _, p := range g.Items {
			if err := validAction(p.A); err != nil {
				t.Fatal("preset", p.A, err)
			}
		}
	}
}

func TestValidAction(t *testing.T) {
	ok := []string{"Shift+5", "page:next", "lr:inc:Exposure", "lr:reset:Contrast", "lr:cmd:autotone",
		"lr:module:develop", "Shift+5; Ctrl+Alt+Shift+E", "lr:dec:exposure"}
	bad := []string{"Ctrl+Foo", "lr:inc:Bogus", "lr:cmd:x", "lr:inc", "page:nope", "1;2;3;4;5;6;7;8;9"}
	for _, a := range ok {
		if err := validAction(a); err != nil {
			t.Errorf("%q: %v", a, err)
		}
	}
	for _, a := range bad {
		if validAction(a) == nil {
			t.Errorf("%q zou ongeldig moeten zijn", a)
		}
	}
}

func TestInheritance(t *testing.T) {
	c := defaultConfig()
	if c.JogFor("develop", "JOG").Right != "lr:inc:Exposure:0.05" || c.JogFor("library", "JOG").Right != "Right" {
		t.Fatal("jog")
	}
	if c.JogFor("library", "SCRL").Right != "lr:inc:Exposure:0.05" || c.JogFor("other", "SCRL").Right != "Ctrl+=" {
		t.Fatal("scrl")
	}
	if _, ok := c.HoldFor("develop", "APPND"); !ok {
		t.Fatal("hold develop")
	}
	if _, ok := c.HoldFor("other", "APPND"); ok {
		t.Fatal("hold overige hoort leeg")
	}
	c.Hold["CAM9"] = lrJog("x", "Tint", 100, 10)
	c.Pages["develop"].Hold["CAM9"] = JogMode{} // uit op deze pagina
	if _, ok := c.HoldFor("develop", "CAM9"); ok {
		t.Fatal("hold uit op pagina")
	}
	if _, ok := c.HoldFor("library", "CAM9"); !ok {
		t.Fatal("hold erven")
	}
	if c.LongFor("develop", "CAM3") != "3" {
		t.Fatal("long erven")
	}
}

func TestImportV1(t *testing.T) {
	v1 := `{"language":"en","startEnabled":true,"appFilter":"lightroom.exe","autoPage":false,
	"jogModes":{"JOG":{"label":"Helderheid","left":"-","right":"=","step":120,"intervalMs":40}},
	"keymap":{"CAM1":"Shift+1","RIPL_DEL":"Delete"},
	"pages":{"develop":{"keymap":{"CAM1":"1"},"jogModes":{}}}}`
	c := importV1([]byte(v1))
	if c.Language != "en" || !c.StartEnabled || c.AutoPage {
		t.Fatal("algemeen", c.Language, c.StartEnabled, c.AutoPage)
	}
	if c.Keymap["RIPL_DEL"] != "Delete" || c.Pages["develop"].Keymap["CAM1"] != "1" {
		t.Fatal("knoppen")
	}
	if c.JogFor("develop", "JOG").Right != "lr:inc:Exposure:0.05" || c.Long["CAM1"] != "1" {
		t.Fatal("V2-standaard")
	}
}

func TestLoadConfigFirstRunImportsV1(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("APPDATA", dir)
	defer os.Unsetenv("APPDATA")
	os.MkdirAll(filepath.Join(dir, "SpeedEditorLR"), 0o755)
	os.WriteFile(filepath.Join(dir, "SpeedEditorLR", "config.json"), []byte(`{"keymap":{"SMTH_CUT":"F11"}}`), 0o644)
	c := loadConfig().Get()
	if c.Keymap["SMTH_CUT"] != "F11" {
		t.Fatal("V1-import")
	}
	if _, err := os.Stat(filepath.Join(dir, "SpeedEditorLR2", "config.json")); err != nil {
		t.Fatal("V2-config niet opgeslagen")
	}
	c2 := loadConfig().Get() // tweede keer: eigen config
	if c2.Keymap["SMTH_CUT"] != "F11" || c2.JogFor("develop", "JOG").Right != "lr:inc:Exposure:0.05" {
		t.Fatal("herladen")
	}
}

func TestModuleFromTitle(t *testing.T) {
	cases := map[string]string{
		"Lightroom Catalog-v13 - Adobe Photoshop Lightroom Classic - Develop": "develop",
		"Catalogus - Adobe Photoshop Lightroom Classic - Bibliotheek":         "library",
		"Catalogus - Adobe Photoshop Lightroom Classic - Afdrukken":           "other",
		"Adobe Photoshop Lightroom Classic":                                   "",
	}
	for title, want := range cases {
		if got := moduleFromTitle(title); got != want {
			t.Errorf("%q: %q, wil %q", title, got, want)
		}
	}
}

// ---- knoppen ----

func TestShortPressImmediate(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	press(b, "IN")
	if s := sent(); len(s) != 1 || s[0] != "P" {
		t.Fatal(s)
	}
	press(b)
}

func TestLongPress(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	// kort: actie pas bij loslaten (CAM3 heeft een lange functie)
	press(b, "CAM3")
	if len(sent()) != 0 {
		t.Fatal("te vroeg", sent())
	}
	press(b)
	if s := sent(); len(s) != 1 || s[0] != "Shift+3" {
		t.Fatal("kort", s)
	}
	// lang: na de drempel, nog tijdens vasthouden
	resetStub()
	press(b, "CAM3")
	b.held["CAM3"].at = time.Now().Add(-time.Second)
	b.tick()
	if s := sent(); len(s) != 1 || s[0] != "3" {
		t.Fatal("lang", s)
	}
	press(b)
	if len(sent()) != 1 {
		t.Fatal("na loslaten niets meer", sent())
	}
}

func TestHoldWheelFallback(t *testing.T) {
	b, r, _ := newTestBridge(t, nil) // geen plugin
	inModule(r, "develop")
	press(b, "APPND")                   // vasthouden = Hooglichten
	b.onJog(degrees(4) + 2*perTurn(40)) // drempel + 2 stappen
	press(b)
	s := sent()
	if len(s) != 2 || s[0] != "=" {
		t.Fatal("zonder plugin: geselecteerde regelaar", s)
	}
	stubMu.Lock()
	osd := strings.Join(stubOSD, "|")
	stubMu.Unlock()
	if !strings.Contains(osd, "plugin") {
		t.Fatal("melding ontbreekt", osd)
	}
}

func TestJogAccelAndInterval(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	b.onJog(degrees(4) + perTurn(24)*5) // bladeren: geen versnelling → 1 stap, rest weg
	if s := sent(); len(s) != 1 || s[0] != "Right" {
		t.Fatal(s)
	}
	b.onJog(perTurn(24)) // binnen interval: genegeerd
	if len(sent()) != 1 {
		t.Fatal("interval")
	}
	resetStub()
	b.lastJump = time.Time{}
	b.onJog(-perTurn(24))
	if s := sent(); len(s) != 1 || s[0] != "Left" {
		t.Fatal(s)
	}
}

func TestMacroAndPage(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	cfg := r.cfg.Get()
	cfg.Keymap["SMTH_CUT"] = "Shift+5; Ctrl+Alt+Shift+E"
	r.cfg.Set(cfg)
	press(b, "SMTH_CUT")
	if s := sent(); len(s) != 2 || s[0] != "Shift+5" || s[1] != "Ctrl+Alt+Shift+E" {
		t.Fatal(s)
	}
	press(b)
	press(b, "VIDEO_ONLY") // page:next
	if r.ActivePage() != "develop" {
		t.Fatal(r.ActivePage())
	}
}

func TestInactiveWhenNotLightroom(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	stubFgExe = "chrome.exe"
	defer func() { stubFgExe = "lightroom.exe" }()
	press(b, "IN")
	press(b)
	b.onJog(1000)
	if len(sent()) != 0 {
		t.Fatal(sent())
	}
}

// ---- Lightroom-plugin: opdrachten via TCP, terugkanaal via link.txt ----

type fakeLR struct {
	ln   net.Listener
	got  chan string
	path string
	mu   sync.Mutex
	seq  int
}

func startFakeLR(t *testing.T) *fakeLR {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", lrToPort))
	if err != nil {
		t.Skip("poort bezet:", err)
	}
	f := &fakeLR{ln: ln, got: make(chan string, 100), path: filepath.Join(t.TempDir(), "link.txt")}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				sc := bufio.NewScanner(c)
				for sc.Scan() {
					f.got <- sc.Text()
				}
			}(c)
		}
	}()
	return f
}

// write zet link.txt zoals de plugin dat doet.
func (f *fakeLR) write(state, val string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	body := "HB 1 2.0.6\n" + state + "\n"
	if val != "" {
		f.seq++
		body += fmt.Sprintf("VAL %d %s\n", f.seq, val)
	}
	os.WriteFile(f.path, []byte(body+"END\n"), 0o644)
	// mtime zeker laten veranderen (bestandssysteem-resolutie)
	n := time.Now().Add(time.Duration(f.seq) * time.Millisecond)
	os.Chtimes(f.path, n, n)
}

func (f *fakeLR) close() { f.ln.Close() }

func waitFor(t *testing.T, cond func() bool, what string) {
	for i := 0; i < 150; i++ {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timeout:", what)
}

func expectMsg(t *testing.T, f *fakeLR, want string) {
	for {
		select {
		case m := <-f.got:
			if (m == "PING" && want != "PING") || (m == "SESSION" && want != "SESSION") {
				continue // keepalive / nieuwe verbinding
			}
			if m != want {
				t.Fatalf("plugin kreeg %q, wil %q", m, want)
			}
			return
		case <-time.After(3 * time.Second):
			t.Fatal("geen bericht, wil", want)
		}
	}
}

func TestPluginEndToEnd(t *testing.T) {
	f := startFakeLR(t)
	defer f.close()
	f.write("STATE library 0 none 0", "Exposure 0.1") // oude waarde: niet tonen
	lr := &LRLink{linkPath: f.path}
	var vals []string
	var mu sync.Mutex
	lr.OnValue = func(p string, v float64) { mu.Lock(); vals = append(vals, fmt.Sprintf("%s=%g", p, v)); mu.Unlock() }
	go lr.Run()
	defer lr.Stop()
	expectMsg(t, f, "SESSION")
	waitFor(t, lr.Connected, "verbonden")

	b, r, dev := newTestBridge(t, lr)
	lr.OnState = func(st LRState) { r.setDetected(moduleToPage(st.Module)); r.markLeds() }
	f.write("STATE develop 3 red 1", "")
	waitFor(t, func() bool { return r.ActivePage() == "develop" }, "module via plugin")

	// LEDs: 3 sterren + rood label
	b.updateLeds()
	want := uint32(1<<ledBits["CAM1"] | 1<<ledBits["CAM2"] | 1<<ledBits["CAM3"] | 1<<ledBits["CAM6"])
	if got := dev.lastLeds(); got != want {
		t.Fatalf("leds %b, wil %b", got, want)
	}

	// wiel in Ontwikkelen = belichting via plugin (hier zonder versnelling: precies)
	c0 := r.cfg.Get()
	j0 := c0.Pages["develop"].JogModes["JOG"]
	j0.Accel = false
	c0.Pages["develop"].JogModes["JOG"] = j0
	r.cfg.Set(c0)
	b.onJog(degrees(4) + perTurn(40)*3) // drempel + 3 stappen
	expectMsg(t, f, "INC Exposure 3 0.05")
	// nauwkeurig: halve stappen worden bewaard, niet weggegooid
	b.lastJump = time.Time{}
	b.onJog(perTurn(40) / 2)
	b.onJog(perTurn(40) / 2)
	expectMsg(t, f, "INC Exposure 1 0.05")
	// binnen de minimale tijd: optellen en daarna in één keer
	b.onJog(perTurn(40))
	b.onJog(perTurn(40))
	b.lastJump = time.Time{}
	b.onJog(10)
	expectMsg(t, f, "INC Exposure 2 0.05")
	b.lastJump = time.Time{}
	b.onJog(-(perTurn(40) + 10)) // rest 10 - stap - 10 = -1 stap
	expectMsg(t, f, "DEC Exposure 1 0.05")
	// vasthouden + wiel
	press(b, "TRIM_IN")                                // vasthouden = Temperatuur
	b.lastJump, b.lastJogAt = time.Time{}, time.Time{} // na stilstand: geen snelheid
	b.onJog(degrees(4) + 2*perTurn(40))
	expectMsg(t, f, "INC Temperature 2")
	press(b)
	// waarde terug via het bestand → melding
	f.write("STATE develop 3 red 1", "Exposure 0.35")
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(vals) == 1 }, "waarde")
	if vals[0] != "Exposure=0.35" {
		t.Fatal(vals)
	}
	// Lightroom weg (geen hartslag meer) → niet verbonden
	f.close()
	old := time.Now().Add(-10 * time.Second)
	os.Chtimes(f.path, old, old)
	waitFor(t, func() bool { return !lr.Connected() }, "verbroken")
}

// Exe opnieuw gestart: nieuwe verbinding moet gewoon weer werken.
func TestReconnectAfterExeRestart(t *testing.T) {
	f := startFakeLR(t)
	defer f.close()
	f.write("STATE library 2 none 0", "")
	lr1 := &LRLink{linkPath: f.path}
	go lr1.Run()
	waitFor(t, lr1.Connected, "eerste exe")
	lr1.Stop()
	lr2 := &LRLink{linkPath: f.path}
	go lr2.Run()
	defer lr2.Stop()
	go func() { // hartslag zoals de plugin
		for i := 0; i < 20; i++ {
			f.write("STATE library 2 none 0", "")
			time.Sleep(100 * time.Millisecond)
		}
	}()
	waitFor(t, lr2.Connected, "tweede exe")
	if st, _ := lr2.State(); st.Rating != 2 {
		t.Fatal(st)
	}
}

func TestICO(t *testing.T) {
	b := makeICO(colActive)
	if binary.LittleEndian.Uint16(b[2:]) != 1 || len(b) != 22+40+32*32*4+128 {
		t.Fatal(len(b))
	}
}

func TestPluginEmbedded(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("APPDATA", dir)
	defer os.Unsetenv("APPDATA")
	if pluginStatus() != "missing" {
		t.Fatal("hoort missing")
	}
	if err := installPlugin(); err != nil {
		t.Fatal(err)
	}
	if pluginStatus() != "ok" {
		t.Fatal(pluginStatus())
	}
	os.WriteFile(filepath.Join(pluginTarget(), "Init.lua"), []byte("oud"), 0o644)
	if pluginStatus() != "outdated" {
		t.Fatal("outdated")
	}
}

func TestOSDKinds(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	c := r.cfg.Get()
	c.OSDKeys = false
	r.cfg.Set(c)
	press(b, "IN")
	press(b)
	press(b, "SHTL") // wielwissel: andere soort, blijft aan
	press(b)
	stubMu.Lock()
	got := append([]string{}, stubOSD...)
	stubMu.Unlock()
	if len(got) != 1 || !strings.HasPrefix(got[0], "Wiel") {
		t.Fatal(got)
	}
}

func TestWheelProtection(t *testing.T) {
	b, r, _ := newTestBridge(t, nil)
	inModule(r, "library")
	// kleine aanraking: onder de drempel, niets
	b.onJog(200)
	if len(sent()) != 0 {
		t.Fatal("drempel", sent())
	}
	// na stilstand telt de drempel opnieuw
	b.lastJogAt = time.Now().Add(-time.Second)
	b.onJog(200)
	if len(sent()) != 0 {
		t.Fatal("stilstand", sent())
	}
	// doorgedraaid: eerste stap na drempel
	b.onJog(degrees(4) + perTurn(24))
	if s := sent(); len(s) != 1 || s[0] != "Right" {
		t.Fatal("na drempel", s)
	}
	// vlak na een knopdruk: wiel genegeerd
	press(b, "IN")
	press(b)
	resetStub()
	b.lastJump = time.Time{}
	b.onJog(degrees(4) + perTurn(24))
	if len(sent()) != 0 {
		t.Fatal("knop-bescherming", sent())
	}
	// terwijl een gewone knop vast zit: ook genegeerd
	press(b, "CAM6")
	b.lastKeyEvt = time.Time{}
	b.onJog(degrees(4) + perTurn(24))
	press(b)
	if s := sent(); len(s) != 1 || s[0] != "6" {
		t.Fatal("knop vast", s)
	}
	// wiel uit via actie
	resetStub()
	c := r.cfg.Get()
	c.Keymap["SMTH_CUT"] = "wheel:toggle"
	r.cfg.Set(c)
	press(b, "SMTH_CUT")
	press(b)
	if r.cfg.Get().WheelEnabled {
		t.Fatal("wiel hoort uit")
	}
	b.lastKeyEvt, b.lastJump, b.lastJogAt = time.Time{}, time.Time{}, time.Time{}
	b.onJog(degrees(4) + perTurn(24))
	if len(sent()) != 0 {
		t.Fatal("wiel uit", sent())
	}
}

func TestMigrateV2(t *testing.T) {
	old := `{"language":"nl","osd":false,"keymap":{"CAM1":"Shift+1","DIS":"0"},
	"pages":{"library":{"keymap":{},"long":{},"hold":{},"jogModes":{}},"develop":{"keymap":{},"long":{},"hold":{},"jogModes":{}},"other":{}}}`
	c, ok := parseConfig([]byte(old))
	if !ok {
		t.Fatal("parse")
	}
	if c.Keymap["AUDIO_ONLY"] != "0" || c.OSDKeys || !c.OSDValues || !c.WheelEnabled || c.WheelDeadzone != degrees(4) || c.Version != configVersion {
		t.Fatalf("%+v", c)
	}
	if _, ok := c.HoldFor("library", "APPND"); !ok {
		t.Fatal("library hold")
	}
	c2, _ := parseConfig([]byte(`{"keymap":{"AUDIO_ONLY":"F11"}}`))
	if c2.Keymap["AUDIO_ONLY"] != "F11" {
		t.Fatal("overschreven")
	}
	c3, _ := parseConfig([]byte(`{"version":2,"keymap":{}}`))
	if _, ok := c3.Keymap["AUDIO_ONLY"]; ok {
		t.Fatal("v2 hoort niet te migreren")
	}
}

// Echte instellingen van de gebruiker (V2 vóór deze update) moeten netjes migreren.
func TestDialIPv6(t *testing.T) {
	ln, err := net.Listen("tcp", "[::1]:58779")
	if err != nil {
		t.Skip("geen IPv6:", err)
	}
	defer ln.Close()
	go func() {
		c, _ := ln.Accept()
		if c != nil {
			c.Close()
		}
	}()
	c, err := dialLR(58779)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}

func TestConnKind(t *testing.T) {
	cases := map[string]string{
		`\\?\hid#vid_1edb&pid_da0e&mi_00#7&2b3c&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`:                                                 "usb",
		`\\?\hid#{00001812-0000-1000-8000-00805f9b34fb}_dev_vid&021edb_pid&da0e_rev&0001#9&1a2b&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`: "bluetooth",
	}
	for p, want := range cases {
		if got := connKind(p); got != want {
			t.Errorf("%s: %s", p, got)
		}
	}
}
func (d *fakeDev) Kind() string { return "usb" }

func TestMigrateV3Exposure(t *testing.T) {
	raw := `{"version":2,"jogModes":{"JOG":{"label":"x","left":"Left","right":"Right","step":360}},
	"pages":{"develop":{"jogModes":{"JOG":{"label":"Belichting","left":"lr:dec:Exposure","right":"lr:inc:Exposure","step":10,"intervalMs":30,"accel":true}}}}}`
	c, ok := parseConfig([]byte(raw))
	if !ok {
		t.Fatal("parse")
	}
	j := c.Pages["develop"].JogModes["JOG"]
	if j.Right != "lr:inc:Exposure:0.05" || j.Left != "lr:dec:Exposure:0.05" || j.Step != perTurn(40) || !j.Accel || j.IntervalMs != 30 || c.Version != configVersion {
		t.Fatalf("migratie: %+v v%d", j, c.Version)
	}
	if c.JogModes["JOG"].Right != "Right" {
		t.Fatal("andere wielfuncties mogen niet veranderen")
	}
	if err := validAction("lr:inc:Exposure:0.05"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"lr:inc:Exposure:0", "lr:inc:Exposure:abc", "lr:reset:Exposure:0.05"} {
		if validAction(bad) == nil {
			t.Fatal("zou ongeldig moeten zijn:", bad)
		}
	}
	if n := actionName("lr:inc:Exposure:0.05", "nl"); n != "Belichting + (0,05)" {
		t.Fatal(n)
	}
}

func TestJogAbsoluteMode(t *testing.T) {
	dev := &fakeDev{}
	cs := &ConfigStore{cfg: defaultConfig(), path: filepath.Join(t.TempDir(), "c.json")}
	r := NewRunner(cs, nil)
	b := newBridge(r, &SpeedEditor{dev: dev})
	r.calibrating.Store(true) // alleen optellen
	// absolute stand: posities 100, 150, 120 → verschillen 0, +50, -30
	for _, v := range []int{100, 150, 120} {
		b.onJogReport(1, v)
	}
	if got := r.calibSum.Load(); got != 20 {
		t.Fatalf("absoluut: som %d, wil 20", got)
	}
	// relatieve stand: waarde = verschil
	r.calibSum.Store(0)
	for _, v := range []int{30, -10} {
		b.onJogReport(0, v)
	}
	if got := r.calibSum.Load(); got != 20 {
		t.Fatalf("relatief: som %d, wil 20", got)
	}
	// in absolute stand wordt de relatieve stand opnieuw gevraagd
	found := false
	for _, w := range dev.writes {
		if len(w) == 7 && w[0] == 3 && w[1] == 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("relatieve stand niet opnieuw ingesteld")
	}
}

func TestBadCalibration(t *testing.T) {
	// v4-bestand met mislukte kalibratie (heen en weer gedraaid): terugschalen
	raw := fmt.Sprintf(`{"version":4,"wheelUnitsPerTurn":2592000,"wheelDeadzone":%d,
	"pages":{"develop":{"jogModes":{"JOG":{"label":"B","left":"lr:dec:Exposure:0.05","right":"lr:inc:Exposure:0.05","step":%d,"intervalMs":30}}}}}`,
		2592000*8/360, 2592000/20)
	c, ok := parseConfig([]byte(raw))
	if !ok || c.WheelUnitsPerTurn != 0 || c.WheelDeadzone != degrees(4) || c.Pages["develop"].JogModes["JOG"].Step != perTurn(40) {
		t.Fatalf("%v u=%d dz=%d step=%d", ok, c.WheelUnitsPerTurn, c.WheelDeadzone, c.Pages["develop"].JogModes["JOG"].Step)
	}
	// goede kalibratie blijft
	c2, _ := parseConfig([]byte(`{"version":5,"wheelUnitsPerTurn":1266763}`))
	if c2.WheelUnitsPerTurn != 1266763 {
		t.Fatal("goede kalibratie kwijt", c2.WheelUnitsPerTurn)
	}
}

func TestJogSpeedAccel(t *testing.T) {
	f := startFakeLR(t)
	defer f.close()
	f.write("STATE develop 0 none 0", "")
	lr := &LRLink{linkPath: f.path}
	go lr.Run()
	defer lr.Stop()
	expectMsg(t, f, "SESSION")
	waitFor(t, lr.Connected, "verbonden")
	b, r, _ := newTestBridge(t, lr)
	inModule(r, "develop")
	// draai in meldingen van 20 ms met een vaste snelheid (graden per seconde)
	turn := func(dps float64, reports int) {
		d := int(float64(nominalUnitsPerTurn) * dps / 360 * 0.02)
		for i := 0; i < reports; i++ {
			b.lastJogAt = time.Now().Add(-20 * time.Millisecond)
			b.lastJump = time.Time{}
			b.onJog(d)
		}
	}
	total := func() int {
		n := 0
		for {
			select {
			case m := <-f.got:
				var k int
				if _, err := fmt.Sscanf(m, "INC Exposure %d", &k); err == nil {
					n += k
				}
			case <-time.After(300 * time.Millisecond):
				return n
			}
		}
	}
	// langzaam (36°/s): precies 1 stap per 9°
	b.lastJogAt = time.Time{}
	turn(36, 1) // drempel opbouwen
	b.jogAcc, b.jogStarted = 0, true
	turn(36, 50) // 50 x 0,72° = 36° → 4 stappen van 9°
	if n := total(); n != 4 {
		t.Fatalf("langzaam: %d stappen, wil 4", n)
	}
	// snel (540°/s): zelfde 36°, maar 5x zoveel
	b.jogSpeed, b.jogAcc = 0, 0
	turn(540, 4) // 4 x 10,8° = 43,2° → 2 stappen x 5
	if n := total(); n < 8 {
		t.Fatalf("snel: %d stappen, wil minstens 8", n)
	}
	// vasthouden + draaien: geen minimale weerstand, eerste stap meteen
	for len(f.got) > 0 {
		<-f.got
	}
	press(b, "TRIM_IN")
	b.lastJogAt, b.lastJump, b.jogSpeed = time.Time{}, time.Time{}, 0
	b.onJog(perTurn(40))
	expectMsg(t, f, "INC Temperature 1")
	press(b)
	if accelFactor(30) != 1 || accelFactor(90) != 2 || accelFactor(2000) != 5 {
		t.Fatal("factor")
	}
}

func TestSmartLayout(t *testing.T) {
	c := defaultConfig()
	c.Language = "en"
	c.Keymap["CAM1"] = "F12" // eigen knop: wordt vervangen
	j := c.Pages["library"].JogModes
	j["JOG"] = lrJogFixed("Mine", "Exposure", "0.05", perTurn(40), 30) // wielfunctie: blijft
	s := applySmartLayout(c)
	if s.Keymap["CAM1"] != "Shift+1" || s.Keymap["SMTH_CUT"] != "Left" || s.Keymap["STOP_PLAY"] != "Right" || s.Keymap["LIVE_OWR"] != "wheel:toggle" {
		t.Fatalf("knoppen: %v", s.Keymap)
	}
	if s.Pages["library"].JogModes["JOG"].Label != "Mine" {
		t.Fatal("wielfunctie veranderd")
	}
	h, ok := s.HoldFor("library", "CLOSE_UP")
	if !ok || h.Right != "lr:inc:Shadows" || h.Label != "Shadows" {
		t.Fatalf("vasthouden: %+v", h)
	}
	if h, _ := s.HoldFor("develop", "SMART_INSRT"); h.Right != "lr:inc:Exposure:0.05" {
		t.Fatalf("belichting: %+v", h)
	}
	if len(s.Pages["library"].Hold) != 13 {
		t.Fatal("aantal regelaars", len(s.Pages["library"].Hold))
	}
	for k, a := range s.Keymap {
		if err := validAction(a); err != nil {
			t.Fatal(k, err)
		}
	}
	if c.Keymap["CAM1"] != "F12" {
		t.Fatal("origineel aangepast")
	}
}
