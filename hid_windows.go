package main

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	hidDLL                      = windows.NewLazySystemDLL("hid.dll")
	setupapi                    = windows.NewLazySystemDLL("setupapi.dll")
	pHidD_GetHidGuid            = hidDLL.NewProc("HidD_GetHidGuid")
	pHidD_SetFeature            = hidDLL.NewProc("HidD_SetFeature")
	pHidD_GetFeature            = hidDLL.NewProc("HidD_GetFeature")
	pHidD_GetInputReport        = hidDLL.NewProc("HidD_GetInputReport")
	pHidD_GetSerialNumberString = hidDLL.NewProc("HidD_GetSerialNumberString")
	pHidD_SetOutputReport       = hidDLL.NewProc("HidD_SetOutputReport")
	pHidD_GetPreparsedData      = hidDLL.NewProc("HidD_GetPreparsedData")
	pHidD_FreePreparsedData     = hidDLL.NewProc("HidD_FreePreparsedData")
	pHidP_GetCaps               = hidDLL.NewProc("HidP_GetCaps")
	pSetupDiGetClassDevsW       = setupapi.NewProc("SetupDiGetClassDevsW")
	pSetupDiEnumDeviceIfaces    = setupapi.NewProc("SetupDiEnumDeviceInterfaces")
	pSetupDiGetIfaceDetailW     = setupapi.NewProc("SetupDiGetDeviceInterfaceDetailW")
	pSetupDiDestroyDevInfoLst   = setupapi.NewProc("SetupDiDestroyDeviceInfoList")
)

type hidpCaps struct {
	Usage, UsagePage                           uint16
	InputLen, OutputLen, FeatureLen            uint16
	Reserved                                   [17]uint16
	NumLinkCollectionNodes, NumInputButtonCaps uint16
	NumInputValueCaps, NumInputDataIndices     uint16
	NumOutputButtonCaps, NumOutputValueCaps    uint16
	NumOutputDataIndices, NumFeatureButtonCaps uint16
	NumFeatureValueCaps, NumFeatureDataIndices uint16
}

type spDeviceInterfaceData struct {
	cbSize   uint32
	guid     windows.GUID
	flags    uint32
	reserved uintptr
}

func hidPaths() ([]string, error) {
	var guid windows.GUID
	pHidD_GetHidGuid.Call(uintptr(unsafe.Pointer(&guid)))
	const DIGCF_PRESENT, DIGCF_DEVICEINTERFACE = 0x2, 0x10
	h, _, err := pSetupDiGetClassDevsW.Call(uintptr(unsafe.Pointer(&guid)), 0, 0, DIGCF_PRESENT|DIGCF_DEVICEINTERFACE)
	if h == uintptr(windows.InvalidHandle) {
		return nil, err
	}
	defer pSetupDiDestroyDevInfoLst.Call(h)
	var out []string
	for i := 0; ; i++ {
		var ifd spDeviceInterfaceData
		ifd.cbSize = uint32(unsafe.Sizeof(ifd))
		r, _, _ := pSetupDiEnumDeviceIfaces.Call(h, 0, uintptr(unsafe.Pointer(&guid)), uintptr(i), uintptr(unsafe.Pointer(&ifd)))
		if r == 0 {
			break
		}
		var need uint32
		pSetupDiGetIfaceDetailW.Call(h, uintptr(unsafe.Pointer(&ifd)), 0, 0, uintptr(unsafe.Pointer(&need)), 0)
		if need == 0 {
			continue
		}
		buf := make([]byte, need)
		// cbSize of SP_DEVICE_INTERFACE_DETAIL_DATA_W: 8 on x64
		*(*uint32)(unsafe.Pointer(&buf[0])) = 8
		r, _, _ = pSetupDiGetIfaceDetailW.Call(h, uintptr(unsafe.Pointer(&ifd)), uintptr(unsafe.Pointer(&buf[0])), uintptr(need), 0, 0)
		if r == 0 {
			continue
		}
		path := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(&buf[4])))
		if _, ok := typeForPath(path); ok { // bekende Blackmagic-apparaten
			out = append(out, path)
		}
	}
	return out, nil
}

type winHID struct {
	path    string
	h       windows.Handle
	caps    hidpCaps
	event   windows.Handle
	ov      windows.Overlapped
	buf     []byte
	pending bool
}

// blackmagicPaths: alle HID-interfaces van aangesloten Blackmagic-apparaten (USB en Bluetooth).
func blackmagicPaths() []string {
	p, _ := hidPaths()
	return p
}

// openSpeedEditorAt opent één interface; errNotUsable als het niet de bedieningsinterface is.
func openSpeedEditorAt(path string) (HIDDevice, error) {
	d, err := openHID(path)
	if err != nil {
		return nil, err
	}
	if d.caps.FeatureLen == 0 {
		d.Close()
		return nil, errNotUsable
	}
	return d, nil
}

// Serial: serienummer van de Speed Editor (leeg als Windows het niet geeft).
func (d *winHID) Serial() string {
	buf := make([]uint16, 128)
	r, _, _ := pHidD_GetSerialNumberString.Call(uintptr(d.h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)*2))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

func openHID(path string) (*winHID, error) {
	p, _ := windows.UTF16PtrFromString(path)
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, err
	}
	d := &winHID{h: h, path: path}
	var pp uintptr
	if r, _, _ := pHidD_GetPreparsedData.Call(uintptr(h), uintptr(unsafe.Pointer(&pp))); r == 0 {
		windows.CloseHandle(h)
		return nil, errors.New("geen preparsed data")
	}
	pHidP_GetCaps.Call(pp, uintptr(unsafe.Pointer(&d.caps)))
	pHidD_FreePreparsedData.Call(pp)
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		windows.CloseHandle(h)
		return nil, err
	}
	d.event = ev
	return d, nil
}

func pad(data []byte, n uint16) []byte {
	if int(n) <= len(data) {
		return data
	}
	b := make([]byte, n)
	copy(b, data)
	return b
}

func (d *winHID) SetFeature(data []byte) error {
	b := pad(data, d.caps.FeatureLen)
	r, _, err := pHidD_SetFeature.Call(uintptr(d.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return err
	}
	return nil
}

func (d *winHID) GetFeature(id byte, n int) ([]byte, error) {
	l := int(d.caps.FeatureLen)
	if l < n {
		l = n
	}
	b := make([]byte, l)
	b[0] = id
	r, _, err := pHidD_GetFeature.Call(uintptr(d.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return nil, err
	}
	return b, nil
}

// GetInput vraagt een invoerrapport direct op (bijv. 0x07 = batterij), zonder te wachten
// tot de Speed Editor het zelf stuurt.
func (d *winHID) GetInput(id byte) ([]byte, error) {
	n := int(d.caps.InputLen)
	if n == 0 {
		n = 64
	}
	b := make([]byte, n)
	b[0] = id
	r, _, err := pHidD_GetInputReport.Call(uintptr(d.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return nil, err
	}
	return b, nil
}

func (d *winHID) Write(data []byte) error {
	b := pad(data, d.caps.OutputLen)
	r, _, err := pHidD_SetOutputReport.Call(uintptr(d.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return err
	}
	return nil
}

// Read houdt één lees-opdracht open over meerdere aanroepen heen, zodat er bij
// een time-out geen rapport verloren gaat. Buffer en OVERLAPPED staan in de
// (heap-)struct: Windows schrijft er asynchroon in, dus ze mogen niet verplaatsen.
func (d *winHID) Read(timeout time.Duration) ([]byte, error) {
	if !d.pending {
		n := int(d.caps.InputLen)
		if n == 0 {
			n = 64
		}
		if len(d.buf) != n {
			d.buf = make([]byte, n)
		}
		d.ov = windows.Overlapped{HEvent: d.event}
		windows.ResetEvent(d.event)
		err := windows.ReadFile(d.h, d.buf, nil, &d.ov)
		if err != nil && err != windows.ERROR_IO_PENDING {
			return nil, err
		}
		d.pending = true
	}
	ev, _ := windows.WaitForSingleObject(d.event, uint32(timeout.Milliseconds()))
	if ev == uint32(windows.WAIT_TIMEOUT) {
		return nil, nil
	}
	var got uint32
	err := windows.GetOverlappedResult(d.h, &d.ov, &got, false)
	d.pending = false
	if err != nil {
		return nil, err
	}
	out := make([]byte, got)
	copy(out, d.buf[:got])
	return out, nil
}

func (d *winHID) Close() error {
	if d.pending {
		windows.CancelIoEx(d.h, &d.ov)
		var got uint32
		windows.GetOverlappedResult(d.h, &d.ov, &got, true)
		d.pending = false
	}
	windows.CloseHandle(d.event)
	return windows.CloseHandle(d.h)
}

// Kind: Bluetooth-HID-paden bevatten de HID-over-GATT-service (BLE) of BTHENUM
// (klassiek Bluetooth); al het andere is USB.
func (d *winHID) Kind() string { return connKind(d.path) }
