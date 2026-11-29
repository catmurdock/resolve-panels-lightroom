package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	pSendInput              = user32.NewProc("SendInput")
	pMapVirtualKeyW         = user32.NewProc("MapVirtualKeyW")
	pGetForegroundWindow    = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadProcess = user32.NewProc("GetWindowThreadProcessId")
	pMessageBoxW            = user32.NewProc("MessageBoxW")
	pGetWindowTextW         = user32.NewProc("GetWindowTextW")
	pSetProcessDpiCtx       = user32.NewProc("SetProcessDpiAwarenessContext")
)

type keybdInput struct {
	wVk, wScan  uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type input struct {
	typ uint32
	_   uint32
	ki  keybdInput
	_   [8]byte
}

var extendedVK = map[uint16]bool{0x21: true, 0x22: true, 0x23: true, 0x24: true,
	0x25: true, 0x26: true, 0x27: true, 0x28: true, 0x2D: true, 0x2E: true}

func keyEvent(vk uint16, up bool) input {
	var f uint32
	if up {
		f |= 0x2
	}
	if extendedVK[vk] {
		f |= 0x1
	}
	sc, _, _ := pMapVirtualKeyW.Call(uintptr(vk), 0)
	return input{typ: 1, ki: keybdInput{wVk: vk, wScan: uint16(sc), dwFlags: f}}
}

func sendCombo(c Combo) {
	var ev []input
	for _, v := range c {
		ev = append(ev, keyEvent(v, false))
	}
	for i := len(c) - 1; i >= 0; i-- {
		ev = append(ev, keyEvent(c[i], true))
	}
	if len(ev) == 0 {
		return
	}
	pSendInput.Call(uintptr(len(ev)), uintptr(unsafe.Pointer(&ev[0])), unsafe.Sizeof(ev[0]))
}

func processName(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:n])))
}

func foregroundExe() string {
	hwnd, _, _ := pGetForegroundWindow.Call()
	if hwnd == 0 {
		return ""
	}
	var pid uint32
	pGetWindowThreadProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return processName(pid)
}

// foregroundInfo: programmanaam en venstertitel van het actieve venster.
func foregroundInfo() (exe, title string) {
	hwnd, _, _ := pGetForegroundWindow.Call()
	if hwnd == 0 {
		return "", ""
	}
	var pid uint32
	pGetWindowThreadProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	buf := make([]uint16, 512)
	n, _, _ := pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return processName(pid), windows.UTF16ToString(buf[:n])
}

// Scherpe weergave op schermen met schaling (125%, 150% …).
func setDPIAware() {
	if pSetProcessDpiCtx.Find() == nil {
		pSetProcessDpiCtx.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	}
}

func processRunning(name string) bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	name = strings.ToLower(name)
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		if strings.ToLower(windows.UTF16ToString(pe.ExeFile[:])) == name {
			return true
		}
	}
	return false
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const runName = "SpeedEditorLR"

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runName)
	return err == nil
}

func setAutostart(on bool, exe string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		return k.SetStringValue(runName, fmt.Sprintf(`"%s"`, exe))
	}
	err = k.DeleteValue(runName)
	if err == registry.ErrNotExist {
		return nil
	}
	return err
}

// openInBrowser is de noodoplossing als WebView2 ontbreekt.
func openInBrowser(url string) {
	verb, _ := windows.UTF16PtrFromString("open")
	u, _ := windows.UTF16PtrFromString(url)
	windows.ShellExecute(0, verb, u, nil, nil, windows.SW_SHOWNORMAL)
}

func messageBox(title, text string) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40)
}

var instanceMutex windows.Handle

// singleInstance: bij een update wacht de nieuwe versie even tot de oude weg is.
func singleInstance() bool {
	name, _ := windows.UTF16PtrFromString("Local\\SpeedEditorLR")
	for i := 0; i < 20; i++ {
		h, err := windows.CreateMutex(nil, false, name)
		if err != windows.ERROR_ALREADY_EXISTS {
			instanceMutex = h
			return true
		}
		windows.CloseHandle(h)
		if !isUpdatedStart() {
			return false
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}

func releaseSingleInstance() {
	if instanceMutex != 0 {
		windows.CloseHandle(instanceMutex)
		instanceMutex = 0
	}
}

func isUpdatedStart() bool {
	for _, a := range os.Args[1:] {
		if a == "--updated" {
			return true
		}
	}
	return false
}
