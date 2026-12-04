package main

import (
	"fmt"
	"unsafe"
)

const mfOwnerDraw = 0x100

var activeMenuRows map[uint16]atelierMenuRow
var activeMenuDPI uintptr = 96

type menuMeasure struct {
	CtlType, CtlID, ItemID, ItemWidth, ItemHeight uint32
	ItemData                                      uintptr
}
type menuDraw struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	Hwnd, HDC                                     uintptr
	Bounds                                        rect
	ItemData                                      uintptr
}
type atelierMenuInfo struct {
	Size, Mask, Style, MaxHeight uint32
	Background                   uintptr
	HelpID                       uint32
	Data                         uintptr
}

func menuDPI(pt point) uintptr {
	a := box{pt.X, pt.Y, pt.X + 1, pt.Y + 1}
	mon, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&a)), 2)
	proc := systemDLL("shcore.dll").NewProc("GetDpiForMonitor")
	var x, y uint32
	if proc.Find() == nil {
		hr, _, _ := proc.Call(mon, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)))
		if int32(hr) >= 0 && x > 0 {
			return uintptr(x)
		}
	}
	return 96
}
func measureAtelierMenu(l uintptr) bool {
	if l == 0 {
		return false
	}
	m := (*menuMeasure)(unsafe.Pointer(l))
	row, ok := activeMenuRows[uint16(m.ItemID)]
	if m.CtlType != 1 || !ok {
		return false
	}
	m.ItemWidth = uint32(menuScale(300, activeMenuDPI))
	h := int32(31)
	if row.separator {
		h = 9
	}
	m.ItemHeight = uint32(menuScale(h, activeMenuDPI))
	return true
}
func drawAtelierMenu(l uintptr) bool {
	if l == 0 {
		return false
	}
	d := (*menuDraw)(unsafe.Pointer(l))
	row, ok := activeMenuRows[uint16(d.ItemID)]
	if d.CtlType != 1 || !ok || d.HDC == 0 {
		return false
	}
	var g uintptr
	if res, _, _ := gdipFromHDC.Call(d.HDC, uintptr(unsafe.Pointer(&g))); res != 0 || g == 0 {
		return false
	}
	defer gdipDeleteG.Call(g)
	gdipSmoothing.Call(g, 5)
	pixelOffset.Call(g, 4)
	compositingQuality.Call(g, 2)
	gdipTextHint.Call(g, 4)
	interpolation.Call(g, 7)
	var format uintptr
	gdipFmt.Call(0x1000, 0, uintptr(unsafe.Pointer(&format)))
	if format == 0 {
		return false
	}
	defer gdipFmtDelete.Call(format)
	gdipFmtVAlign.Call(format, 1)
	gdipFmtHAlign.Call(format, 0)
	gdip.NewProc("GdipSetStringFormatTrimming").Call(format, 3)
	p := &gfx{g: g, hdc: d.HDC, sx: 1, sy: 1, fontCache: map[int32]uintptr{}, brushCache: map[uint32]uintptr{}, format: format}
	defer func() {
		for _, f := range p.fontCache {
			gdipDeleteFont.Call(f)
		}
		for _, b := range p.brushCache {
			gdipDeleteBrush.Call(b)
		}
	}()
	s := func(n int32) int32 { return menuScale(n, activeMenuDPI) }
	x, y := d.Bounds.L, d.Bounds.T
	w, h := d.Bounds.R-x, d.Bounds.B-y
	p.rect(x, y, w, h, cBg)
	if row.separator {
		p.rect(x+s(12), y+h/2, w-s(24), s(1), cBorder)
		return true
	}
	selected := d.ItemState&1 != 0 && !row.disabled
	if selected {
		p.round(x+s(3), y+s(2), w-s(6), h-s(4), s(7), col(47, 55, 45))
	}
	fg := cWhite
	if row.disabled {
		fg = cMuted
	}
	if row.checked {
		p.symbolState("check", x+s(10), y+(h-s(15))/2, s(15), "accent")
	}
	p.symbol(row.icon, x+s(33), y+(h-s(17))/2, s(17), !row.disabled)
	p.rawText(x+s(60), y, w-s(69), h, row.label, s(13), 400, fg)
	return true
}
func nativePopupMenu() {
	if popupMenuActive {
		return
	}
	popupMenuActive = true
	defer func() { popupMenuActive = false }()
	h, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if h == 0 {
		return
	}
	bg, _, _ := gdi32.NewProc("CreateSolidBrush").Call(0x00161511)
	defer func() {
		user32.NewProc("DestroyMenu").Call(h)
		if bg != 0 {
			pDeleteObject.Call(bg)
		}
		activeMenuRows = nil
	}()
	mi := atelierMenuInfo{Mask: 2, Background: bg}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if bg != 0 {
		user32.NewProc("SetMenuInfo").Call(h, uintptr(unsafe.Pointer(&mi)))
	}
	app.mu.Lock()
	enabled, status, count, compat, cue, mascot, autoUpdate := app.cfg.Enabled, app.status, app.cfg.Count, app.cfg.Compatibility, !app.cfg.AdCueOff, !app.cfg.MascotOff, app.cfg.AutoUpdateCheck
	app.mu.Unlock()
	rows := atelierMenuRows(enabled, regAutoIsOn(), compat, status, fmt.Sprintf(tr("Рекламных блоков: %d"), count), cue, mascot, autoUpdate)
	rows = editionRows(rows, liteEdition)
	activeMenuRows = map[uint16]atelierMenuRow{}
	var pt point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	activeMenuDPI = menuDPI(pt)
	appendItem := user32.NewProc("AppendMenuW")
	for _, row := range rows {
		row.label = tr(row.label)
		activeMenuRows[row.id] = row
		flags := uintptr(mfOwnerDraw)
		if row.disabled {
			flags |= MF_GRAYED
		}
		appendItem.Call(h, flags, uintptr(row.id), uintptr(row.id))
	}
	user32.NewProc("SetForegroundWindow").Call(app.hwnd)
	// RETURNCMD avoids destruction of owner during the modal menu loop.
	id, _, _ := user32.NewProc("TrackPopupMenu").Call(h, TPM_RIGHTBUTTON|TPM_BOTTOMALIGN|0x100|0x8, uintptr(pt.X), uintptr(pt.Y), 0, app.hwnd, 0)
	user32.NewProc("PostMessageW").Call(app.hwnd, 0, 0, 0)
	if row, ok := activeMenuRows[uint16(id)]; ok && !row.disabled {
		onCommand(uint16(id))
	}
}
