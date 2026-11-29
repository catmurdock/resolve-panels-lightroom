package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// JogMode: wat het wiel doet (na JOG/SHTL/SCRL, of terwijl een knop is ingedrukt).
// Left/Right zijn acties: toetscombinatie, lr:…-actie of macro.
type JogMode struct {
	Label      string `json:"label"`
	Left       string `json:"left"`
	Right      string `json:"right"`
	Step       int    `json:"step"`       // wiel-eenheden per stap
	IntervalMs int    `json:"intervalMs"` // minimale tijd tussen stappen
	Accel      bool   `json:"accel"`      // sneller draaien = grotere stappen
}

// Layer: Algemeen of een pagina. Bij een pagina betekent "niet aanwezig" =
// overnemen van Algemeen, en "" = op deze pagina niets.
type Layer struct {
	Keymap   map[string]string  `json:"keymap"`
	Long     map[string]string  `json:"long"`
	Hold     map[string]JogMode `json:"hold"`
	JogModes map[string]JogMode `json:"jogModes"`
}

var pageIDs = []string{"library", "develop", "other"}

type Config struct {
	Layer
	Language          string            `json:"language"`
	StartEnabled      bool              `json:"startEnabled"`
	DeviceNames       map[string]string `json:"deviceNames,omitempty"` // eigen namen per Speed Editor (id → naam)
	PauseForResolve   bool              `json:"pauseForResolve"`
	AppFilter         string            `json:"appFilter"`
	AutoPage          bool              `json:"autoPage"`
	JogReverse        bool              `json:"jogReverse"`
	LedFeedback       bool              `json:"ledFeedback"`
	OSDKeys           bool              `json:"osdKeys"`   // melding bij knoppen
	OSDValues         bool              `json:"osdValues"` // waarden van regelaars
	OSDPages          bool              `json:"osdPages"`  // pagina- en wielwissel
	OSDSystem         bool              `json:"osdSystem"` // batterij, plugin-verbinding
	LongPressMs       int               `json:"longPressMs"`
	WheelEnabled      bool              `json:"wheelEnabled"`
	WheelDeadzone     int               `json:"wheelDeadzone"`               // extra draaien voor de eerste stap na stilstand
	WheelKeyGuardMs   int               `json:"wheelKeyGuardMs"`             // wiel negeren vlak na een knopdruk
	WheelUnitsPerTurn int               `json:"wheelUnitsPerTurn,omitempty"` // kalibratie: eenheden per omwenteling (0 = niet gekalibreerd)
	Version           int               `json:"version"`
	Pages             map[string]Layer  `json:"pages"`
}

func lrJog(label, param string, step, interval int) JogMode {
	return JogMode{Label: label, Left: "lr:dec:" + param, Right: "lr:inc:" + param, Step: step, IntervalMs: interval, Accel: true}
}

// lrJogFixed: vaste waarde per stap (afgerond op dat raster). Versnelling op
// snelheid: langzaam draaien blijft precies, snel draaien gaat sneller.
func lrJogFixed(label, param, per string, step, interval int) JogMode {
	return JogMode{Label: label, Left: "lr:dec:" + param + ":" + per, Right: "lr:inc:" + param + ":" + per, Step: step, IntervalMs: interval, Accel: true}
}

const configVersion = 7

// Het wiel van de Speed Editor (relatieve stand) meldt 360 eenheden per tik en
// ongeveer 3600 tikken per omwenteling (gemeten via Bluetooth: ~1,27-1,30 mln).
const nominalUnitsPerTurn = 1296000

// saneUnits: een kalibratie die meer dan 25% afwijkt van wat het wiel hoort te
// melden, is mislukt (bijv. heen en weer gedraaid) en telt niet.
func saneUnits(u int) bool {
	return u >= nominalUnitsPerTurn*3/4 && u <= nominalUnitsPerTurn*5/4
}

// perTurn: stapgrootte voor n stappen per omwenteling.
func perTurn(n int) int { return nominalUnitsPerTurn / n }

// degrees: draaiing in eenheden voor een hoek in graden.
func degrees(d int) int { return nominalUnitsPerTurn * d / 360 }

// turnTarget: aantal stappen per omwenteling dat goed werkt voor dit soort wielfunctie.
func turnTarget(key string, m JogMode) int {
	l, r := strings.ToLower(m.Left), strings.ToLower(m.Right)
	if strings.HasPrefix(r, "lr:inc:") {
		p := strings.SplitN(m.Right, ":", 4)
		if len(p) == 4 && strings.EqualFold(p[2], "Exposure") {
			if v, err := strconv.ParseFloat(p[3], 64); err == nil && v > 0 {
				n := int(2/v + 0.5) // 2 stops per omwenteling
				if n < 8 {
					n = 8
				}
				if n > 80 {
					n = 80
				}
				return n
			}
		}
		return 40
	}
	switch {
	case l == "left" && r == "right":
		if key == "SHTL" {
			return 48
		}
		return 24
	case r == "ctrl+=":
		return 8
	case r == ".":
		return 12
	case r == "=":
		return 40
	case r == "]":
		return 6
	}
	return 24
}

// Vasthouden + draaien op de 6 knoppen linksboven = regelaars (via plugin).
// sliderHolds: linkerhand houdt een knop vast, rechterhand draait = regelaar.
// Volgorde als in Lightroom (Basis, dan Aanwezigheid), van linksboven naar
// rechtsonder in het linkerblok. Tikken doet nog steeds de gewone knopfunctie.
func sliderHolds() map[string]JogMode {
	h := func(label, param string) JogMode {
		m := lrJog(label, param, perTurn(40), 30)
		return m
	}
	return map[string]JogMode{
		// toon
		"SMART_INSRT":  lrJogFixed("Belichting", "Exposure", "0.05", perTurn(40), 30),
		"APPND":        h("Contrast", "Contrast"),
		"RIPL_OWR":     h("Hooglichten", "Highlights"),
		"CLOSE_UP":     h("Schaduwen", "Shadows"),
		"PLACE_ON_TOP": h("Witte tinten", "Whites"),
		"SRC_OWR":      h("Zwarte tinten", "Blacks"),
		// witbalans en kleur
		"TRIM_IN":  h("Temperatuur", "Temperature"),
		"TRIM_OUT": h("Kleurtint", "Tint"),
		"ROLL":     h("Levendigheid", "Vibrance"),
		// aanwezigheid
		"SLIP_SRC":  h("Structuur", "Texture"),
		"SLIP_DEST": h("Helderheid", "Clarity"),
		"TRANS_DUR": h("Nevel verwijderen", "Dehaze"),
		"DIS":       h("Verzadiging", "Saturation"),
	}
}

// smartKeymap: knoppen voor de linkerhand (rechterhand zit op het wiel).
//   - CAM1-5 = sterren (+ volgende), AUDIO ONLY = 0 sterren, CAM6-9 = kleurlabels
//   - IN = Pick, OUT = Reject, CUT = vlag weg
//   - onderste rij naast elkaar: SMTH CUT = vorige foto, STOP/PLAY = volgende foto
//   - LIVE O/WR = wiel aan/uit, VIDEO ONLY = andere pagina
func smartKeymap() map[string]string {
	return map[string]string{
		"CAM1": "Shift+1", "CAM2": "Shift+2", "CAM3": "Shift+3", "CAM4": "Shift+4", "CAM5": "Shift+5",
		"CAM6": "6", "CAM7": "7", "CAM8": "8", "CAM9": "9", "AUDIO_ONLY": "0",
		"IN": "P", "OUT": "X", "CUT": "U",
		"SMTH_CUT": "Left", "STOP_PLAY": "Right",
		"LIVE_OWR": "wheel:toggle", "VIDEO_ONLY": "page:next",
		"DIS": "Ctrl+U", "ROLL": "B",
		"SOURCE": "G", "TIMELINE": "E", "SMART_INSRT": "C", "APPND": "N", "RIPL_OWR": "D",
		"CLOSE_UP": "Z", "SNAP": "I", "FULL_VIEW": "F", "PLACE_ON_TOP": "L",
		"SRC_OWR": "Tab", "SPLIT": "Shift+Tab", "AUDIO_LEVEL": "\\", "TRANS": "R",
		"TRIM_IN": "Ctrl+[", "TRIM_OUT": "Ctrl+]", "SLIP_SRC": "Ctrl+Shift+C", "SLIP_DEST": "Ctrl+Shift+V",
		"TRANS_DUR": "Ctrl+'", "SYNC_BIN": "Ctrl+Alt+Shift+E", "ESC": "Ctrl+Z",
	}
}

// applySmartLayout: knoppen en vasthoud-regelaars op de slimme indeling zetten.
// Wielfuncties (JOG/SHTL/SCRL) en algemene instellingen blijven zoals ze zijn.
func applySmartLayout(c Config) Config {
	c = cloneConfig(c)
	tl := func(m map[string]JogMode) map[string]JogMode {
		for k, j := range m {
			j.Label = translateJogLabel(j.Label, c.Language)
			m[k] = j
		}
		return m
	}
	c.Keymap = smartKeymap()
	c.Long = map[string]string{"CAM1": "1", "CAM2": "2", "CAM3": "3", "CAM4": "4", "CAM5": "5", "ESC": "Ctrl+Y"}
	c.Hold = map[string]JogMode{}
	for _, p := range []string{"library", "develop"} {
		l := c.Pages[p]
		l.Keymap, l.Long = map[string]string{}, map[string]string{}
		l.Hold = tl(sliderHolds())
		if l.JogModes == nil {
			l.JogModes = map[string]JogMode{}
		}
		c.Pages[p] = l
	}
	return c
}

func defaultConfig() Config {
	browse := JogMode{Label: "Foto's bladeren", Left: "Left", Right: "Right", Step: perTurn(24), IntervalMs: 120}
	return Config{
		Language: "nl", StartEnabled: false, PauseForResolve: true,
		AppFilter: "lightroom.exe", AutoPage: true, LedFeedback: true,
		OSDKeys: true, OSDValues: true, OSDPages: true, OSDSystem: true,
		LongPressMs: 450, WheelEnabled: true, WheelDeadzone: degrees(4), WheelKeyGuardMs: 400,
		Version: configVersion,
		Layer: Layer{
			Keymap: smartKeymap(),
			// lang drukken op een ster = sterren geven zonder door te gaan
			Long: map[string]string{
				"CAM1": "1", "CAM2": "2", "CAM3": "3", "CAM4": "4", "CAM5": "5",
				"ESC": "Ctrl+Y",
			},
			Hold: map[string]JogMode{},
			JogModes: map[string]JogMode{
				"JOG":  browse,
				"SHTL": {Label: "Snel bladeren", Left: "Left", Right: "Right", Step: perTurn(48), IntervalMs: 60},
				"SCRL": {Label: "Zoom", Left: "Ctrl+-", Right: "Ctrl+=", Step: perTurn(8), IntervalMs: 150},
			},
		},
		Pages: map[string]Layer{
			"library": {
				Keymap: map[string]string{}, Long: map[string]string{}, Hold: sliderHolds(),
				JogModes: map[string]JogMode{"SCRL": lrJogFixed("Belichting", "Exposure", "0.05", perTurn(40), 30)},
			},
			"develop": {
				Keymap: map[string]string{}, Long: map[string]string{},
				// ingedrukt houden + draaien = regelaar
				Hold: sliderHolds(),
				JogModes: map[string]JogMode{
					"JOG":  lrJogFixed("Belichting", "Exposure", "0.05", perTurn(40), 30),
					"SCRL": {Label: "Regelaar kiezen", Left: ",", Right: ".", Step: perTurn(12), IntervalMs: 150},
				},
			},
			"other": {Keymap: map[string]string{}, Long: map[string]string{}, Hold: map[string]JogMode{}, JogModes: map[string]JogMode{}},
		},
	}
}

func (c Config) layer(page string) (Layer, bool) {
	l, ok := c.Pages[page]
	return l, ok
}

func (c Config) KeyFor(page, key string) string {
	if l, ok := c.layer(page); ok {
		if v, ok := l.Keymap[key]; ok {
			return v
		}
	}
	return c.Keymap[key]
}

func (c Config) LongFor(page, key string) string {
	if l, ok := c.layer(page); ok {
		if v, ok := l.Long[key]; ok {
			return v
		}
	}
	return c.Long[key]
}

// HoldFor: wielfunctie zolang de knop is ingedrukt. Een lege Left én Right op
// een pagina betekent "uit" op die pagina.
func (c Config) HoldFor(page, key string) (JogMode, bool) {
	if l, ok := c.layer(page); ok {
		if m, ok := l.Hold[key]; ok {
			return m, m.Left != "" || m.Right != ""
		}
	}
	m, ok := c.Hold[key]
	return m, ok && (m.Left != "" || m.Right != "")
}

func (c Config) JogFor(page, mode string) JogMode {
	if l, ok := c.layer(page); ok {
		if m, ok := l.JogModes[mode]; ok {
			return m
		}
	}
	return c.JogModes[mode]
}

// ---- acties ----

var lrParams = []string{"Exposure", "Contrast", "Highlights", "Shadows", "Whites", "Blacks",
	"Temperature", "Tint", "Texture", "Clarity", "Dehaze", "Vibrance", "Saturation"}
var lrModules = []string{"library", "develop", "map", "book", "slideshow", "print", "web"}
var lrCmds = []string{"autotone", "autowb", "resetall"}

var pageActions = map[string]bool{
	"page:global": true, "page:library": true, "page:develop": true, "page:other": true,
	"page:next": true, "page:auto": true,
}

func inList(s string, l []string) bool {
	for _, v := range l {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}

// splitMacro: "Shift+5; Ctrl+Alt+Shift+E" → stappen.
func splitMacro(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ";") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func validStep(s string) error {
	l := strings.ToLower(s)
	switch {
	case pageActions[l], l == "wheel:toggle", l == "wheel:on", l == "wheel:off":
		return nil
	case strings.HasPrefix(l, "lr:"):
		p := strings.SplitN(s, ":", 4)
		if len(p) < 3 {
			return fmt.Errorf("onvolledige plugin-actie %q", s)
		}
		if len(p) == 4 { // vaste waarde per stap, bijv. lr:inc:Exposure:0.05
			k := strings.ToLower(p[1])
			v, err := strconv.ParseFloat(p[3], 64)
			if (k != "inc" && k != "dec") || err != nil || v <= 0 || v > 10000 {
				return fmt.Errorf("ongeldige waarde per stap in %q", s)
			}
		}
		switch strings.ToLower(p[1]) {
		case "inc", "dec", "reset":
			if inList(p[2], lrParams) {
				return nil
			}
		case "cmd":
			if inList(p[2], lrCmds) {
				return nil
			}
		case "module":
			if inList(p[2], lrModules) {
				return nil
			}
		}
		return fmt.Errorf("onbekende plugin-actie %q", s)
	}
	_, err := ParseCombo(s)
	return err
}

func validAction(s string) error {
	steps := splitMacro(s)
	if len(steps) > 8 {
		return fmt.Errorf("macro: maximaal 8 stappen")
	}
	for _, st := range steps {
		if err := validStep(st); err != nil {
			return err
		}
	}
	return nil
}

// ---- opslag ----

type ConfigStore struct {
	mu   sync.RWMutex
	cfg  Config
	path string
}

func appDataDir() string {
	d := os.Getenv("APPDATA")
	if d == "" {
		d, _ = os.UserConfigDir()
	}
	return d
}

func configDir() string { return filepath.Join(appDataDir(), "SpeedEditorLR2") }

func loadConfig() *ConfigStore {
	cs := &ConfigStore{cfg: defaultConfig(), path: filepath.Join(configDir(), "config.json")}
	b, err := os.ReadFile(cs.path)
	if err == nil {
		if c, ok := parseConfig(b); ok {
			cs.cfg = c
		}
		return cs
	}
	// eerste start van V2: knoppen van V1 overnemen
	if b, err := os.ReadFile(filepath.Join(appDataDir(), "SpeedEditorLR", "config.json")); err == nil {
		cs.cfg = importV1(b)
	}
	cs.save()
	return cs
}

func parseConfig(b []byte) (Config, bool) {
	c := defaultConfig()
	var raw map[string]json.RawMessage
	if json.Unmarshal(b, &raw) != nil {
		return c, false
	}
	// lege maps zodat opgeslagen keuzes niet met standaardwaarden mengen
	c.Keymap, c.Long, c.Hold = map[string]string{}, map[string]string{}, map[string]JogMode{}
	c.Version = 0 // zonder versie in het bestand = oudere V2
	if _, ok := raw["pages"]; ok {
		c.Pages = map[string]Layer{}
	}
	if json.Unmarshal(b, &c) != nil {
		return defaultConfig(), false
	}
	if _, ok := raw["long"]; !ok {
		c.Long = defaultConfig().Long
	}
	if c.Version < 2 {
		migrateV2(&c, raw)
	}
	if c.Version < 3 {
		migrateV3(&c)
	}
	if c.Version < 4 {
		migrateV4(&c)
	}
	if c.Version < 5 {
		migrateV5(&c)
	}
	if c.Version < 6 {
		migrateV6(&c)
	}
	if c.Version < 7 {
		migrateV7(&c)
	}
	return sanitize(c), true
}

// migrateV2: aanvullingen voor wie V2 al gebruikte (zonder ze te overschrijven).
func migrateV2(c *Config, raw map[string]json.RawMessage) {
	if _, ok := c.Keymap["AUDIO_ONLY"]; !ok {
		c.Keymap["AUDIO_ONLY"] = "0" // 0 sterren naast de CAM-knoppen
	}
	if l, ok := c.Pages["library"]; ok && len(l.Hold) == 0 {
		l.Hold = sliderHolds()
		c.Pages["library"] = l
	}
	var osd bool
	if b, ok := raw["osd"]; ok && json.Unmarshal(b, &osd) == nil && !osd {
		c.OSDKeys = false // oude "melding bij elke actie" stond uit
	}
	c.Version = 2
}

// migrateV3: Belichting op het wiel nauwkeurig maken: vaste stappen van 0,05
// (afgerond op dat raster) en een bruikbare stapgrootte, nu de gedraaide
// afstand precies telt (vroeger werd overtollige draaiing weggegooid).
func migrateV3(c *Config) {
	fix := func(m map[string]JogMode) {
		for k, j := range m {
			if strings.EqualFold(j.Left, "lr:dec:Exposure") && strings.EqualFold(j.Right, "lr:inc:Exposure") {
				j.Left, j.Right = "lr:dec:Exposure:0.05", "lr:inc:Exposure:0.05"
				if j.Step < 60 {
					j.Step = 120
				}
				j.Accel = false
				m[k] = j
			}
		}
	}
	fix(c.JogModes)
	fix(c.Hold)
	for _, l := range c.Pages {
		fix(l.JogModes)
		fix(l.Hold)
	}
	c.Version = 3
}

// migrateV4: de wielwaarden waren veel te klein voor wat het wiel echt meldt
// (360 per tik, ~1,3 mln per omwenteling). Vroeger viel dat niet op omdat
// overtollige draaiing werd weggegooid. Te kleine stappen (minder dan ~1°) en
// drempel krijgen nu een waarde in stappen per omwenteling / graden.
func migrateV4(c *Config) {
	if !saneUnits(c.WheelUnitsPerTurn) {
		c.WheelUnitsPerTurn = 0
	}
	u := c.WheelUnitsPerTurn
	if u <= 0 {
		u = nominalUnitsPerTurn
	}
	fix := func(m map[string]JogMode) {
		for k, j := range m {
			if j.Step < u/360 {
				j.Step = u / turnTarget(k, j)
				m[k] = j
			}
		}
	}
	fix(c.JogModes)
	fix(c.Hold)
	for _, l := range c.Pages {
		fix(l.JogModes)
		fix(l.Hold)
	}
	if c.WheelDeadzone < u/360 {
		c.WheelDeadzone = u * 8 / 360
	}
	c.Version = 4
}

// migrateV5: een mislukte kalibratie (te ver van de verwachte waarde) die al
// was opgeslagen: weghalen en de stappen terugschalen naar de standaardwaarde.
func migrateV5(c *Config) {
	if u := c.WheelUnitsPerTurn; u > 0 && !saneUnits(u) {
		scale := func(v int) int { return int(int64(v) * nominalUnitsPerTurn / int64(u)) }
		fix := func(m map[string]JogMode) {
			for k, j := range m {
				if j.Step > 0 {
					j.Step = scale(j.Step)
					if j.Step < 1 {
						j.Step = 1
					}
					m[k] = j
				}
			}
		}
		fix(c.JogModes)
		fix(c.Hold)
		for _, l := range c.Pages {
			fix(l.JogModes)
			fix(l.Hold)
		}
		c.WheelDeadzone = scale(c.WheelDeadzone)
		c.WheelUnitsPerTurn = 0
	}
	c.Version = 5
}

// migrateV6: versnelling hangt nu af van de draaisnelheid (langzaam = precies),
// dus aan voor plugin-regelaars; een lange minimale tijd (uit de tijd dat het
// wiel te snel ging) maakt het alleen stroef: terug naar 30 ms.
func migrateV6(c *Config) {
	fix := func(m map[string]JogMode) {
		for k, j := range m {
			if isLRMode(j) {
				j.Accel = true
				if j.IntervalMs > 100 {
					j.IntervalMs = 30
				}
				m[k] = j
			}
		}
	}
	fix(c.JogModes)
	fix(c.Hold)
	for _, l := range c.Pages {
		fix(l.JogModes)
		fix(l.Hold)
	}
	c.Version = 6
}

// migrateV7: belichting en drempel waren te traag (1 stop per omwenteling,
// 8° drempel na elke pauze). Alleen als je ze niet zelf had veranderd:
// belichting 40 stappen per omwenteling (2 stops), drempel 4°.
func migrateV7(c *Config) {
	u := c.WheelUnitsPerTurn
	if u <= 0 {
		u = nominalUnitsPerTurn
	}
	near := func(a, b int) bool { d := a - b; return d >= -2 && d <= 2 }
	fix := func(m map[string]JogMode) {
		for k, j := range m {
			if strings.HasPrefix(strings.ToLower(j.Right), "lr:inc:exposure:") && near(j.Step, u/20) {
				j.Step = u / 40
				m[k] = j
			}
		}
	}
	fix(c.JogModes)
	fix(c.Hold)
	for _, l := range c.Pages {
		fix(l.JogModes)
		fix(l.Hold)
	}
	if near(c.WheelDeadzone, u*8/360) {
		c.WheelDeadzone = u * 4 / 360
	}
	c.Version = 7
}

// importV1: knoppen en algemene instellingen uit V1; wielfuncties en pagina's
// krijgen de (slimmere) V2-standaard.
func importV1(b []byte) Config {
	var v1 struct {
		Language        string            `json:"language"`
		StartEnabled    *bool             `json:"startEnabled"`
		PauseForResolve *bool             `json:"pauseForResolve"`
		AppFilter       *string           `json:"appFilter"`
		AutoPage        *bool             `json:"autoPage"`
		JogReverse      bool              `json:"jogReverse"`
		Keymap          map[string]string `json:"keymap"`
		Pages           map[string]struct {
			Keymap map[string]string `json:"keymap"`
		} `json:"pages"`
	}
	c := defaultConfig()
	if json.Unmarshal(b, &v1) != nil {
		return c
	}
	if v1.Language != "" {
		c.Language = v1.Language
	}
	if v1.StartEnabled != nil {
		c.StartEnabled = *v1.StartEnabled
	}
	if v1.PauseForResolve != nil {
		c.PauseForResolve = *v1.PauseForResolve
	}
	if v1.AppFilter != nil {
		c.AppFilter = *v1.AppFilter
	}
	if v1.AutoPage != nil {
		c.AutoPage = *v1.AutoPage
	}
	c.JogReverse = v1.JogReverse
	for k, v := range v1.Keymap {
		c.Keymap[k] = v
	}
	for id, p := range v1.Pages {
		if l, ok := c.Pages[id]; ok {
			for k, v := range p.Keymap {
				l.Keymap[k] = v
			}
		}
	}
	return sanitize(c)
}

func fixJog(m JogMode, step int) JogMode {
	if m.Step <= 0 {
		m.Step = step
	}
	if m.IntervalMs < 0 {
		m.IntervalMs = 0
	}
	return m
}

func fixLayer(l Layer) Layer {
	if l.Keymap == nil {
		l.Keymap = map[string]string{}
	}
	if l.Long == nil {
		l.Long = map[string]string{}
	}
	if l.Hold == nil {
		l.Hold = map[string]JogMode{}
	}
	if l.JogModes == nil {
		l.JogModes = map[string]JogMode{}
	}
	for k, m := range l.Hold {
		l.Hold[k] = fixJog(m, 120)
	}
	for k, m := range l.JogModes {
		l.JogModes[k] = fixJog(m, 360)
	}
	return l
}

func sanitize(c Config) Config {
	d := defaultConfig()
	c.Layer = fixLayer(c.Layer)
	for k, v := range d.JogModes {
		if _, ok := c.JogModes[k]; !ok {
			c.JogModes[k] = v
		}
	}
	if c.Pages == nil {
		c.Pages = map[string]Layer{}
	}
	for _, id := range pageIDs {
		c.Pages[id] = fixLayer(c.Pages[id])
	}
	if c.Language != "en" {
		c.Language = "nl"
	}
	if c.LongPressMs < 200 || c.LongPressMs > 2000 {
		c.LongPressMs = 450
	}
	if c.WheelUnitsPerTurn < 0 {
		c.WheelUnitsPerTurn = -c.WheelUnitsPerTurn
	}
	if c.WheelUnitsPerTurn != 0 && !saneUnits(c.WheelUnitsPerTurn) {
		c.WheelUnitsPerTurn = 0
	}
	if c.WheelDeadzone < 0 {
		c.WheelDeadzone = 0
	}
	if c.WheelKeyGuardMs < 0 {
		c.WheelKeyGuardMs = 0
	}
	return c
}

func cloneLayer(l Layer) Layer {
	n := Layer{Keymap: map[string]string{}, Long: map[string]string{}, Hold: map[string]JogMode{}, JogModes: map[string]JogMode{}}
	for k, v := range l.Keymap {
		n.Keymap[k] = v
	}
	for k, v := range l.Long {
		n.Long[k] = v
	}
	for k, v := range l.Hold {
		n.Hold[k] = v
	}
	for k, v := range l.JogModes {
		n.JogModes[k] = v
	}
	return n
}

func cloneConfig(src Config) Config {
	c := src
	c.DeviceNames = map[string]string{}
	for k, v := range src.DeviceNames {
		c.DeviceNames[k] = v
	}
	c.Layer = cloneLayer(src.Layer)
	c.Pages = map[string]Layer{}
	for id, l := range src.Pages {
		c.Pages[id] = cloneLayer(l)
	}
	return c
}

func (cs *ConfigStore) Get() Config {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cloneConfig(cs.cfg)
}

func (cs *ConfigStore) Set(c Config) error {
	cs.mu.Lock()
	cs.cfg = sanitize(cloneConfig(c))
	cs.mu.Unlock()
	return cs.save()
}

func (cs *ConfigStore) save() error {
	cs.mu.RLock()
	b, _ := json.MarshalIndent(cs.cfg, "", "  ")
	cs.mu.RUnlock()
	os.MkdirAll(filepath.Dir(cs.path), 0o755)
	return os.WriteFile(cs.path, b, 0o644)
}
