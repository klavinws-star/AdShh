package main

import "unsafe"

type trayIdentifier struct {
	Size uint32
	Hwnd uintptr
	ID   uint32
	Guid guid
}
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

var popupPositioning, popupMenuActive bool
var popupAnchor box
var hasPopupAnchor bool

func trayAnchor(cursorFallback bool) box {
	var r rect
	id := trayIdentifier{Hwnd: app.hwnd, ID: 1}
	id.Size = uint32(unsafe.Sizeof(id))
	proc := shell32.NewProc("Shell_NotifyIconGetRect")
	if trayReady && proc.Find() == nil {
		hr, _, _ := proc.Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&r)))
		if int32(hr) >= 0 && r.R > r.L && r.B > r.T {
			return box(r)
		}
	}
	if cursorFallback {
		var p point
		if ok, _, _ := user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p))); ok != 0 {
			return box{p.X, p.Y, p.X + 1, p.Y + 1}
		}
	}
	var work rect
	if ok, _, _ := user32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0); ok != 0 {
		return box{work.R - 24, work.B, work.R - 8, work.B + 1}
	}
	return box{0, 0, 1, 1}
}
func positionFlyout(a box, overrideDPI uintptr) {
	if popupPositioning {
		return
	}
	popupPositioning = true
	defer func() { popupPositioning = false }()
	mon, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&a)), 2)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(mon, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return
	}
	dpi := overrideDPI
	if dpi == 0 {
		proc := systemDLL("shcore.dll").NewProc("GetDpiForMonitor")
		if proc.Find() == nil {
			var x, y uint32
			hr, _, _ := proc.Call(mon, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)))
			if int32(hr) >= 0 {
				dpi = uintptr(x)
			}
		}
	}
	if dpi == 0 {
		dpi = 96
	}
	w, h, gap := int32(baseW*dpi/96), int32(baseH*dpi/96), int32(8*dpi/96)
	// Scale proportionally on unusually small work areas.
	maxW, maxH := mi.Work.R-mi.Work.L-2*gap, mi.Work.B-mi.Work.T-2*gap
	if maxW > 0 && w > maxW {
		h = h * maxW / w
		w = maxW
	}
	if maxH > 0 && h > maxH {
		w = w * maxH / h
		h = maxH
	}
	b := flyoutPlacement(box(mi.Work), a, w, h, gap)
	user32.NewProc("SetWindowPos").Call(app.hwnd, ^uintptr(0), uintptr(b.L), uintptr(b.T), uintptr(b.R-b.L), uintptr(b.B-b.T), 0x0010)
}
func openFlyout(cursorFallback bool) {
	fg, _, _ := user32.NewProc("GetForegroundWindow").Call()
	flyoutDismissState.open(fg, flyoutMouseDown())
	popupAnchor = trayAnchor(cursorFallback)
	hasPopupAnchor = true
	positionFlyout(popupAnchor, 0)
	user32.NewProc("ShowWindow").Call(app.hwnd, SW_SHOW)
	user32.NewProc("SetForegroundWindow").Call(app.hwnd)
	fg, _, _ = user32.NewProc("GetForegroundWindow").Call()
	if fg == app.hwnd {
		flyoutDismissState.sawOwn = true
	}
	repaint()
}

// Poll only while visible, with the existing UI timer. No global input hook.
var flyoutDismissState flyoutDismiss

var asyncMouseKeyState = user32.NewProc("GetAsyncKeyState")

func flyoutMouseDown() bool {
	for _, key := range [...]uintptr{0x01, 0x02, 0x04, 0x05, 0x06} {
		v, _, _ := asyncMouseKeyState.Call(key)
		if v&0x8000 != 0 {
			return true
		}
	}
	return false
}
func pointInsideWindow(hwnd uintptr, pt point) bool {
	if hwnd == 0 {
		return false
	}
	if v, _, _ := pIsWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	var r rect
	ok, _, _ := user32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return ok != 0 && pt.X >= r.L && pt.X < r.R && pt.Y >= r.T && pt.Y < r.B
}
func dismissFlyout(hwnd uintptr) {
	cancelPanelPointer(hwnd)
	closeAtelierPopup(false)
	user32.NewProc("ShowWindow").Call(hwnd, SW_HIDE)
}
func checkFlyoutDismiss(hwnd uintptr) bool {
	if !trayReady {
		return false
	}
	if v, _, _ := pIsWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	fg, _, _ := user32.NewProc("GetForegroundWindow").Call()
	own := fg == hwnd || (atelierPopup != 0 && fg == atelierPopup)
	down := flyoutMouseDown()
	outside := false
	if down {
		var pt point
		if ok, _, _ := user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt))); ok != 0 {
			outside = !pointInsideWindow(hwnd, pt) && !pointInsideWindow(atelierPopup, pt)
		}
	}
	// A native modal dialog runs a nested message loop. Don't hide its owner.
	modal := popupMenuActive && atelierPopup == 0
	dragging := pointer.action != "" || atelierPopupPressed != 0
	if flyoutDismissState.sample(fg, own, down, outside, dragging, modal) {
		dismissFlyout(hwnd)
		return true
	}
	return false
}
