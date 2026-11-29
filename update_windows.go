package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/systray"
)

// Automatisch bijwerken: staat er naast de exe een "<naam>.update.exe", dan
// wisselt de draaiende exe zichzelf om (een draaiende exe mag op Windows wel
// hernoemd worden, niet overschreven) en start de nieuwe versie.

func updatePaths() (exe, upd, old string) {
	exe, _ = os.Executable()
	base := strings.TrimSuffix(exe, filepath.Ext(exe))
	return exe, base + ".update.exe", base + ".old.exe"
}

func cleanupOldExe() {
	_, _, old := updatePaths()
	for i := 0; i < 10; i++ {
		if err := os.Remove(old); err == nil || os.IsNotExist(err) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// before() stopt het werk en geeft extra startopties voor de nieuwe versie terug.
func watchForUpdate(before func() []string) {
	exe, upd, old := updatePaths()
	for {
		time.Sleep(3 * time.Second)
		st, err := os.Stat(upd)
		if err != nil || st.Size() < 1<<20 || time.Since(st.ModTime()) < 3*time.Second {
			continue // nog niet (volledig) neergezet
		}
		logf("update gevonden, omwisselen")
		os.Remove(old)
		if err := os.Rename(exe, old); err != nil {
			logf("update: hernoemen mislukt: %v", err)
			continue
		}
		if err := os.Rename(upd, exe); err != nil {
			logf("update: plaatsen mislukt: %v", err)
			os.Rename(old, exe)
			continue
		}
		extra := before()
		releaseSingleInstance()
		if err := exec.Command(exe, append([]string{"--updated"}, extra...)...).Start(); err != nil {
			logf("update: starten mislukt: %v", err)
		}
		systray.Quit()
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}
}
