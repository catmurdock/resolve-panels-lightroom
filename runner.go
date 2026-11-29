package main

import (
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Runner struct {
	cfg     *ConfigStore
	lr      *LRLink
	enabled atomic.Bool
	quit    atomic.Bool

	mu       sync.Mutex
	status   string
	onStatus func(string)
	osd      func(string)

	lastKey    atomic.Value // string
	lastKeyAt  atomic.Int64
	lastKeyDev atomic.Value // id van de Speed Editor waarop het laatst gedrukt is

	calibrating atomic.Bool // wiel kalibreren: draaiing alleen optellen
	calibSum    atomic.Int64

	noPluginMsg atomic.Int64

	devs     map[string]*devState // aangesloten Speed Editors, op id (onder mu)
	devOrder int
	devEpoch atomic.Int64 // verandert als er een apparaat weggaat
	ledGen   atomic.Int64 // verhogen = alle apparaten lampjes opnieuw zetten

	resolveMu sync.Mutex
	detectMu  sync.Mutex

	resolve        bool
	resolveChecked time.Time

	ps pageState
}

func NewRunner(cfg *ConfigStore, lr *LRLink) *Runner {
	r := &Runner{cfg: cfg, lr: lr}
	r.enabled.Store(cfg.Get().StartEnabled)
	r.status = "off"
	r.lastKey.Store("")
	r.lastKeyDev.Store("")
	r.devs = map[string]*devState{}
	return r
}

func (r *Runner) notify() {
	r.mu.Lock()
	cb, st := r.onStatus, r.status
	r.mu.Unlock()
	if cb != nil {
		cb(st)
	}
}

// Soorten meldingen, elk apart aan/uit te zetten.
const (
	osdKey = iota
	osdValue
	osdPage
	osdSystem
)

func (r *Runner) say(kind int, text string) {
	if text == "" {
		return
	}
	c := r.cfg.Get()
	if !map[int]bool{osdKey: c.OSDKeys, osdValue: c.OSDValues, osdPage: c.OSDPages, osdSystem: c.OSDSystem}[kind] {
		return
	}
	r.mu.Lock()
	f := r.osd
	r.mu.Unlock()
	if f != nil {
		f(text)
	}
}

func (r *Runner) lang() string { return r.cfg.Get().Language }

func (r *Runner) Status() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

func (r *Runner) setStatus(s string) {
	r.mu.Lock()
	changed := s != r.status
	r.status = s
	cb := r.onStatus
	r.mu.Unlock()
	if changed && cb != nil {
		cb(s)
	}
}

func (r *Runner) shouldHold() bool {
	if !r.enabled.Load() {
		r.setStatus("off")
		return false
	}
	if r.cfg.Get().PauseForResolve {
		r.resolveMu.Lock()
		if time.Since(r.resolveChecked) > 2*time.Second {
			r.resolve = processRunning("Resolve.exe")
			r.resolveChecked = time.Now()
		}
		res := r.resolve
		r.resolveMu.Unlock()
		if res {
			r.setStatus("paused")
			return false
		}
	}
	return true
}

// ---- brug tussen Speed Editor en Lightroom ----

type keyPress struct {
	at        time.Time
	page      string
	deferred  bool // korte actie pas bij loslaten (er is een lange of vasthoud-functie)
	longDone  bool
	wheelUsed bool
	inactive  bool // Lightroom stond niet vooraan
}

type bridge struct {
	r          *Runner
	se         *SpeedEditor
	held       map[string]*keyPress
	order      []string // volgorde van indrukken
	jogMode    string
	jogAcc     int
	accSrc     string
	lastJump   time.Time
	lastJogAt  time.Time
	jogStarted bool      // drempel na stilstand al genomen
	lastKeyEvt time.Time // laatste knop in/uit (voor wiel-bescherming)

	jogSpeed float64 // draaisnelheid (eenheden per seconde, gladgestreken)

	// wiel-diagnose en absolute stand → verschil
	jogAbsLast  int
	jogAbsHave  bool
	jogModeSent time.Time
	jogDiag     jogStats
}

// jogStats: wat het wiel stuurt (voor het logbestand), per blok meldingen.
type jogStats struct {
	n, min, max, sum, raw int
	mode                  byte
	logged                int
}

func newBridge(r *Runner, se *SpeedEditor) *bridge {
	return &bridge{r: r, se: se, held: map[string]*keyPress{}, jogMode: "JOG"}
}

func (b *bridge) targetActive(cfg Config) bool {
	f := strings.ToLower(strings.TrimSpace(cfg.AppFilter))
	if f == "" {
		return true
	}
	return foregroundExe() == f
}

func (b *bridge) handle(rep []byte) {
	switch rep[0] {
	case 0x03:
		if len(rep) >= 6 {
			b.onJogReport(rep[1], int(int32(binary.LittleEndian.Uint32(rep[2:6]))))
		}
	case 0x07:
		if len(rep) >= 3 {
			b.r.setBattery(b.se.id, int(rep[2]), rep[1] != 0)
		}
	case 0x04:
		if len(rep) >= 13 {
			var names []string
			for i := 0; i < 6; i++ {
				c := binary.LittleEndian.Uint16(rep[1+2*i:])
				if c == 0 {
					continue
				}
				if n, ok := keyNames[c]; ok {
					names = append(names, n)
				}
			}
			b.onKeys(names)
		}
	}
}

func (b *bridge) onKeys(names []string) {
	now := map[string]bool{}
	for _, n := range names {
		now[n] = true
	}
	cfg := b.r.cfg.Get()

	// losgelaten
	for n, kp := range b.held {
		if now[n] {
			continue
		}
		if _, jog := jogLeds[n]; !jog {
			b.lastKeyEvt = time.Now()
		}
		delete(b.held, n)
		b.removeOrder(n)
		if kp.inactive || !kp.deferred || kp.longDone || kp.wheelUsed {
			continue
		}
		b.run(cfg.KeyFor(kp.page, n), 1, true)
	}

	// ingedrukt
	for _, n := range names {
		if _, ok := b.held[n]; ok {
			continue
		}
		b.r.lastKey.Store(n)
		b.r.lastKeyDev.Store(b.se.id)
		b.r.lastKeyAt.Store(time.Now().UnixMilli())
		kp := &keyPress{at: time.Now()}
		b.held[n] = kp
		b.order = append(b.order, n)
		if _, jog := jogLeds[n]; !jog {
			b.lastKeyEvt = time.Now()
		}

		if _, ok := jogLeds[n]; ok {
			b.jogMode = n
			b.jogAcc = 0
			b.se.SetJogLeds(jogLeds[n])
			kp.inactive = true
			b.r.say(osdPage, tr(cfg.Language, "wheel")+": "+cfg.JogFor(b.r.ActivePage(), n).Label)
			continue
		}
		if !b.targetActive(cfg) {
			kp.inactive = true
			continue
		}
		b.r.detectModule(true)
		kp.page = b.r.ActivePage()
		_, hasHold := cfg.HoldFor(kp.page, n)
		if cfg.LongFor(kp.page, n) != "" || hasHold {
			kp.deferred = true
			continue
		}
		b.run(cfg.KeyFor(kp.page, n), 1, true)
	}
	b.updateLeds()
}

func (b *bridge) removeOrder(n string) {
	for i, v := range b.order {
		if v == n {
			b.order = append(b.order[:i], b.order[i+1:]...)
			return
		}
	}
}

// tick: lang indrukken herkennen terwijl de knop nog vast zit.
func (b *bridge) tick() {
	if len(b.held) == 0 {
		return
	}
	cfg := b.r.cfg.Get()
	limit := time.Duration(cfg.LongPressMs) * time.Millisecond
	for n, kp := range b.held {
		if !kp.deferred || kp.longDone || kp.wheelUsed || kp.inactive {
			continue
		}
		if time.Since(kp.at) < limit {
			continue
		}
		if long := cfg.LongFor(kp.page, n); long != "" {
			kp.longDone = true
			b.run(long, 1, true)
		}
	}
}

// onJogReport: wielmelding. In de relatieve stand (0 of 2) is de waarde de
// verdraaiing sinds de vorige melding. In een absolute stand (1 of 3) is het de
// positie: dan rekenen we zelf het verschil uit en zetten de Speed Editor
// opnieuw in de relatieve stand.
func (b *bridge) onJogReport(mode byte, v int) {
	d := v
	if mode == 1 || mode == 3 {
		if b.jogAbsHave {
			d = v - b.jogAbsLast
		} else {
			d = 0
		}
		b.jogAbsLast, b.jogAbsHave = v, true
		if time.Since(b.jogModeSent) > 2*time.Second {
			b.jogModeSent = time.Now()
			b.se.SetJogModeRelative()
		}
	} else {
		b.jogAbsHave = false
	}
	// diagnose: eerste blokken van een sessie en tijdens kalibreren loggen
	st := &b.jogDiag
	if st.n == 0 {
		st.min, st.max = d, d
	}
	st.n++
	st.sum += d
	st.raw = v
	st.mode = mode
	if d < st.min {
		st.min = d
	}
	if d > st.max {
		st.max = d
	}
	if st.n >= 40 {
		if st.logged < 3 || b.r.calibrating.Load() {
			logf("wiel: stand %d, %d meldingen, verschil min %d max %d som %d (laatste ruwe waarde %d)", st.mode, st.n, st.min, st.max, st.sum, st.raw)
			st.logged++
		}
		*st = jogStats{logged: st.logged}
	}
	b.onJog(d)
}

func (b *bridge) onJog(v int) {
	if b.r.calibrating.Load() {
		b.r.calibSum.Add(int64(v))
		return
	}
	cfg := b.r.cfg.Get()
	if cfg.JogReverse {
		v = -v
	}
	now := time.Now()
	// draaisnelheid bijhouden (voor versnelling)
	if dt := now.Sub(b.lastJogAt).Seconds(); dt > 0.25 {
		b.jogSpeed = 0
	} else if dt > 0 {
		a := v
		if a < 0 {
			a = -a
		}
		b.jogSpeed = 0.6*b.jogSpeed + 0.4*float64(a)/dt
	}
	// na stilstand begint de drempel opnieuw
	if now.Sub(b.lastJogAt) > 400*time.Millisecond {
		b.jogAcc, b.jogStarted = 0, false
	}
	b.lastJogAt = now
	if !cfg.WheelEnabled || !b.targetActive(cfg) {
		b.jogAcc = 0
		return
	}
	b.r.detectModule(false)
	page := b.r.ActivePage()

	// een ingedrukte knop met vasthoud-functie gaat voor (laatst ingedrukte eerst)
	mode, src := cfg.JogFor(page, b.jogMode), "jog:"+b.jogMode
	for i := len(b.order) - 1; i >= 0; i-- {
		n := b.order[i]
		kp := b.held[n]
		if kp == nil || kp.inactive {
			continue
		}
		if m, ok := cfg.HoldFor(kp.page, n); ok && !kp.longDone {
			mode, src = m, "hold:"+n
			kp.wheelUsed = true
			break
		}
	}
	if src != b.accSrc {
		b.accSrc, b.jogAcc, b.jogStarted = src, 0, false
	}
	// Bescherming tegen per ongeluk aanraken: zolang een gewone knop is
	// ingedrukt, of vlak na een knopdruk, doet het wiel niets.
	if !strings.HasPrefix(src, "hold:") {
		guard := time.Duration(cfg.WheelKeyGuardMs) * time.Millisecond
		busy := now.Sub(b.lastKeyEvt) < guard
		for n, kp := range b.held {
			if _, jog := jogLeds[n]; !jog && !kp.inactive {
				busy = true
			}
		}
		if busy {
			b.jogAcc, b.jogStarted = 0, false
			return
		}
	}
	b.jogAcc += v

	step := mode.Step
	if step <= 0 {
		step = perTurn(24)
	}
	// minimale weerstand: niet bij vasthouden + draaien (dat is altijd bewust)
	dz := cfg.WheelDeadzone
	if strings.HasPrefix(src, "hold:") {
		dz = 0
	}
	need := step
	if !b.jogStarted {
		need += dz
	}
	if b.jogAcc < need && b.jogAcc > -need {
		return
	}
	if !b.jogStarted {
		b.jogStarted = true
		if b.jogAcc > 0 {
			b.jogAcc -= dz
		} else {
			b.jogAcc += dz
		}
	}
	if isLRMode(mode) {
		b.preciseStep(mode, step)
		return
	}
	if time.Since(b.lastJump) >= time.Duration(mode.IntervalMs)*time.Millisecond {
		count := 1
		if mode.Accel {
			a := b.jogAcc
			if a < 0 {
				a = -a
			}
			count = a / step
			if count > 8 {
				count = 8
			}
			if count < 1 {
				count = 1
			}
		}
		act := mode.Right
		if b.jogAcc < 0 {
			act = mode.Left
		}
		b.run(act, count, false)
		b.lastJump = time.Now()
	}
	b.jogAcc = 0 // rest weggooien: geen achterstand
}

// isLRMode: wielfunctie die plugin-regelaars bedient (de plugin voegt samen, dus geen achterstand).
func isLRMode(m JogMode) bool {
	return strings.HasPrefix(strings.ToLower(m.Left), "lr:") && strings.HasPrefix(strings.ToLower(m.Right), "lr:")
}

// accelFactor: langzaam draaien (tot 45° per seconde) = gewone stappen,
// sneller = groter, tot 5x (vanaf ~225° per seconde).
func accelFactor(degPerSec float64) float64 {
	if degPerSec <= 45 {
		return 1
	}
	f := 1 + (degPerSec-45)/45
	if f > 5 {
		f = 5
	}
	return f
}

// preciseStep: aantal stappen = gedraaide afstand / stap. De rest blijft bewaard
// (niet weggooien), zodat dezelfde draai altijd hetzelfde oplevert.
// Versnelling hangt af van de draaisnelheid: langzaam blijft precies.
func (b *bridge) preciseStep(mode JogMode, step int) {
	if time.Since(b.lastJump) < time.Duration(mode.IntervalMs)*time.Millisecond {
		return // verder optellen tot de volgende keer
	}
	n := b.jogAcc / step
	if n == 0 {
		return
	}
	b.jogAcc -= n * step
	count := n
	if count < 0 {
		count = -count
	}
	if mode.Accel {
		u := b.r.cfg.Get().WheelUnitsPerTurn
		if u <= 0 {
			u = nominalUnitsPerTurn
		}
		count = int(float64(count)*accelFactor(b.jogSpeed*360/float64(u)) + 0.5)
	}
	act := mode.Right
	if n < 0 {
		act = mode.Left
	}
	b.run(act, count, false)
	b.lastJump = time.Now()
}

// run voert een actie uit (ook macro's). fromKey: melding op het scherm tonen.
func (b *bridge) run(action string, count int, fromKey bool) {
	steps := splitMacro(action)
	if len(steps) == 0 {
		return
	}
	lang := b.r.lang()
	for i, st := range steps {
		if i > 0 {
			time.Sleep(60 * time.Millisecond)
		}
		b.runStep(st, count, fromKey && len(steps) == 1)
	}
	if fromKey && len(steps) > 1 {
		b.r.say(osdKey, actionName(action, lang))
	}
}

func (b *bridge) runStep(st string, count int, announce bool) {
	r := b.r
	lang := r.lang()
	low := strings.ToLower(st)
	switch {
	case strings.HasPrefix(low, "wheel:"):
		c := r.cfg.Get()
		switch low {
		case "wheel:on":
			c.WheelEnabled = true
		case "wheel:off":
			c.WheelEnabled = false
		default:
			c.WheelEnabled = !c.WheelEnabled
		}
		r.cfg.Set(c)
		if c.WheelEnabled {
			r.say(osdPage, tr(lang, "wheelOn"))
		} else {
			r.say(osdPage, tr(lang, "wheelOff"))
		}
		r.notify()
		return
	case strings.HasPrefix(low, "page:"):
		r.pageAction(st)
		r.say(osdPage, tr(lang, "pageWord")+": "+tr(lang, "page_"+r.ActivePage()))
		return
	case strings.HasPrefix(low, "lr:"):
		p := strings.SplitN(st, ":", 4)
		if len(p) < 3 {
			return
		}
		kind, arg, per := strings.ToLower(p[1]), p[2], ""
		if len(p) == 4 {
			per = " " + p[3] // vaste waarde per stap
		}
		if r.lr != nil && r.lr.Connected() {
			switch kind {
			case "inc":
				r.lr.Send("INC %s %d%s", arg, count, per)
			case "dec":
				r.lr.Send("DEC %s %d%s", arg, count, per)
			case "reset":
				r.lr.Send("RESET %s", arg)
			case "cmd":
				r.lr.Send("CMD %s", strings.ToLower(arg))
			case "module":
				r.lr.Send("MODULE %s", strings.ToLower(arg))
			}
			if announce && kind != "inc" && kind != "dec" {
				r.say(osdKey, actionName(st, lang))
			}
			return
		}
		// zonder plugin: zo goed mogelijk met sneltoetsen
		fb := map[string]string{"inc": "=", "dec": "-", "cmd:autotone": "Ctrl+U",
			"module:library": "Ctrl+Alt+1", "module:develop": "D"}
		key := fb[kind]
		if kind == "cmd" || kind == "module" {
			key = fb[kind+":"+strings.ToLower(arg)]
		}
		if time.Now().UnixMilli()-r.noPluginMsg.Load() > 5000 {
			r.noPluginMsg.Store(time.Now().UnixMilli())
			r.say(osdSystem, tr(lang, "noPlugin"))
		}
		if key == "" {
			return
		}
		st = key
	}
	combo, err := ParseCombo(st)
	if err != nil || len(combo) == 0 {
		return
	}
	for i := 0; i < count; i++ {
		sendCombo(combo)
	}
	r.inferFromCombo(st)
	if announce {
		r.say(osdKey, actionName(st, lang))
	}
}

// updateLeds: sterren en kleurlabel van de foto (via plugin) plus ingedrukte knoppen.
func (b *bridge) updateLeds() {
	var mask uint32
	cfg := b.r.cfg.Get()
	if cfg.LedFeedback && b.r.lr != nil && b.r.lr.Connected() {
		st, _ := b.r.lr.State()
		for i := 1; i <= st.Rating && i <= 5; i++ {
			mask |= 1 << ledBits[fmt.Sprintf("CAM%d", i)]
		}
		if k, ok := map[string]string{"red": "CAM6", "yellow": "CAM7", "green": "CAM8", "blue": "CAM9"}[st.Label]; ok {
			mask |= 1 << ledBits[k]
		}
	}
	for n := range b.held {
		if bit, ok := ledBits[n]; ok {
			mask ^= 1 << bit // ingedrukt: even omkeren als bevestiging
		}
	}
	b.se.SetLeds(mask)
}
