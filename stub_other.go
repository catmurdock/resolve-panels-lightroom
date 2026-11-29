//go:build !windows

package main

import (
	"errors"
	"sync"
)

// Stand-ins zodat logica en venster op Linux te testen zijn.

var (
	stubMu     sync.Mutex
	stubSent   []Combo
	stubOSD    []string
	stubFgExe  = "lightroom.exe"
	stubFgText = "Cat - Adobe Photoshop Lightroom Classic - Develop"
)

func blackmagicPaths() []string                   { return nil }
func openSpeedEditorAt(string) (HIDDevice, error) { return nil, errors.New("stub") }
func sendCombo(c Combo) {
	stubMu.Lock()
	stubSent = append(stubSent, c)
	stubMu.Unlock()
}
func foregroundExe() string            { return stubFgExe }
func foregroundInfo() (string, string) { return stubFgExe, stubFgText }
func processRunning(string) bool       { return false }
func autostartEnabled() bool           { return true }
func setAutostart(bool, string) error  { return nil }
func openSettingsWindow(u string)      {}
func setDPIAware()                     {}
func messageBox(string, string)        {}
func singleInstance() bool             { return true }
func setSettingsTitle(string)          {}
func cleanupOldExe()                   {}
func watchForUpdate(func() []string)   {}
func startOSD() func(string) {
	return func(s string) { stubMu.Lock(); stubOSD = append(stubOSD, s); stubMu.Unlock() }
}
