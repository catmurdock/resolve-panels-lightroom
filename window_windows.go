package main

import (
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

var (
	pSetWindowPos          = user32.NewProc("SetWindowPos")
	pShowWindow            = user32.NewProc("ShowWindow")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pGetDpiForWindow       = user32.NewProc("GetDpiForWindow")
	pSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	pSendMessageW          = user32.NewProc("SendMessageW")
	pCreateIconFromResEx   = user32.NewProc("CreateIconFromResourceEx")
	pCoInitializeEx        = windows.NewLazySystemDLL("ole32.dll").NewProc("CoInitializeEx")
	pDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	pSetWindowTextW        = user32.NewProc("SetWindowTextW")
	winTitle               = "Speed Editor LR 2"

	winMu   sync.Mutex
	winHwnd uintptr
)

type rect struct{ Left, Top, Right, Bottom int32 }

// openSettingsWindow opent het instellingenvenster als eigen programmavenster
// (WebView2, standaard aanwezig in Windows 11). Staat het al open, dan komt
// het naar voren. Zonder WebView2 valt het terug op de standaardbrowser.
func openSettingsWindow(url string) {
	winMu.Lock()
	if winHwnd != 0 {
		h := winHwnd
		winMu.Unlock()
		pShowWindow.Call(h, 9) // SW_RESTORE
		pSetForegroundWindow.Call(h)
		return
	}
	winMu.Unlock()

	go func() {
		runtime.LockOSThread()
		// WebView2 vereist een STA-thread; de bibliotheek doet dit alleen voor de hoofdthread.
		pCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
		w := webview2.NewWithOptions(webview2.WebViewOptions{
			DataPath:  filepath.Join(configDir(), "webview"),
			AutoFocus: true,
			WindowOptions: webview2.WindowOptions{
				Title: "Speed Editor LR", Width: 1280, Height: 800, Center: true,
			},
		})
		if w == nil {
			openInBrowser(url)
			return
		}
		h := uintptr(w.Window())
		winMu.Lock()
		winHwnd = h
		winMu.Unlock()

		setWindowIcon(h)
		darkTitleBar(h)
		setSettingsTitle("")
		fitWindow(h)
		w.Navigate(url)
		w.Run()

		winMu.Lock()
		winHwnd = 0
		winMu.Unlock()
		w.Destroy()
	}()
}

// fitWindow: 1440×900 (bij 100%), geschaald naar de DPI, maximaal 92% van het
// werkgebied, gecentreerd. Altijd liggend.
func fitWindow(h uintptr) {
	dpi := uint32(96)
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(h); d != 0 {
			dpi = uint32(d)
		}
	}
	var wa rect
	pSystemParametersInfoW.Call(0x30, 0, uintptr(unsafe.Pointer(&wa)), 0) // SPI_GETWORKAREA
	aw, ah := int(wa.Right-wa.Left), int(wa.Bottom-wa.Top)
	w, hh := 1440*int(dpi)/96, 900*int(dpi)/96
	if max := aw * 92 / 100; w > max {
		w = max
	}
	if max := ah * 92 / 100; hh > max {
		hh = max
	}
	x, y := int(wa.Left)+(aw-w)/2, int(wa.Top)+(ah-hh)/2
	pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), 0x0004|0x0010) // NOZORDER|NOACTIVATE
}

func setWindowIcon(h uintptr) {
	ico := makeICO(colActive)
	dib := ico[22:] // na ICONDIR + ICONDIRENTRY
	hi, _, _ := pCreateIconFromResEx.Call(uintptr(unsafe.Pointer(&dib[0])), uintptr(len(dib)), 1, 0x00030000, 32, 32, 0)
	if hi != 0 {
		pSendMessageW.Call(h, 0x0080, 0, hi) // WM_SETICON small
		pSendMessageW.Call(h, 0x0080, 1, hi) // WM_SETICON big
	}
}

// Donkere titelbalk (Windows 10 20H1+ / 11), past bij het donkere venster.
func darkTitleBar(h uintptr) {
	if pDwmSetWindowAttribute.Find() != nil {
		return
	}
	on := int32(1)
	pDwmSetWindowAttribute.Call(h, 20, uintptr(unsafe.Pointer(&on)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
}

// setSettingsTitle zet de venstertitel (in de gekozen taal). Leeg = laatste titel opnieuw.
func setSettingsTitle(title string) {
	winMu.Lock()
	if title != "" {
		winTitle = title
	}
	h, t := winHwnd, winTitle
	winMu.Unlock()
	if h != 0 {
		p, _ := windows.UTF16PtrFromString(t)
		pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(p)))
	}
}
