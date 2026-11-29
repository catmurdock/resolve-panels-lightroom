package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed settings.html
var settingsHTML string

type Web struct {
	r     *Runner
	cfg   *ConfigStore
	token string
	addr  string
	onChg func()
}

func startWeb(r *Runner, cfg *ConfigStore, onChg func()) (*Web, error) {
	tb := make([]byte, 16)
	rand.Read(tb)
	w := &Web{r: r, cfg: cfg, token: hex.EncodeToString(tb), onChg: onChg}
	ln, err := net.Listen("tcp", "127.0.0.1:47812")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
	}
	w.addr = ln.Addr().String()
	mux := http.NewServeMux()
	mux.HandleFunc("/", w.page)
	mux.HandleFunc("/api/state", w.api(w.state))
	mux.HandleFunc("/api/config", w.api(w.saveConfig))
	mux.HandleFunc("/api/enabled", w.api(w.setEnabled))
	mux.HandleFunc("/api/autostart", w.api(w.setAuto))
	mux.HandleFunc("/api/defaults", w.api(w.defaults))
	mux.HandleFunc("/api/language", w.api(w.setLanguage))
	mux.HandleFunc("/api/presets", w.api(w.presets))
	mux.HandleFunc("/api/plugin/install", w.api(w.pluginInstall))
	mux.HandleFunc("/api/device/identify", w.api(w.deviceIdentify))
	mux.HandleFunc("/api/wheel/calib", w.api(w.wheelCalib))
	mux.HandleFunc("/api/layout", w.api(w.layout))
	mux.HandleFunc("/api/device/rename", w.api(w.deviceRename))
	go http.Serve(ln, mux)
	return w, nil
}

func (w *Web) URL() string { return fmt.Sprintf("http://%s/?t=%s", w.addr, w.token) }

func (w *Web) hostOK(req *http.Request) bool {
	return req.Host == w.addr
}

func (w *Web) page(rw http.ResponseWriter, req *http.Request) {
	if !w.hostOK(req) || req.URL.Path != "/" || req.URL.Query().Get("t") != w.token {
		http.Error(rw, "niet toegestaan", http.StatusForbidden)
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(rw, strings.Replace(settingsHTML, "__TOKEN__", w.token, 1))
}

func (w *Web) api(h func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(rw http.ResponseWriter, req *http.Request) {
		if !w.hostOK(req) || req.Header.Get("X-Token") != w.token {
			http.Error(rw, "niet toegestaan", http.StatusForbidden)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		h(rw, req)
	}
}

func (w *Web) state(rw http.ResponseWriter, _ *http.Request) {
	active, detected, manual := w.r.Page()
	lk, _ := w.r.lastKey.Load().(string)
	lkd, _ := w.r.lastKeyDev.Load().(string)
	json.NewEncoder(rw).Encode(map[string]any{
		"config":       w.cfg.Get(),
		"status":       w.r.Status(),
		"enabled":      w.r.enabled.Load(),
		"autostart":    autostartEnabled(),
		"lastKey":      lk,
		"lastKeyDev":   lkd,
		"layoutBackup": fileExists(layoutBackupFile()),
		"lastKeyAt":    w.r.lastKeyAt.Load(),
		"page":         active,
		"detected":     detected,
		"manual":       manual,
		"devices":      w.r.Devices(),
		"calib":        map[string]any{"on": w.r.calibrating.Load(), "sum": w.r.calibSum.Load()},
		"plugin":       w.pluginInfo(),
	})
}

func (w *Web) saveConfig(rw http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(rw, "POST", http.StatusMethodNotAllowed)
		return
	}
	var c Config
	if err := json.NewDecoder(req.Body).Decode(&c); err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	c.DeviceNames = w.cfg.Get().DeviceNames // namen gaan via /api/device/rename
	var bad []string
	check := func(where string, l Layer) {
		for _, set := range []map[string]string{l.Keymap, l.Long} {
			for k, v := range set {
				if v == "" {
					continue
				}
				if err := validAction(v); err != nil {
					bad = append(bad, where+k+": "+err.Error())
				}
			}
		}
		for _, set := range []map[string]JogMode{l.JogModes, l.Hold} {
			for k, m := range set {
				for _, v := range []string{m.Left, m.Right} {
					if v == "" {
						continue
					}
					if err := validAction(v); err != nil {
						bad = append(bad, where+k+": "+err.Error())
					}
				}
			}
		}
	}
	check("", c.Layer)
	for id, l := range c.Pages {
		check(id+"/", l)
	}
	if len(bad) > 0 {
		rw.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(rw).Encode(map[string]any{"error": strings.Join(bad, "; ")})
		return
	}
	if err := w.cfg.Set(c); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	w.onChg()
	json.NewEncoder(rw).Encode(map[string]any{"ok": true})
}

func (w *Web) setEnabled(rw http.ResponseWriter, req *http.Request) {
	var b struct{ On bool }
	json.NewDecoder(req.Body).Decode(&b)
	w.r.enabled.Store(b.On)
	w.onChg()
	json.NewEncoder(rw).Encode(map[string]any{"ok": true})
}

func (w *Web) setAuto(rw http.ResponseWriter, req *http.Request) {
	var b struct{ On bool }
	json.NewDecoder(req.Body).Decode(&b)
	exe, _ := os.Executable()
	err := setAutostart(b.On, exe)
	w.onChg()
	json.NewEncoder(rw).Encode(map[string]any{"ok": err == nil})
}

func (w *Web) defaults(rw http.ResponseWriter, _ *http.Request) {
	json.NewEncoder(rw).Encode(defaultConfig())
}

func (w *Web) setLanguage(rw http.ResponseWriter, req *http.Request) {
	var b struct{ Lang string }
	json.NewDecoder(req.Body).Decode(&b)
	c := w.cfg.Get()
	c.Language = b.Lang
	// standaardnamen van de wielfuncties meevertalen
	tl := func(l Layer) {
		for k, m := range l.JogModes {
			m.Label = translateJogLabel(m.Label, b.Lang)
			l.JogModes[k] = m
		}
		for k, m := range l.Hold {
			m.Label = translateJogLabel(m.Label, b.Lang)
			l.Hold[k] = m
		}
	}
	tl(c.Layer)
	for _, l := range c.Pages {
		tl(l)
	}
	err := w.cfg.Set(c)
	w.onChg()
	json.NewEncoder(rw).Encode(map[string]any{"ok": err == nil})
}

func (w *Web) pluginInfo() map[string]any {
	st, ver := LRState{Rating: -1}, ""
	conn := false
	if w.r.lr != nil {
		conn = w.r.lr.Connected()
		st, ver = w.r.lr.State()
	}
	return map[string]any{"connected": conn, "version": ver, "install": pluginStatus(), "lr": st, "path": pluginTarget()}
}

func (w *Web) presets(rw http.ResponseWriter, _ *http.Request) {
	// Mode.Label is Nederlands; labelEn = de naam voor het Engelse venster
	type wp struct {
		WheelPreset
		LabelEN string `json:"labelEn"`
	}
	wheel := make([]wp, len(wheelPresets))
	for i, w := range wheelPresets {
		wheel[i] = wp{w, translateJogLabel(w.Mode.Label, "en")}
	}
	json.NewEncoder(rw).Encode(map[string]any{"groups": presetGroups, "wheel": wheel})
}

func (w *Web) pluginInstall(rw http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(rw, "POST", http.StatusMethodNotAllowed)
		return
	}
	err := installPlugin()
	res := map[string]any{"ok": err == nil, "status": pluginStatus()}
	if err != nil {
		res["error"] = err.Error()
	}
	json.NewEncoder(rw).Encode(res)
}

// Apparaat laten knipperen, zodat je ziet welke Speed Editor welke kaart is.
func (w *Web) deviceIdentify(rw http.ResponseWriter, req *http.Request) {
	var b struct {
		ID string `json:"id"`
	}
	if req.Method != http.MethodPost || json.NewDecoder(req.Body).Decode(&b) != nil {
		http.Error(rw, "POST {id}", http.StatusBadRequest)
		return
	}
	json.NewEncoder(rw).Encode(map[string]bool{"ok": w.r.Identify(b.ID)})
}

// Eigen naam voor een Speed Editor (leeg = standaardnaam).
func (w *Web) deviceRename(rw http.ResponseWriter, req *http.Request) {
	var b struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if req.Method != http.MethodPost || json.NewDecoder(req.Body).Decode(&b) != nil || b.ID == "" {
		http.Error(rw, "POST {id, name}", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(b.Name)
	if len([]rune(name)) > 40 {
		name = string([]rune(name)[:40])
	}
	c := w.cfg.Get()
	if c.DeviceNames == nil {
		c.DeviceNames = map[string]string{}
	}
	if name == "" {
		delete(c.DeviceNames, b.ID)
	} else {
		c.DeviceNames[b.ID] = name
	}
	if err := w.cfg.Set(c); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	w.onChg()
	json.NewEncoder(rw).Encode(map[string]bool{"ok": true})
}

// Wiel kalibreren: tijdens het meten telt de exe alleen de draaiing op (het wiel
// doet dan niets in Lightroom). Stopt vanzelf na 2 minuten.
var calibGen atomic.Int64

func (w *Web) wheelCalib(rw http.ResponseWriter, req *http.Request) {
	var b struct {
		Action string `json:"action"`
	}
	if req.Method != http.MethodPost || json.NewDecoder(req.Body).Decode(&b) != nil {
		http.Error(rw, "POST {action}", http.StatusBadRequest)
		return
	}
	switch b.Action {
	case "start":
		w.r.calibSum.Store(0)
		w.r.calibrating.Store(true)
		g := calibGen.Add(1)
		time.AfterFunc(2*time.Minute, func() {
			if calibGen.Load() == g {
				w.r.calibrating.Store(false)
			}
		})
	case "stop":
		calibGen.Add(1)
		w.r.calibrating.Store(false)
		logf("kalibratie gestopt: som %d", w.r.calibSum.Load())
	default:
		http.Error(rw, "start|stop", http.StatusBadRequest)
		return
	}
	json.NewEncoder(rw).Encode(map[string]any{"ok": true, "sum": w.r.calibSum.Load()})
}

// ---- slimme indeling proberen, en terug naar de vorige ----

func layoutBackupFile() string { return filepath.Join(configDir(), "config.voor-slimme-indeling.json") }

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func (w *Web) layout(rw http.ResponseWriter, req *http.Request) {
	var b struct {
		Action string `json:"action"`
	}
	if req.Method != http.MethodPost || json.NewDecoder(req.Body).Decode(&b) != nil {
		http.Error(rw, "POST {action}", http.StatusBadRequest)
		return
	}
	cur := w.cfg.Get()
	switch b.Action {
	case "smart":
		// reservekopie alleen de eerste keer: zo blijft "terug" altijd je eigen indeling
		if !fileExists(layoutBackupFile()) {
			data, _ := json.MarshalIndent(cur, "", "  ")
			if err := os.WriteFile(layoutBackupFile(), data, 0o644); err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		if err := w.cfg.Set(applySmartLayout(cur)); err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}
		logf("slimme indeling toegepast")
	case "restore":
		data, err := os.ReadFile(layoutBackupFile())
		if err != nil {
			http.Error(rw, "geen reservekopie", http.StatusNotFound)
			return
		}
		old, ok := parseConfig(data)
		if !ok {
			http.Error(rw, "reservekopie onleesbaar", http.StatusInternalServerError)
			return
		}
		old.Language = cur.Language
		if err := w.cfg.Set(old); err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}
		os.Remove(layoutBackupFile())
		logf("vorige indeling teruggezet")
	default:
		http.Error(rw, "smart|restore", http.StatusBadRequest)
		return
	}
	w.onChg()
	json.NewEncoder(rw).Encode(map[string]bool{"ok": true})
}
