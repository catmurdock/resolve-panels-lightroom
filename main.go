package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"
)

func main() {
	setDPIAware()
	if !singleInstance() {
		messageBox("Speed Editor LR 2", tr(loadConfig().Get().Language, "running"))
		return
	}
	_, statErr := os.Stat(filepath.Join(configDir(), "config.json"))
	firstRun := os.IsNotExist(statErr)

	openLog()
	cfg := loadConfig()
	logf("start V2, plugin %s", pluginStatus())
	// eigen plugin automatisch bijwerken als hij verouderd is (Lightroom laadt hem bij de volgende start)
	if pluginStatus() == "outdated" {
		if err := installPlugin(); err != nil {
			logf("plugin bijwerken mislukt: %v", err)
		} else {
			logf("plugin bijgewerkt")
		}
	}
	lr := &LRLink{}
	runner := NewRunner(cfg, lr)
	for _, a := range os.Args[1:] {
		if a == "--on" { // na een update: aan blijven als hij aan stond
			runner.enabled.Store(true)
		}
	}

	if firstRun {
		// V2 neemt het automatisch starten over van V1
		exe, _ := os.Executable()
		setAutostart(true, exe)
	}

	go cleanupOldExe()
	go watchForUpdate(func() []string {
		on := runner.enabled.Load()
		runner.quit.Store(true)
		lr.quit.Store(true)
		time.Sleep(500 * time.Millisecond) // Speed Editor netjes loslaten
		if on {
			return []string{"--on"}
		}
		return nil
	})

	systray.Run(func() { onReady(runner, cfg, lr, firstRun) }, func() {
		runner.quit.Store(true)
		lr.quit.Store(true)
	})
}

func onReady(r *Runner, cfg *ConfigStore, lr *LRLink, firstRun bool) {
	L := func(k string) string { return tr(cfg.Get().Language, k) }
	systray.SetIcon(makeICO(statusColor(r.Status())))

	mStatus := systray.AddMenuItem("", "")
	mStatus.Disable()
	mPlugin := systray.AddMenuItem("", "")
	mPlugin.Disable()
	mOn := systray.AddMenuItemCheckbox(L("on"), L("onTip"), r.enabled.Load())
	systray.AddSeparator()
	mSettings := systray.AddMenuItem(L("settings"), "")
	mAuto := systray.AddMenuItemCheckbox(L("autostart"), "", autostartEnabled())
	systray.AddSeparator()
	mQuit := systray.AddMenuItem(L("quit"), "")

	var refreshMu sync.Mutex
	refresh := func() {
		refreshMu.Lock()
		defer refreshMu.Unlock()
		st := r.Status()
		line := L(st)
		if st == "active" {
			line += " · " + L("page_"+r.ActivePage())
			if !cfg.Get().WheelEnabled {
				line += " · " + L("wheelOffShort")
			}
		}
		devs, batt, chg := r.Summary()
		if len(devs) == 1 && st == "active" {
			line += " · " + L("conn_"+devs[0].Kind)
		} else if len(devs) > 1 {
			line += " · " + fmt.Sprintf(L("devCount"), len(devs))
		}
		if batt >= 0 {
			line += fmt.Sprintf(" · %s %d%%", L("battery"), batt)
			if chg {
				line += L("chargingSuffix")
			}
		}
		systray.SetIcon(makeICO(statusColor(st)))
		systray.SetTooltip(L("tooltip") + ": " + line)
		mStatus.SetTitle(L("status") + ": " + line)
		if lr.Connected() {
			mPlugin.SetTitle("✓ " + L("lrOn"))
		} else {
			mPlugin.SetTitle("✗ " + L("lrOff"))
		}
		mOn.SetTitle(L("on"))
		mOn.SetTooltip(L("onTip"))
		mSettings.SetTitle(L("settings"))
		mAuto.SetTitle(L("autostart"))
		mQuit.SetTitle(L("quit"))
		setSettingsTitle(L("winTitle"))
		if r.enabled.Load() {
			mOn.Check()
		} else {
			mOn.Uncheck()
		}
		if autostartEnabled() {
			mAuto.Check()
		} else {
			mAuto.Uncheck()
		}
	}
	refresh()

	osd := startOSD()
	r.mu.Lock()
	r.onStatus = func(string) { refresh() }
	r.osd = osd
	r.mu.Unlock()

	// Lightroom-plugin
	// Verbindingsmeldingen alleen bij een echte verandering (niet bij elke herverbinding).
	var connSince time.Time
	var announced bool
	lr.OnConn = func(on bool) {
		logf("plugin verbonden: %v", on)
		if on {
			connSince = time.Now()
			if !announced {
				announced = true
				r.say(osdSystem, L("lrOn"))
			}
		} else if time.Since(connSince) > 10*time.Second {
			announced = false
			r.say(osdSystem, L("lrOff"))
		}
		r.markLeds()
		refresh()
	}
	lr.OnState = func(st LRState) {
		if p := moduleToPage(st.Module); p != "" {
			r.setDetected(p)
		}
		r.markLeds()
	}
	lr.OnValue = func(param string, v float64) {
		lang := cfg.Get().Language
		s := fmt.Sprintf("%+.2f", v)
		if param != "Exposure" {
			s = fmt.Sprintf("%+.0f", v)
			if param == "Temperature" && v > 1000 {
				s = fmt.Sprintf("%.0f K", v)
			}
		}
		if lang != "en" {
			s = strings.Replace(s, ".", ",", 1)
		}
		r.say(osdValue, paramName(param, lang)+"  "+s)
	}
	go lr.Run()

	web, err := startWeb(r, cfg, refresh)
	if err != nil {
		mSettings.Disable()
	}

	go r.Run()
	if firstRun && web != nil {
		openSettingsWindow(web.URL())
	}

	go func() {
		for {
			select {
			case <-mOn.ClickedCh:
				r.enabled.Store(!r.enabled.Load())
				refresh()
			case <-mSettings.ClickedCh:
				if web != nil {
					openSettingsWindow(web.URL())
				}
			case <-mAuto.ClickedCh:
				exe, _ := os.Executable()
				setAutostart(!autostartEnabled(), exe)
				refresh()
			case <-mQuit.ClickedCh:
				r.quit.Store(true)
				lr.quit.Store(true)
				systray.Quit()
				return
			}
		}
	}()
}
