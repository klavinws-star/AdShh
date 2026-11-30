package main

// AdShh 2.0 Atelier: native GDI+ rendering. Controls, paths and text are drawn at
// physical display resolution; no stretched mockup bitmaps or web runtime.
import (
	"fmt"
	"math"
	"syscall"
	"time"
	"unsafe"
)

type rectF struct{ X, Y, W, H float32 }
type pointI struct{ X, Y int32 }

type logFont struct {
	Height, Width, Escapement, Orientation, Weight       int32
	Italic, Underline, StrikeOut, CharSet                uint8
	OutPrecision, ClipPrecision, Quality, PitchAndFamily uint8
	FaceName                                             [32]uint16
}

var (
	gdip                    = systemDLL("gdiplus.dll")
	gdipStart               = gdip.NewProc("GdiplusStartup")
	gdipStop                = gdip.NewProc("GdiplusShutdown")
	gdipFromHDC             = gdip.NewProc("GdipCreateFromHDC")
	gdipDeleteG             = gdip.NewProc("GdipDeleteGraphics")
	gdipClear               = gdip.NewProc("GdipGraphicsClear")
	gdipSmoothing           = gdip.NewProc("GdipSetSmoothingMode")
	gdipTextHint            = gdip.NewProc("GdipSetTextRenderingHint")
	gdipSolid               = gdip.NewProc("GdipCreateSolidFill")
	gdipDeleteBrush         = gdip.NewProc("GdipDeleteBrush")
	gdipFillRect            = gdip.NewProc("GdipFillRectangleI")
	gdipFillEllipse         = gdip.NewProc("GdipFillEllipseI")
	gdipCreatePath          = gdip.NewProc("GdipCreatePath")
	gdipDeletePath          = gdip.NewProc("GdipDeletePath")
	gdipPathLine            = gdip.NewProc("GdipAddPathLineI")
	gdipPathBezier          = gdip.NewProc("GdipAddPathBezierI")
	gdipPathClose           = gdip.NewProc("GdipClosePathFigure")
	gdipFillPath            = gdip.NewProc("GdipFillPath")
	gdipLineBrush           = gdip.NewProc("GdipCreateLineBrushI")
	gdipFillPolygon         = gdip.NewProc("GdipFillPolygonI")
	gdipFontFromLog         = gdip.NewProc("GdipCreateFontFromLogfontW")
	gdipDeleteFont          = gdip.NewProc("GdipDeleteFont")
	gdipDrawString          = gdip.NewProc("GdipDrawString")
	gdipMeasureString       = gdip.NewProc("GdipMeasureString")
	gdipFmt                 = gdip.NewProc("GdipCreateStringFormat")
	gdipFmtDelete           = gdip.NewProc("GdipDeleteStringFormat")
	gdipFmtVAlign           = gdip.NewProc("GdipSetStringFormatLineAlign")
	gdipFmtHAlign           = gdip.NewProc("GdipSetStringFormatAlign")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pDrawIcon               = user32.NewProc("DrawIconEx")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
)

// Native Alpha RGB uses 0xAARRGGBB (unlike GDI COLORREF).
func col(r, g, b uint32) uint32 { return 0xff000000 | r<<16 | g<<8 | b }

var (
	cBg         = atelierBase
	cHero       = col(34, 40, 35)
	cCard       = col(26, 32, 29)
	cAuto       = col(37, 43, 40)
	cBorder     = col(60, 66, 60)
	cBorderSoft = col(44, 53, 47)
	cWhite      = atelierInk
	cMuted      = atelierSecondary
	cDim        = col(133, 139, 133)
	cGreen      = col(158, 171, 140)
	cMint       = cGreen
	cPill       = col(86, 99, 78)
	cIconBg     = col(37, 43, 40)
	cSwitchOff  = col(55, 60, 57)
)

type gfx struct {
	g, hdc     uintptr
	sx, sy     float64
	fontCache  map[int32]uintptr
	brushCache map[uint32]uintptr
	format     uintptr
}

func (p *gfx) X(x int32) int32 { return int32(math.Round(float64(x) * p.sx)) }
func (p *gfx) Y(y int32) int32 { return int32(math.Round(float64(y) * p.sy)) }
func (p *gfx) rect(x, y, w, h int32, color uint32) {
	gdipFillRect.Call(p.g, p.brush(color), uintptr(p.X(x)), uintptr(p.Y(y)), uintptr(p.X(w)), uintptr(p.Y(h)))
}
func (p *gfx) brush(color uint32) uintptr {
	if b := p.brushCache[color]; b != 0 {
		return b
	}
	var b uintptr
	if status, _, _ := gdipSolid.Call(uintptr(color), uintptr(unsafe.Pointer(&b))); status != 0 {
		return 0
	}
	p.brushCache[color] = b
	return b
}

// A rounded rectangle is a genuine antialiased Bezier path, not a bitmap.
func (p *gfx) round(x, y, w, h, r int32, color uint32) {
	p.roundBrush(x, y, w, h, r, p.brush(color))
}
func (p *gfx) roundBrush(x, y, w, h, r int32, brush uintptr) {
	if w <= 0 || h <= 0 || brush == 0 {
		return
	}
	v := newVectorPath(float32(x)*float32(p.sx), float32(y)*float32(p.sy), float32(p.sx), float32(p.sy))
	defer v.close()
	v.rounded(0, 0, float32(w), float32(h), float32(r))
	v.fill(p, brush)
}

// Low contrast matte depth; a solid fallback is available on all Windows targets.
func (p *gfx) surface(x, y, w, h, r int32, palette surfacePalette) {
	p.round(x, y, w, h, r, palette.edge)
	p.gradientRound(x+1, y+1, w-2, h-2, r-1, palette.top, palette.bottom)
}
func (p *gfx) gradientRound(x, y, w, h, r int32, top, bottom uint32) {
	a, b := pointI{p.X(x), p.Y(y)}, pointI{p.X(x), p.Y(y + h)}
	var brush uintptr
	ret, _, _ := gdipLineBrush.Call(uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b)), uintptr(top), uintptr(bottom), 0, uintptr(unsafe.Pointer(&brush)))
	if ret != 0 || brush == 0 {
		p.round(x, y, w, h, r, bottom)
		return
	}
	defer gdipDeleteBrush.Call(brush)
	p.roundBrush(x, y, w, h, r, brush)
}
func (p *gfx) borderedRound(x, y, w, h, r int32, fill, border uint32) {
	p.round(x, y, w, h, r, border)
	p.round(x+1, y+1, w-2, h-2, r-1, fill)
}
func (p *gfx) circle(cx, cy, r int32, color uint32) {
	gdipFillEllipse.Call(p.g, p.brush(color), uintptr(p.X(cx-r)), uintptr(p.Y(cy-r)), uintptr(p.X(r*2)), uintptr(p.Y(r*2)))
}
func (p *gfx) polygon(pts []pointI, color uint32) {
	pp := make([]pointI, len(pts))
	for i, v := range pts {
		pp[i] = pointI{p.X(v.X), p.Y(v.Y)}
	}
	if len(pp) >= 3 {
		gdipFillPolygon.Call(p.g, p.brush(color), uintptr(unsafe.Pointer(&pp[0])), uintptr(len(pp)), 0)
	}
}
func (p *gfx) font(sz, weight int32) uintptr {
	key := sz*1000 + weight
	if f := p.fontCache[key]; f != 0 {
		return f
	}
	var lf logFont
	lf.Height = -p.Y(sz)
	lf.Weight = weight
	lf.CharSet = 1
	lf.Quality = 5 // CLEARTYPE_QUALITY where the API permits it
	copy(lf.FaceName[:], syscall.StringToUTF16("Segoe UI"))
	var f uintptr
	if r, _, _ := gdipFontFromLog.Call(p.hdc, uintptr(unsafe.Pointer(&lf)), uintptr(unsafe.Pointer(&f))); r != 0 {
		return 0
	}
	p.fontCache[key] = f
	return f
}
func (p *gfx) text(x, y, w, h int32, s string, sz, weight int32, color uint32) {
	s = tr(s)
	p.rawText(x, y, w, h, s, sz, weight, color)
}
func (p *gfx) rawText(x, y, w, h int32, s string, sz, weight int32, color uint32) {
	if s == "" {
		return
	}
	f := p.font(sz, weight)
	if f == 0 {
		return
	}
	// The rectangle goes by pointer, so Windows receives proper float coordinates.
	rr := rectF{float32(p.X(x)), float32(p.Y(y)), float32(p.X(w)), float32(p.Y(h))}
	gdipDrawString.Call(p.g, uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0), f, uintptr(unsafe.Pointer(&rr)), p.format, p.brush(color))
}

// Measure the actual selected native font instead of guessing from rune count.
func (p *gfx) fittedText(x, y, w, h int32, s string, preferred, minimum, weight int32, color uint32) {
	if s == "" {
		return
	}
	raw := utf16(s)
	size := fitTypeSize(preferred, minimum, float32(p.X(w)), func(n int32) float32 {
		f := p.font(n, weight)
		if f == 0 {
			return -1
		}
		rr := rectF{0, 0, 16384, 1024}
		var measured rectF
		ret, _, _ := gdipMeasureString.Call(p.g, uintptr(unsafe.Pointer(raw)), ^uintptr(0), f, uintptr(unsafe.Pointer(&rr)), p.format, uintptr(unsafe.Pointer(&measured)), 0, 0)
		if ret != 0 {
			return -1
		}
		return measured.W
	})
	p.rawText(x, y, w, h, s, size, weight, color)
}
func (p *gfx) divider(x, y, w int32) { p.rect(x, y, w, 1, cBorderSoft) }
func (p *gfx) toggle(x, y int32, on bool) {
	base := cSwitchOff
	if on {
		base = cGreen
	}
	p.round(x, y, 60, 34, 17, base)
	cx := x + 17
	if on {
		cx = x + 43
	}
	p.circle(cx, y+17, 13, cWhite)
}
func (p *gfx) winLogo(x, y int32, color uint32) {
	p.rect(x, y, 9, 9, color)
	p.rect(x+12, y, 9, 9, color)
	p.rect(x, y+12, 9, 9, color)
	p.rect(x+12, y+12, 9, 9, color)
}
func (p *gfx) iconPill(x, y int32, which string) {
	p.borderedRound(x, y, 43, 43, 12, cIconBg, cBorderSoft)
	switch which {
	case "muted":
		// Crisp mute glyph (speaker + slash), drawn on pixel grid.
		p.polygon([]pointI{{x + 12, y + 18}, {x + 17, y + 18}, {x + 23, y + 13}, {x + 23, y + 30}, {x + 17, y + 25}, {x + 12, y + 25}}, cWhite)
		p.polygon([]pointI{{x + 13, y + 31}, {x + 30, y + 12}, {x + 32, y + 14}, {x + 15, y + 33}}, cGreen)
	case "clock":
		p.circle(x+22, y+21, 12, cMuted)
		p.circle(x+22, y+21, 9, cIconBg)
		p.round(x+21, y+14, 2, 9, 1, cWhite)
		p.polygon([]pointI{{x + 22, y + 21}, {x + 29, y + 26}, {x + 27, y + 28}, {x + 20, y + 22}}, cWhite)
	case "win":
		p.winLogo(x+11, y+11, cWhite)
	}
}
func (p *gfx) heroLogo(x, y int32) {
	// Neutral audio mark; no Spotify trademark artwork or assets.
	p.circle(x+25, y+25, 24, cGreen)
	p.round(x+17, y+17, 4, 16, 2, cBg)
	p.round(x+23, y+13, 4, 24, 2, cBg)
	p.round(x+29, y+19, 4, 13, 2, cBg)
}
func (p *gfx) dashboard() {
	gdipClear.Call(p.g, uintptr(cBg))
	// DWM owns the outer border and clipping: no second painted outline.
	p.drawMascot(lastMascotFrame)
	p.symbol("brand", 20, 16, 22, true)
	p.text(49, 12, 100, 28, "AdShh", 19, 600, cWhite)
	p.text(117, 14, 45, 25, "v"+versionShort, 11, 400, cMuted)
	menuFill := uint32(0xE018201C)
	if hoverAction == "menu" {
		menuFill = cAuto
	}
	if pointer.action == "menu" {
		menuFill = 0xff394238
	}
	p.borderedRound(menuRegion.x, menuRegion.y, menuRegion.w, menuRegion.h, 10, menuFill, 0xff455047)
	p.symbol("more", 308, 20, 20, true)
	p.fittedText(24, 66, 147, 23, tr("Тишина"), 16, 13, 400, cWhite)
	p.fittedText(24, 89, 147, 20, tr("вместо рекламы"), 14, 12, 400, cWhite)
	for i, h := range []int32{6, 12, 18, 11, 5} {
		p.round(26+int32(i)*5, 127-h/2, 2, h, 1, cGreen)
	}
	app.mu.Lock()
	status, enabled, muted, found := app.status, app.cfg.Enabled, app.muted, app.spotifyFound
	count, quiet := app.cfg.Count, app.cfg.QuietSeconds
	app.mu.Unlock()
	m := currentMedia()
	if !m.fresh() {
		m = mediaSnapshot{}
	}
	motion := panelMotionState.sample(enabled, m.Art, time.Now())
	label, tone := protectionVisual(enabled, found, muted, status)
	protection := protectionSurface(tone, hoverAction == "protection")
	if pointer.action == "protection" {
		protection.top = protection.bottom
	}
	p.surface(protectionRegion.x, protectionRegion.y, protectionRegion.w, protectionRegion.h, 19, protection)
	if enabled {
		p.symbolState("power", 34, 170, 24, "accent")
	} else {
		p.symbol("power", 34, 170, 24, false)
	}
	p.fittedText(66, 163, 196, 21, tr(label), 14, 12, 600, cWhite)
	p.fittedText(66, 184, 196, 17, tr(protectionCaption(tone, status)), 11, 10, 400, cMuted)
	p.smallToggle(274, 170, motion.toggle)
	stats := statSurface
	p.surface(panelInset, 222, 151, 52, 13, stats)
	p.surface(181, 222, 151, 52, 13, stats)
	p.symbol("mute", 33, 238, 20, true)
	p.symbol("clock", 194, 238, 20, true)
	p.fittedText(60, 229, 100, 21, groupedStat(count), 16, 12, 600, cWhite)
	p.text(60, 251, 100, 15, tr("рекл. блоков"), 11, 400, cMuted)
	p.fittedText(221, 229, 100, 21, timeLabel(quiet), 15, 12, 600, cWhite)
	p.text(221, 251, 100, 15, tr("время тишины"), 11, 400, cMuted)
	p.surface(panelInset, playerY, contentW, playerH, 16, playerSurface)
	p.cover(m, 34, 302, 56)
	if motion.shade > 0 && coverArt.image != 0 {
		p.round(34, 302, 56, 56, 8, uint32(motion.shade)<<24|cIconBg&0xffffff)
	}
	title, artist := singleLineMetadata(m.Title), singleLineMetadata(m.Artist)
	if title == "" {
		p.fittedText(102, 310, 216, 22, tr("Нет активного трека"), 15, 12, 600, cWhite)
		p.text(102, 334, 216, 18, tr("Откройте Spotify"), 12, 400, cMuted)
	} else {
		stateColor := cMuted
		if m.Status == "Playing" {
			stateColor = cGreen
		}
		caption := tr(trackStateLabel(m.Status))
		if state := saveTrackState(m); state != "" {
			caption = tr(state)
		}
		p.fittedText(102, 301, 180, 14, caption, 11, 10, 400, stateColor)
		p.fittedText(102, 318, 180, 20, title, 15, 12, 600, cWhite)
		p.fittedText(102, 340, 180, 15, artist, 12, 11, 400, cMuted)
	}
	p.drawLike(m)
	position := panelTimeline.position(m, time.Now())
	seekFraction := float64(0)
	if m.Duration > 0 {
		seekFraction = position / m.Duration
	}
	if f, ok := pointer.preview("seek"); ok && m.can("seek") {
		seekFraction = f
		position = f * m.Duration
	}
	p.slider(seekBar.x, seekBar.y, seekBar.w, seekFraction, m.can("seek"))
	p.text(34, 374, 66, 14, mediaTime(position, m.Duration > 0), 11, 400, cMuted)
	if caption := seekCaption(m); caption != "" && pointer.action != "seek" {
		gdipFmtHAlign.Call(p.format, 1)
		p.fittedText(100, 374, 152, 14, tr(caption), 11, 10, 400, cMuted)
		gdipFmtHAlign.Call(p.format, 0)
	}
	gdipFmtHAlign.Call(p.format, 2)
	p.text(257, 374, 61, 14, mediaTime(m.Duration, m.Duration > 0), 11, 400, cMuted)
	gdipFmtHAlign.Call(p.format, 0)
	shuffleState := "disabled"
	if m.can("shuffle") {
		shuffleState = "normal"
		if m.Shuffled {
			shuffleState = "accent"
		}
	}
	repeatState := "disabled"
	if m.can("repeat") {
		repeatState = "normal"
		if m.RepeatMode != 0 {
			repeatState = "accent"
		}
	}
	for _, r := range atelierRegions {
		if (r.name == hoverAction || r.name == pointer.action) && r.name != "play" && m.can(r.name) && r.name != "seek" {
			fill := cAuto
			if r.name == pointer.action {
				fill = 0xff3a4437
			}
			p.round(r.x+2, r.y+2, r.w-4, r.h-4, 12, fill)
		}
	}
	p.symbolState("shuffle", playerCenter("shuffle")-10, playerCY-10, 20, shuffleState)
	p.symbol("previous", playerCenter("previous")-11, playerCY-11, 22, m.can("previous"))
	fill := cSwitchOff
	if m.can("play") {
		fill = cGreen
		if hoverAction == "play" {
			fill = col(177, 186, 154)
		}
		if pointer.action == "play" {
			fill = col(138, 150, 120)
		}
	}
	p.gradientRound(playerCenter("play")-19, playerCY-19, 38, 38, 19, fill, fill-0x00090a08)
	playIcon := "play"
	if m.Status == "Playing" {
		playIcon = "pause"
	}
	if m.can("play") {
		p.symbolState(playIcon, playerCenter("play")-12, playerCY-12, 24, "dark")
	} else {
		p.symbol(playIcon, playerCenter("play")-12, playerCY-12, 24, false)
	}
	p.symbol("next", playerCenter("next")-11, playerCY-11, 22, m.can("next"))
	p.symbolState("repeat", playerCenter("repeat")-10, playerCY-10, 20, repeatState)
	if repeatOne(m) {
		p.round(playerCenter("repeat")+5, playerCY-13, 10, 11, 3, cCard)
		p.rawText(playerCenter("repeat")+6, playerCY-13, 9, 11, "1", 9, 600, cGreen)
	}
	if m.Shuffled && m.can("shuffle") {
		p.circle(playerCenter("shuffle"), playerCY+14, 2, cGreen)
	}
	if m.RepeatMode != 0 && m.can("repeat") {
		p.circle(playerCenter("repeat"), playerCY+14, 2, cGreen)
	}
	v, ok := volumeState()
	if f, drag := pointer.preview("volume"); drag && ok {
		v = f
	}
	icon := volumeIcon(v)
	if externalMuteFlag.Load() {
		icon = "mute"
	}
	p.symbol(icon, 28, footerY+4, 20, ok)
	p.slider(volumeBar.x, volumeBar.y, volumeBar.w, v, ok)
	p.fittedText(207, footerY, 30, 28, volumePercent(v, ok), 11, 10, 400, cMuted)
	deviceFill := cCard
	if hoverAction == "device" {
		deviceFill = cAuto
	}
	if pointer.action == "device" {
		deviceFill = 0xff394238
	}
	p.surface(deviceRegion.x, deviceRegion.y, deviceRegion.w, deviceRegion.h, 13, surfacePalette{deviceFill, 0xff202723, cBorderSoft})
	p.symbol("device", 253, footerY+5, 18, true)
	p.text(276, footerY, 48, 28, tr("Звук"), 12, 400, cWhite)
	for _, r := range atelierRegions {
		if r.name == keyboardFocus {
			p.round(r.x+2, r.y+r.h-3, r.w-4, 2, 1, cGreen)
		}
	}
}
func mediaTime(v float64, ok bool) string {
	if !ok || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1e9 {
		return "—"
	}
	n := int(v)
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}
func (p *gfx) slider(x, y, w int32, f float64, enabled bool) {
	n := sliderLength(w, f)
	p.round(x, y, w, 3, 2, cSwitchOff)
	if n > 0 {
		color := cGreen
		if !enabled {
			color = cDim
		}
		p.round(x, y, n, 3, 2, color)
	}
	if enabled || n > 0 {
		color := cWhite
		if !enabled {
			color = cDim
		}
		radius := int32(4)
		if enabled && ((y == seekBar.y && hoverAction == "seek") || (y == volumeBar.y && hoverAction == "volume")) {
			radius = 5
		}
		if enabled && ((y == seekBar.y && pointer.action == "seek") || (y == volumeBar.y && pointer.action == "volume")) {
			radius = 6
		}
		p.circle(x+n, y+1, radius, color)
	}
}
func (p *gfx) smallToggle(x, y int32, fraction float64) {
	fill := mixARGB(cSwitchOff, cGreen, fraction)
	cx := x + 12 + int32(math.Round(22*fraction))
	p.round(x, y, 46, 24, 12, fill)
	p.circle(cx, y+12, 9, cWhite)
}
func timeLabel(seconds uint64) string {
	if seconds < 60 {
		return fmt.Sprintf(tr("%d сек"), seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf(tr("%d мин"), seconds/60)
	}
	if seconds < 86400 {
		return fmt.Sprintf(tr("%d ч %d мин"), seconds/3600, (seconds%3600)/60)
	}
	return fmt.Sprintf(tr("%d д %d ч"), seconds/86400, (seconds%86400)/3600)
}
func startGraphics() (uintptr, error) {
	type input struct {
		Version                  uint32
		Callback                 uintptr
		SuppressBackgroundThread uint32
		SuppressExternalCodecs   uint32
	}
	in := input{Version: 1}
	var token uintptr
	r, _, _ := gdipStart.Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&in)), 0)
	if r != 0 || token == 0 {
		return 0, fmt.Errorf("GDI+ init: %d", r)
	}
	return token, nil
}
func paintDashboard(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var cr rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	w, h := cr.R-cr.L, cr.B-cr.T
	if w <= 0 || h <= 0 {
		return
	}
	mem := dashboardBufferFor(dc, w, h)
	if mem == 0 {
		return
	}
	var g uintptr
	if res, _, _ := gdipFromHDC.Call(mem, uintptr(unsafe.Pointer(&g))); res != 0 || g == 0 {
		return
	}
	gdipSmoothing.Call(g, 5)      // AntiAlias8x8
	pixelOffset.Call(g, 4)        // half-pixel alignment
	compositingQuality.Call(g, 2) // high quality
	gdipTextHint.Call(g, 4)       // AntiAliasGridFit (no ClearType color fringes)
	var format uintptr
	gdipFmt.Call(0x1000, 0, uintptr(unsafe.Pointer(&format))) // NoWrap
	if format == 0 {
		gdipDeleteG.Call(g)
		return
	}
	gdipFmtVAlign.Call(format, 1) // centered within logical text box
	gdipFmtHAlign.Call(format, 0)
	gdip.NewProc("GdipSetStringFormatTrimming").Call(format, 3)
	interpolation.Call(g, 7)
	p := &gfx{g: g, hdc: mem, sx: float64(w) / baseW, sy: float64(h) / baseH, fontCache: map[int32]uintptr{}, brushCache: map[uint32]uintptr{}, format: format}
	p.dashboard()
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

var keyboardFocus string
var hoverAction string
var trackingMouse bool
var pointer panelPointer

func panelCoordinates(hwnd, l uintptr) (int32, int32) {
	var r rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if r.R <= 0 || r.B <= 0 {
		return -1, -1
	}
	return int32(int16(l)) * baseW / r.R, int32(int16(l>>16)) * baseH / r.B
}
func cancelPanelPointer(hwnd uintptr) {
	pointer.cancel()
	if capture, _, _ := user32.NewProc("GetCapture").Call(); capture == hwnd {
		user32.NewProc("ReleaseCapture").Call()
	}
	repaint()
}

type mouseTrack struct {
	Size, Flags uint32
	Hwnd        uintptr
	HoverTime   uint32
}

func trackDashboardMouse(hwnd, l uintptr) {
	var r rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if r.R <= 0 || r.B <= 0 {
		return
	}
	x, y := panelCoordinates(hwnd, l)
	action := atelierHit(x, y)
	if pointer.action == "seek" || pointer.action == "volume" {
		pointer.move(x)
		repaint()
	}
	if action != hoverAction {
		hoverAction = action
		repaint()
	}
	if !trackingMouse {
		m := mouseTrack{Size: uint32(unsafe.Sizeof(mouseTrack{})), Flags: 2, Hwnd: hwnd}
		ok, _, _ := user32.NewProc("TrackMouseEvent").Call(uintptr(unsafe.Pointer(&m)))
		trackingMouse = ok != 0
	}
}

func keyDown(key uintptr) bool {
	v, _, _ := user32.NewProc("GetKeyState").Call(key)
	return v&0x8000 != 0
}
func activateAtelier(action string, f float64) {
	switch action {
	case "menu":
		popupMenu()
	case "protection":
		toggleEnabled()
	case "like":
		requestSaveTrack()
	case "seek":
		requestMedia(action, f)
	case "volume":
		requestVolume(f)
		repaint()
	case "device":
		shell32.NewProc("ShellExecuteW").Call(app.hwnd, 0, uintptr(unsafe.Pointer(utf16("ms-settings:sound"))), 0, 0, SW_SHOWNORMAL)
	case "previous", "next", "play", "shuffle", "repeat":
		requestMedia(action, 0)
	}
}

// Win32 UI thread only. Reuse the bitmap until dimensions change; release on hide.
var dashboardBuffer struct {
	dc, bmp, old uintptr
	w, h         int32
}

func releaseDashboardBuffer() {
	b := &dashboardBuffer
	if b.dc != 0 {
		if b.old != 0 {
			pSelectObject.Call(b.dc, b.old)
		}
		if b.bmp != 0 {
			pDeleteObject.Call(b.bmp)
		}
		pDeleteDC.Call(b.dc)
	}
	*b = struct {
		dc, bmp, old uintptr
		w, h         int32
	}{}
}
func dashboardBufferFor(dc uintptr, w, h int32) uintptr {
	b := &dashboardBuffer
	if b.dc != 0 && b.w == w && b.h == h {
		return b.dc
	}
	releaseDashboardBuffer()
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	if mem == 0 {
		return 0
	}
	bmp, _, _ := pCreateCompatibleBitmap.Call(dc, uintptr(w), uintptr(h))
	if bmp == 0 {
		pDeleteDC.Call(mem)
		return 0
	}
	old, _, _ := pSelectObject.Call(mem, bmp)
	if old == 0 || old == ^uintptr(0) {
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
		return 0
	}
	b.dc, b.bmp, b.old, b.w, b.h = mem, bmp, old, w, h
	return mem
}
