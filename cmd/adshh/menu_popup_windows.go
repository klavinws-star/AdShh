package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var atelierPopup uintptr
var atelierPopupRows []atelierMenuRow
var atelierPopupSelection uint16
var atelierPopupPressed uint16
var atelierPopupRegistered bool
var atelierPopupOwnerVisible bool
var atelierPopupClass = utf16("AdShh.Atelier.Menu")

func popupMenu() {
	if atelierPopup != 0 {
		closeAtelierPopup(true)
		return
	}
	if popupMenuActive {
		return
	}
	inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	if !atelierPopupRegistered {
		wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: syscall.NewCallback(atelierPopupProc), Instance: inst, ClassName: atelierPopupClass}
		wc.Cursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32512)
		if v, _, _ := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc))); v == 0 {
			nativePopupMenu()
			return
		}
		atelierPopupRegistered = true
	}
	app.mu.Lock()
	enabled, status, count, compat, cue, mascot, autoUpdate := app.cfg.Enabled, app.status, app.cfg.Count, app.cfg.Compatibility, !app.cfg.AdCueOff, !app.cfg.MascotOff, app.cfg.AutoUpdateCheck
	app.mu.Unlock()
	atelierPopupRows = editionRows(atelierMenuRows(enabled, regAutoIsOn(), compat, status, fmt.Sprintf(tr("Рекламных блоков: %d"), count), cue, mascot, autoUpdate), liteEdition)
	var pt point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	visible, _, _ := pIsWindowVisible.Call(app.hwnd)
	atelierPopupOwnerVisible = visible != 0
	if atelierPopupOwnerVisible {
		atelierPopupRows = dashboardMenuRows(atelierPopupRows)
	}
	a := box{pt.X, pt.Y, pt.X + 1, pt.Y + 1}
	if atelierPopupOwnerVisible {
		var r rect
		if ok, _, _ := user32.NewProc("GetWindowRect").Call(app.hwnd, uintptr(unsafe.Pointer(&r))); ok != 0 {
			a = box(r)
		}
	} else {
		a = trayAnchor(true)
	}
	mon, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&a)), 2)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(mon, uintptr(unsafe.Pointer(&mi))); ok == 0 {
		nativePopupMenu()
		return
	}
	dpi := menuDPI(point{a.L, a.T})
	gap := menuScale(8, dpi)
	w, h := menuScale(menuWidth, dpi), menuScale(menuHeightFor(atelierPopupRows), dpi)
	maxW, maxH := mi.Work.R-mi.Work.L-2*gap, mi.Work.B-mi.Work.T-2*gap
	if maxW > 0 && w > maxW {
		h = h * maxW / w
		w = maxW
	}
	if maxH > 0 && h > maxH {
		w = w * maxH / h
		h = maxH
	}
	b := menuPlacement(box(mi.Work), a, w, h, gap, atelierPopupOwnerVisible)
	popupMenuActive = true
	atelierPopupSelection = 0
	atelierPopupPressed = 0
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0x88, uintptr(unsafe.Pointer(atelierPopupClass)), uintptr(unsafe.Pointer(utf16("AdShh menu"))), 0x80000000, uintptr(b.L), uintptr(b.T), uintptr(b.R-b.L), uintptr(b.B-b.T), app.hwnd, 0, inst, 0)
	if hwnd == 0 {
		popupMenuActive = false
		nativePopupMenu()
		return
	}
	atelierPopup = hwnd
	applyMenuRegion(hwnd)
	user32.NewProc("ShowWindow").Call(hwnd, SW_SHOW)
	user32.NewProc("SetForegroundWindow").Call(hwnd)
	user32.NewProc("SetFocus").Call(hwnd)
}
func applyMenuRegion(hwnd uintptr) {
	var r rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if r.R <= 0 || r.B <= 0 {
		return
	}
	radius := uintptr((r.R*24 + menuWidth/2) / menuWidth)
	region, _, _ := gdi32.NewProc("CreateRoundRectRgn").Call(0, 0, uintptr(r.R+1), uintptr(r.B+1), radius, radius)
	if region != 0 {
		if ok, _, _ := user32.NewProc("SetWindowRgn").Call(hwnd, region, 1); ok == 0 {
			pDeleteObject.Call(region)
		}
	}
}
func closeAtelierPopup(returnFocus bool) {
	hwnd := atelierPopup
	if hwnd == 0 {
		return
	}
	atelierPopup = 0
	// Suppress owner auto-hide while the owned popup is being destroyed.
	user32.NewProc("DestroyWindow").Call(hwnd)
	if returnFocus && atelierPopupOwnerVisible {
		user32.NewProc("SetForegroundWindow").Call(app.hwnd)
		user32.NewProc("SetFocus").Call(app.hwnd)
	}
	popupMenuActive = false
	atelierPopupRows = nil
	atelierPopupSelection = 0
	atelierPopupPressed = 0
}
func selectAtelierMenu(id uint16) {
	if id == 0 {
		return
	}
	for _, r := range atelierPopupRows {
		if r.id == id && !r.disabled && !r.separator {
			closeAtelierPopup(id != 104)
			onCommand(id)
			return
		}
	}
}
func atelierPopupProc(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case WM_PAINT:
		paintAtelierPopup(hwnd)
		return 0
	case 0x0014:
		return 1
	case 0x0006:
		if w&0xffff == 0 && hwnd == atelierPopup {
			owner := l == app.hwnd
			closeAtelierPopup(false)
			if !owner && trayReady {
				user32.NewProc("ShowWindow").Call(app.hwnd, SW_HIDE)
			}
		}
		return 0
	case WM_CLOSE:
		closeAtelierPopup(true)
		return 0
	case 0x0200, 0x0201, WM_LBUTTONUP:
		var r rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		if r.R <= 0 || r.B <= 0 {
			return 0
		}
		x := int32(int16(l)) * menuWidth / r.R
		y := int32(int16(l>>16)) * menuHeightFor(atelierPopupRows) / r.B
		id := menuHit(atelierPopupRows, x, y)
		if m == 0x0201 {
			atelierPopupPressed = id
			if id != 0 {
				user32.NewProc("SetCapture").Call(hwnd)
			}
			atelierPopupSelection = id
			user32.NewProc("InvalidateRect").Call(hwnd, 0, 0, 0)
		} else if m == WM_LBUTTONUP {
			chosen := menuRelease(atelierPopupPressed, id)
			atelierPopupPressed = 0
			if cap, _, _ := user32.NewProc("GetCapture").Call(); cap == hwnd {
				user32.NewProc("ReleaseCapture").Call()
			}
			selectAtelierMenu(chosen)
			if chosen == 0 {
				user32.NewProc("InvalidateRect").Call(hwnd, 0, 0, 0)
			}
		} else if id != atelierPopupSelection {
			atelierPopupSelection = id
			user32.NewProc("InvalidateRect").Call(hwnd, 0, 0, 0)
		}
		return 0
	case 0x0215, 0x001f: // capture lost or cancelled
		atelierPopupPressed = 0
		user32.NewProc("InvalidateRect").Call(hwnd, 0, 0, 0)
		return 0
	case 0x0100:
		switch w {
		case 0x1b:
			closeAtelierPopup(true)
			return 0
		case 0x26, 0x28, 0x09:
			dir := 1
			if w == 0x26 || (w == 0x09 && keyDown(0x10)) {
				dir = -1
			}
			atelierPopupSelection = menuStep(atelierPopupRows, atelierPopupSelection, dir)
			user32.NewProc("InvalidateRect").Call(hwnd, 0, 0, 0)
			return 0
		case 0xd, 0x20:
			selectAtelierMenu(atelierPopupSelection)
			return 0
		}
	case 0x02e0: // Honor suggested physical bounds when crossing DPI boundaries.
		if l != 0 {
			r := (*rect)(unsafe.Pointer(l))
			user32.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x14)
			applyMenuRegion(hwnd)
		}
		return 0
	}
	v, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, uintptr(m), w, l)
	return v
}
func paintAtelierPopup(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var r rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := r.R, r.B
	if w <= 0 || h <= 0 {
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	if mem == 0 {
		return
	}
	defer pDeleteDC.Call(mem)
	bmp, _, _ := pCreateCompatibleBitmap.Call(dc, uintptr(w), uintptr(h))
	if bmp == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(mem, bmp)
	defer func() { pSelectObject.Call(mem, old); pDeleteObject.Call(bmp) }()
	var g uintptr
	if v, _, _ := gdipFromHDC.Call(mem, uintptr(unsafe.Pointer(&g))); v != 0 || g == 0 {
		return
	}
	gdipSmoothing.Call(g, 5)
	pixelOffset.Call(g, 4)
	compositingQuality.Call(g, 2)
	gdipTextHint.Call(g, 4)
	interpolation.Call(g, 7)
	var format uintptr
	gdipFmt.Call(0x1000, 0, uintptr(unsafe.Pointer(&format)))
	if format == 0 {
		gdipDeleteG.Call(g)
		return
	}
	gdipFmtVAlign.Call(format, 1)
	gdipFmtHAlign.Call(format, 0)
	gdip.NewProc("GdipSetStringFormatTrimming").Call(format, 3)
	p := &gfx{g: g, hdc: mem, sx: float64(w) / float64(menuWidth), sy: float64(h) / float64(menuHeightFor(atelierPopupRows)), fontCache: map[int32]uintptr{}, brushCache: map[uint32]uintptr{}, format: format}
	gdipClear.Call(g, uintptr(cBg))
	p.surface(0, 0, menuWidth, menuHeightFor(atelierPopupRows), 12, surfacePalette{0xff222a25, atelierBase, 0xff414a40})
	p.symbolState("settings", 17, 10, 18, "accent")
	p.text(43, 5, 184, 28, menuTitle(), 15, 600, cWhite)
	p.rawText(235, 7, 34, 24, "v"+versionShort, 10, 400, cMuted)
	p.divider(14, 34, menuWidth-28)
	layout := menuLayout(atelierPopupRows)
	// Group read-only status rows into one quiet surface, distinct from actions.
	for i, row := range atelierPopupRows {
		if row.id == 202 && i+1 < len(layout) && atelierPopupRows[i+1].id == 203 {
			p.round(10, layout[i].T, menuWidth-20, layout[i+1].B-layout[i].T, 9, 0xff1a211e)
		}
	}
	for i, b := range layout {
		row := atelierPopupRows[i]
		y := b.T
		rh := b.B - b.T
		if row.separator {
			p.divider(14, y+rh/2, menuWidth-28)
			continue
		}
		if row.id == atelierPopupSelection && !row.disabled {
			fill := col(45, 55, 45)
			if row.id == atelierPopupPressed {
				fill = col(60, 70, 56)
			}
			p.round(b.L, y+1, b.R-b.L, rh-2, 8, fill)
		}
		fg := cWhite
		if row.disabled {
			fg = cMuted
		}
		if row.id == 104 {
			fg = col(209, 179, 166)
		}
		p.symbol(row.icon, 18, y+(rh-18)/2, 18, !row.disabled)
		tw := menuWidth - 54
		if row.hasToggle() {
			tw = menuWidth - 98
			p.menuToggle(menuWidth-50, y+(rh-17)/2, row.checked)
		}
		weight := int32(400)
		if row.disabled {
			weight = 400
		}
		p.fittedText(43, y, tw, rh, tr(row.label), 13, 11, weight, fg)
	}
	for _, f := range p.fontCache {
		gdipDeleteFont.Call(f)
	}
	for _, b := range p.brushCache {
		gdipDeleteBrush.Call(b)
	}
	gdipFmtDelete.Call(format)
	gdipDeleteG.Call(g)
	pBitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), mem, 0, 0, 0x00CC0020)
}
func (p *gfx) menuToggle(x, y int32, on bool) {
	fill := cSwitchOff
	cx := x + 9
	if on {
		fill = cGreen
		cx = x + 25
	}
	p.round(x, y, 34, 17, 8, fill)
	p.circle(cx, y+8, 6, cWhite)
}
