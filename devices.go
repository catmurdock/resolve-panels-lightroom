package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Meerdere Speed Editors tegelijk: elk aangesloten exemplaar krijgt een eigen
// sessie (eigen knoppen, wiel en lampjes); de instellingen zijn gedeeld.

// DevInfo is wat het venster en het tray-menu van een apparaat laten zien.
type DevInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`     // speededitor, editorkeyboard, …
	TypeName  string `json:"typeName"` // "Speed Editor"
	Supported bool   `json:"supported"`
	Kind      string `json:"kind"`    // usb, bluetooth
	Battery   int    `json:"battery"` // 0-100, -1 = onbekend
	Charging  bool   `json:"charging"`
	Status    string `json:"status"` // connecting, active, authfail, lost, unsupported
}

type devState struct {
	DevInfo
	path          string
	order         int
	battWarned    bool
	identifyUntil time.Time
}

// deviceID: serienummer als de Speed Editor dat geeft (zelfde apparaat via USB
// en Bluetooth = één apparaat), anders afgeleid van het apparaatpad.
func deviceID(dev HIDDevice, path string) string {
	if s, ok := dev.(interface{ Serial() string }); ok {
		if sn := strings.TrimSpace(s.Serial()); sn != "" {
			return "sn-" + strings.ToLower(sn)
		}
	}
	h := sha1.Sum([]byte(strings.ToLower(path)))
	return "p-" + hex.EncodeToString(h[:4])
}

// Devices: aangesloten apparaten in volgorde van aansluiten, met naam.
func (r *Runner) Devices() []DevInfo {
	names := r.cfg.Get().DeviceNames
	type item struct {
		DevInfo
		order int
	}
	r.mu.Lock()
	list := make([]item, 0, len(r.devs))
	for _, d := range r.devs {
		list = append(list, item{d.DevInfo, d.order}) // kopie onder slot
	}
	r.mu.Unlock()
	sort.Slice(list, func(i, j int) bool { return list[i].order < list[j].order })
	out := make([]DevInfo, len(list))
	perType, nth := map[string]int{}, map[string]int{}
	for _, d := range list {
		perType[d.Type]++
	}
	for i, d := range list {
		out[i] = d.DevInfo
		nth[d.Type]++
		out[i].Name = names[d.ID]
		if out[i].Name == "" {
			out[i].Name = d.TypeName
			if perType[d.Type] > 1 {
				out[i].Name += fmt.Sprintf(" %d", nth[d.Type])
			}
		}
	}
	return out
}

func (r *Runner) devName(id string) string {
	for _, d := range r.Devices() {
		if d.ID == id {
			return d.Name
		}
	}
	return "Speed Editor"
}

func (r *Runner) addDev(id, path, kind string, t DevType) {
	st := "connecting"
	if !t.Supported {
		st = "unsupported"
	}
	r.mu.Lock()
	r.devOrder++
	r.devs[id] = &devState{DevInfo: DevInfo{ID: id, Kind: kind, Type: t.ID, TypeName: t.Name, Supported: t.Supported,
		Battery: -1, Status: st}, path: path, order: r.devOrder}
	r.mu.Unlock()
	r.recalcStatus()
}

func (r *Runner) removeDev(id string) {
	r.mu.Lock()
	delete(r.devs, id)
	r.mu.Unlock()
	r.devEpoch.Add(1)
	r.recalcStatus()
}

func (r *Runner) hasDev(id, path string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.devs[id]; ok && id != "" {
		return true
	}
	for _, d := range r.devs {
		if d.path == path && path != "" {
			return true
		}
	}
	return false
}

func (r *Runner) setDevStatus(id, st string) {
	r.mu.Lock()
	if d := r.devs[id]; d != nil {
		d.Status = st
	}
	r.mu.Unlock()
	r.recalcStatus()
}

// recalcStatus: "active" zodra er één apparaat werkt.
func (r *Runner) recalcStatus() {
	r.mu.Lock()
	st := ""
	for _, d := range r.devs {
		if d.Status == "unsupported" {
			continue
		}
		if d.Status == "active" {
			st = "active"
			break
		}
		if st == "" || d.Status == "authfail" {
			st = d.Status
		}
	}
	r.mu.Unlock()
	switch st {
	case "":
		if r.enabled.Load() && r.Status() != "paused" {
			r.setStatus("waiting")
		}
	case "connecting":
		r.setStatus("waiting")
	default:
		r.setStatus(st)
	}
	r.notify()
}

func (r *Runner) setBattery(id string, level int, charging bool) {
	if level > 100 {
		level = 100
	}
	r.mu.Lock()
	d := r.devs[id]
	if d == nil {
		r.mu.Unlock()
		return
	}
	changed := d.Battery != level || d.Charging != charging
	d.Battery, d.Charging = level, charging
	warn := false
	if level >= 0 && level <= 15 && !charging {
		warn = !d.battWarned
		d.battWarned = true
	} else if level > 20 || charging {
		d.battWarned = false
	}
	r.mu.Unlock()
	if warn {
		msg := fmt.Sprintf(tr(r.lang(), "battLow"), level)
		if len(r.Devices()) > 1 {
			msg = r.devName(id) + ": " + msg
		}
		r.say(osdSystem, msg)
	}
	if changed {
		r.notify()
		if level >= 0 {
			saveBattery(id, level, charging)
		}
	}
}

// Identify laat de lampjes van één apparaat even knipperen (welke is welke?).
func (r *Runner) Identify(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	d := r.devs[id]
	if d == nil {
		return false
	}
	d.identifyUntil = time.Now().Add(3 * time.Second)
	return true
}

func (r *Runner) identifying(id string) (time.Time, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d := r.devs[id]; d != nil && !d.identifyUntil.IsZero() {
		return d.identifyUntil, true
	}
	return time.Time{}, false
}

func (r *Runner) clearIdentify(id string) {
	r.mu.Lock()
	if d := r.devs[id]; d != nil {
		d.identifyUntil = time.Time{}
	}
	r.mu.Unlock()
}

// markLeds: lampjes van alle apparaten opnieuw zetten (bijv. andere foto).
func (r *Runner) markLeds() { r.ledGen.Add(1) }

// Summary voor het tray-menu: verbinding, laagste batterij, laadt.
func (r *Runner) Summary() (devs []DevInfo, battery int, charging bool) {
	devs = r.Devices()
	battery = -1
	for _, d := range devs {
		if d.Battery >= 0 && (battery < 0 || d.Battery < battery) {
			battery, charging = d.Battery, d.Charging
		}
	}
	return
}

// Vervangbaar in tests.
var (
	listEditors = blackmagicPaths
	openEditor  = openSpeedEditorAt
)

// Run zoekt steeds naar (nieuwe) Speed Editors en start per apparaat een sessie.
func (r *Runner) Run() {
	skip := map[string]bool{} // interfaces die geen bedieningsinterface zijn, of dubbel
	epoch := r.devEpoch.Load()
	for !r.quit.Load() {
		if !r.shouldHold() {
			r.dropUnsupported()
			time.Sleep(500 * time.Millisecond)
			continue
		}
		if e := r.devEpoch.Load(); e != epoch { // apparaat weg: opnieuw proberen
			epoch, skip = e, map[string]bool{}
		}
		seen := map[string]bool{}
		for _, p := range listEditors() {
			t, ok := typeForPath(p)
			if !ok {
				continue
			}
			if !t.Supported {
				// herkend maar (nog) niet te bedienen: alleen een kaart, niet openen
				id := "u-" + t.ID + "-" + connKind(p)
				seen[id] = true
				if !r.hasDev(id, "") {
					r.addDev(id, p, connKind(p), t)
					logf("%s gevonden via %s (nog niet ondersteund)", t.Name, connKind(p))
				}
				continue
			}
			if skip[p] || r.hasDev("", p) {
				continue
			}
			dev, err := openEditor(p)
			if err == errNotUsable {
				skip[p] = true
				continue
			}
			if err != nil {
				continue
			}
			id := deviceID(dev, p)
			if r.hasDev(id, "") {
				dev.Close() // zelfde Speed Editor via een ander pad (USB + Bluetooth)
				skip[p] = true
				continue
			}
			r.addDev(id, p, dev.Kind(), t)
			logf("%s gevonden via %s (%s)", t.Name, dev.Kind(), id)
			go func(se *SpeedEditor) {
				why := r.session(se)
				logf("Speed Editor %s losgelaten: %s", se.id, why)
				se.Close()
				r.removeDev(se.id)
			}(&SpeedEditor{dev: dev, id: id})
		}
		// niet-ondersteunde apparaten die weg zijn: kaart weghalen
		r.mu.Lock()
		var gone []string
		for id, d := range r.devs {
			if d.Status == "unsupported" && !seen[id] {
				gone = append(gone, id)
			}
		}
		r.mu.Unlock()
		for _, id := range gone {
			r.removeDev(id)
		}
		r.mu.Lock()
		none := true
		for _, d := range r.devs {
			if d.Supported {
				none = false
			}
		}
		r.mu.Unlock()
		if none {
			r.setStatus("waiting")
		}
		for i := 0; i < 4 && !r.quit.Load() && r.shouldHold(); i++ {
			time.Sleep(250 * time.Millisecond)
		}
	}
}

func (r *Runner) session(se *SpeedEditor) string {
	if err := se.Authenticate(); err != nil {
		r.setDevStatus(se.id, "authfail")
		time.Sleep(2 * time.Second) // niet meteen opnieuw
		return "aanmelden mislukt: " + err.Error()
	}
	se.SetJogModeRelative()
	se.SetJogLeds(jogLeds["JOG"])
	r.setDevStatus(se.id, "active")

	b := newBridge(r, se)
	b.updateLeds()
	gen := r.ledGen.Load()
	// batterij: eerst de laatst bekende waarde, dan direct opvragen
	// (anders blijft hij leeg tot de Speed Editor hem zelf stuurt)
	if lvl, chg, ok := loadBattery(se.id); ok {
		r.setBattery(se.id, lvl, chg)
	}
	if g, ok := se.dev.(interface{ GetInput(byte) ([]byte, error) }); ok {
		if rep, err := g.GetInput(0x07); err == nil && len(rep) >= 3 && rep[0] == 0x07 {
			b.handle(rep)
		} else {
			logf("batterij opvragen lukt niet (%v); wacht op melding van de Speed Editor", err)
		}
	}
	blink := -1
	for !r.quit.Load() && r.shouldHold() {
		if time.Now().After(se.authUntil) {
			if err := se.Authenticate(); err != nil {
				r.setDevStatus(se.id, "lost")
				return "opnieuw aanmelden mislukt: " + err.Error()
			}
		}
		rep, err := se.dev.Read(40 * time.Millisecond)
		if err != nil {
			r.setDevStatus(se.id, "lost")
			return "verbinding weg: " + err.Error()
		}
		if rep != nil {
			b.handle(rep)
		} else {
			r.detectModule(false)
		}
		b.tick()
		if until, on := r.identifying(se.id); on {
			if time.Now().Before(until) {
				if ph := int(time.Until(until)/(200*time.Millisecond)) % 2; ph != blink {
					blink = ph
					if ph == 0 {
						se.SetLeds(allLeds())
						se.SetJogLeds(7)
					} else {
						se.SetLeds(0)
						se.SetJogLeds(0)
					}
				}
				continue
			}
			r.clearIdentify(se.id)
			blink = -1
			se.SetJogLeds(jogLeds[b.jogMode])
			b.updateLeds()
		}
		if g := r.ledGen.Load(); g != gen {
			gen = g
			b.updateLeds()
		}
	}
	if r.quit.Load() {
		return "afsluiten"
	}
	return "uitgezet of gepauzeerd"
}

func allLeds() uint32 {
	var m uint32
	for _, b := range ledBits {
		m |= 1 << b
	}
	return m
}

// ---- laatst bekende batterijstand per apparaat ----
// De Speed Editor meldt hem zelf maar af en toe; zo staat hij na opnieuw
// verbinden of een update meteen in beeld.

type battEntry struct {
	Level    int   `json:"level"`
	Charging bool  `json:"charging"`
	At       int64 `json:"at"`
}

func batteryFile() string { return filepath.Join(configDir(), "battery.json") }

func readBattFile() map[string]battEntry {
	m := map[string]battEntry{}
	if b, err := os.ReadFile(batteryFile()); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

var battMu sync.Mutex

func saveBattery(id string, level int, charging bool) {
	battMu.Lock()
	defer battMu.Unlock()
	m := readBattFile()
	m[id] = battEntry{level, charging, time.Now().Unix()}
	if b, err := json.Marshal(m); err == nil {
		os.MkdirAll(filepath.Dir(batteryFile()), 0o755)
		os.WriteFile(batteryFile(), b, 0o644)
	}
}

func loadBattery(id string) (int, bool, bool) {
	e, ok := readBattFile()[id]
	if !ok || time.Since(time.Unix(e.At, 0)) > 24*time.Hour || e.Level < 0 || e.Level > 100 {
		return 0, false, false
	}
	return e.Level, e.Charging, true
}

// dropUnsupported: kaarten van niet-ondersteunde apparaten weghalen (uit/gepauzeerd).
func (r *Runner) dropUnsupported() {
	r.mu.Lock()
	var ids []string
	for id, d := range r.devs {
		if !d.Supported {
			ids = append(ids, id)
		}
	}
	r.mu.Unlock()
	for _, id := range ids {
		r.removeDev(id)
	}
}
