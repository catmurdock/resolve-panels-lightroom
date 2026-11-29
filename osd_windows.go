package main

import (
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Melding op het scherm: een klein, doorklikbaar venster onderin beeld dat
// na ~1,2 s weer verdwijnt. Steelt nooit de focus van Lightroom.

var (
	gdi32                 = windows.NewLazySystemDLL("gdi32.dll")
	pRegisterClassExW     = user32.NewProc("RegisterClassExW")
	pCreateWindowExW      = user32.NewProc("CreateWindowExW")
	pDefWindowProcW       = user32.NewProc("DefWindowProcW")
	pGetMessageW          = user32.NewProc("GetMessageW")
	pTranslateMessage     = user32.NewProc("TranslateMessage")
	pDispatchMessageW     = user32.NewProc("DispatchMessageW")
	pPostMessageW         = user32.NewProc("PostMessageW")
	pSetLayeredAttrs      = user32.NewProc("SetLayeredWindowAttributes")
	pSetTimer             = user32.NewProc("SetTimer")
	pKillTimer            = user32.NewProc("KillTimer")
	pBeginPaint           = user32.NewProc("BeginPaint")
	pEndPaint             = user32.NewProc("EndPaint")
	pFillRect             = user32.NewProc("FillRect")
	pDrawTextW            = user32.NewProc("DrawTextW")
	pInvalidateRect       = user32.NewProc("InvalidateRect")
	pGetDC                = user32.NewProc("GetDC")
	pReleaseDC            = user32.NewProc("ReleaseDC")
	pMonitorFromWindow    = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW      = user32.NewProc("GetMonitorInfoW")
	pSetWindowRgn         = user32.NewProc("SetWindowRgn")
	pCreateFontW          = gdi32.NewProc("CreateFontW")
	pSelectObject         = gdi32.NewProc("SelectObject")
	pDeleteObject         = gdi32.NewProc("DeleteObject")
	pSetTextColor         = gdi32.NewProc("SetTextColor")
	pSetBkMode            = gdi32.NewProc("SetBkMode")
	pCreateSolidBrush     = gdi32.NewProc("CreateSolidBrush")
	pCreateRoundRectRgn   = gdi32.NewProc("CreateRoundRectRgn")
	pGetTextExtentPoint32 = gdi32.NewProc("GetTextExtentPoint32W")
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
	private uint32
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type monitorInfo struct {
	cbSize    uint32
	rcMonitor rect
	rcWork    rect
	dwFlags   uint32
}

const (
	wmPaint   = 0x000F
	wmTimer   = 0x0113
	wmOSDShow = 0x8000 + 1 // WM_APP+1
)

var (
	osdMu   sync.Mutex
	osdText string
	osdHwnd uintptr
	osdFont uintptr
	osdDPI  uint32
	osdBg   uintptr
)

// startOSD start de meldingen-thread en geeft de functie terug om iets te tonen.
func startOSD() func(string) {
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		var hInst windows.Handle
		windows.GetModuleHandleEx(0, nil, &hInst)
		cls, _ := windows.UTF16PtrFromString("SpeedEditorLR_OSD")
		wc := wndClassEx{lpfnWndProc: windows.NewCallback(osdProc), hInstance: uintptr(hInst), lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		const exStyle = 0x00080000 | 0x00000008 | 0x00000080 | 0x08000000 | 0x00000020         // LAYERED|TOPMOST|TOOLWINDOW|NOACTIVATE|TRANSPARENT
		h, _, _ := pCreateWindowExW.Call(exStyle, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, // WS_POPUP
			0, 0, 10, 10, 0, 0, uintptr(hInst), 0)
		pSetLayeredAttrs.Call(h, 0, 235, 2) // LWA_ALPHA
		osdBg, _, _ = pCreateSolidBrush.Call(0x00241F1D)
		osdMu.Lock()
		osdHwnd = h
		osdMu.Unlock()
		close(ready)
		var m winMsg
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-ready
	return func(text string) {
		osdMu.Lock()
		osdText = text
		h := osdHwnd
		osdMu.Unlock()
		if h != 0 {
			pPostMessageW.Call(h, wmOSDShow, 0, 0)
		}
	}
}

func osdEnsureFont(h uintptr) {
	dpi := uint32(96)
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(h); d != 0 {
			dpi = uint32(d)
		}
	}
	if osdFont != 0 && dpi == osdDPI {
		return
	}
	if osdFont != 0 {
		pDeleteObject.Call(osdFont)
	}
	face, _ := windows.UTF16PtrFromString("Segoe UI Semibold")
	height := -int32(22 * dpi / 96)
	osdFont, _, _ = pCreateFontW.Call(uintptr(height), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	osdDPI = dpi
}

func osdProc(h, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmOSDShow:
		osdMu.Lock()
		text := osdText
		osdMu.Unlock()
		osdEnsureFont(h)
		t16, _ := windows.UTF16FromString(text)
		dc, _, _ := pGetDC.Call(h)
		old, _, _ := pSelectObject.Call(dc, osdFont)
		var sz struct{ cx, cy int32 }
		if len(t16) > 1 {
			pGetTextExtentPoint32.Call(dc, uintptr(unsafe.Pointer(&t16[0])), uintptr(len(t16)-1), uintptr(unsafe.Pointer(&sz)))
		}
		pSelectObject.Call(dc, old)
		pReleaseDC.Call(h, dc)

		pad := int32(osdDPI) * 22 / 96
		w, hh := sz.cx+2*pad, sz.cy+pad
		fg, _, _ := pGetForegroundWindow.Call()
		mon, _, _ := pMonitorFromWindow.Call(fg, 2) // MONITOR_DEFAULTTONEAREST
		mi := monitorInfo{}
		mi.cbSize = uint32(unsafe.Sizeof(mi))
		pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
		wa := mi.rcWork
		x := wa.Left + (wa.Right-wa.Left-w)/2
		y := wa.Bottom - hh - (wa.Bottom-wa.Top)/9
		pSetWindowPos.Call(h, ^uintptr(0) /* HWND_TOPMOST */, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), 0x0010) // NOACTIVATE
		rgn, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(hh+1), uintptr(hh/2), uintptr(hh/2))
		pSetWindowRgn.Call(h, rgn, 1)
		pInvalidateRect.Call(h, 0, 1)
		pShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
		pKillTimer.Call(h, 1)
		pSetTimer.Call(h, 1, 1200, 0)
		return 0
	case wmTimer:
		pKillTimer.Call(h, 1)
		pShowWindow.Call(h, 0)
		return 0
	case wmPaint:
		var ps paintStruct
		dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		rc.Right, rc.Bottom = 10000, 10000
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&rc)), osdBg)
		pSetBkMode.Call(dc, 1) // TRANSPARENT
		pSetTextColor.Call(dc, 0x00F0F0F0)
		old, _, _ := pSelectObject.Call(dc, osdFont)
		osdMu.Lock()
		t16, _ := windows.UTF16FromString(osdText)
		osdMu.Unlock()
		var cr rect
		pGetClientRect.Call(h, uintptr(unsafe.Pointer(&cr)))
		pDrawTextW.Call(dc, uintptr(unsafe.Pointer(&t16[0])), ^uintptr(0), uintptr(unsafe.Pointer(&cr)), 0x1|0x4|0x20) // CENTER|VCENTER|SINGLELINE
		pSelectObject.Call(dc, old)
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, msg, wp, lp)
	return r
}

var pGetClientRect = user32.NewProc("GetClientRect")
