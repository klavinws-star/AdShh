package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"runtime"
	"sync/atomic"
	"unsafe"
)

//go:embed assets/atelier/hero.png assets/atelier/icons/*.png assets/atelier/approved-idle-*.png
var atelierAssets embed.FS
var imageLoad = gdip.NewProc("GdipLoadImageFromStream")
var imageDraw = gdip.NewProc("GdipDrawImageRectI")
var imageDispose = gdip.NewProc("GdipDisposeImage")
var imageStream = systemDLL("shlwapi.dll").NewProc("SHCreateMemStream")
var interpolation = gdip.NewProc("GdipSetInterpolationMode")
var pixelOffset = gdip.NewProc("GdipSetPixelOffsetMode")
var compositingQuality = gdip.NewProc("GdipSetCompositingQuality")

type artImage struct{ image, stream uintptr }

func loadArt(b []byte) artImage {
	if len(b) == 0 || len(b) > 2<<20 {
		return artImage{}
	}
	c, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || c.Width < 1 || c.Height < 1 || c.Width > 2048 || c.Height > 2048 {
		return artImage{}
	}
	s, _, _ := imageStream.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	runtime.KeepAlive(b)
	if s == 0 {
		return artImage{}
	}
	var im uintptr
	if r, _, _ := imageLoad.Call(s, uintptr(unsafe.Pointer(&im))); r != 0 || im == 0 {
		release(s)
		return artImage{}
	}
	return artImage{im, s}
}
func (a artImage) close() {
	if a.image != 0 {
		imageDispose.Call(a.image)
	}
	release(a.stream)
}

var heroArt artImage
var icons = map[string]artImage{}
var coverArt artImage
var coverKey string
var coverRenderState atomic.Value

func initAtelierArt() {
	b, _ := atelierAssets.ReadFile("assets/atelier/hero.png")
	heroArt = loadArt(b)

}
func closeAtelierArt() {
	releaseMascotArt()
	heroArt.close()
	coverArt.close()
	for _, a := range icons {
		a.close()
	}
}
func (p *gfx) art(a artImage, x, y, w, h int32) {
	if a.image != 0 {
		imageDraw.Call(p.g, a.image, uintptr(p.X(x)), uintptr(p.Y(y)), uintptr(p.X(w)), uintptr(p.Y(h)))
	}
}

// The atlas has pre-antialiased, exact physical pixel sizes for common DPI values.
// Load only icons used in the current window and bound the GDI+ image cache.
func (p *gfx) symbolState(name string, x, y, w int32, state string) {
	if p.vectorSymbol(name, x, y, w, state) {
		return
	}
	key := iconAssetPath(name, state, int(p.X(w)))
	a, ok := icons[key]
	if !ok {
		if len(icons) >= 192 {
			for _, old := range icons {
				old.close()
			}
			clear(icons)
		}
		b, _ := atelierAssets.ReadFile(key)
		a = loadArt(b)
		icons[key] = a
	}
	p.art(a, x, y, w, w)
}
func (p *gfx) symbol(name string, x, y, w int32, enabled bool) {
	state := "normal"
	if !enabled {
		state = "disabled"
	}
	p.symbolState(name, x, y, w, state)
}
func (p *gfx) cover(m mediaSnapshot, x, y, w int32) {
	key := m.Art
	if key != coverKey {
		coverArt.close()
		coverArt = artImage{}
		coverKey = key
		coverRenderState.Store("no-image")
		if src, state := decodeCover(key); state == "ready" {
			var buf bytes.Buffer
			if png.Encode(&buf, roundedCover(src, 132, 18)) == nil {
				coverArt = loadArt(buf.Bytes())
				if coverArt.image != 0 {
					coverRenderState.Store("loaded")
				} else {
					coverRenderState.Store("gdi-load-error")
				}
			}
		}
	}
	p.round(x, y, w, w, 6, cIconBg)
	if coverArt.image != 0 {
		if r, _, _ := imageDraw.Call(p.g, coverArt.image, uintptr(p.X(x)), uintptr(p.Y(y)), uintptr(p.X(w)), uintptr(p.Y(w))); r == 0 {
			coverRenderState.Store("drawn")
		} else {
			coverRenderState.Store("gdi-draw-error")
		}
	} else {
		// An intentional record placeholder, not a fake album cover.
		p.surface(x, y, w, w, 8, surfacePalette{0xff303b34, 0xff202823, cBorderSoft})
		cx, cy := x+w/2, y+w/2
		p.circle(cx, cy, 17, 0xff141b18)
		p.circle(cx, cy, 14, 0xff354139)
		p.circle(cx, cy, 13, 0xff1d2621)
		p.circle(cx, cy, 10, 0xff354139)
		p.circle(cx, cy, 9, 0xff1d2621)
		p.circle(cx, cy, 5, cGreen)
		p.circle(cx, cy, 1, cBg)
	}
}

// Two lossless atlases contain the exact approved frames fitted to the header.
var idleArt [2]artImage
var idleTried bool
var mascotRenderStatus = "not drawn"
var imageDrawRegion = gdip.NewProc("GdipDrawImageRectRectI")

func releaseMascotArt() {
	for i := range idleArt {
		idleArt[i].close()
		idleArt[i] = artImage{}
	}
	idleTried = false
	mascotRenderStatus = "not drawn"
}
func (p *gfx) drawMascot(f mascotFrame) {
	if f.clip != "approved-idle" || f.index < 0 || f.index >= 16 {
		releaseMascotArt()
		p.art(heroArt, 0, 0, baseW, 152)
		mascotRenderStatus = "static"
		return
	}
	if !idleTried {
		idleTried = true
		for i := range idleArt {
			b, _ := atelierAssets.ReadFile(fmt.Sprintf("assets/atelier/approved-idle-%d.png", i))
			idleArt[i] = loadArt(b)
		}
	}
	a := idleArt[f.index/8]
	if a.image == 0 {
		p.art(heroArt, 0, 0, baseW, 152)
		mascotRenderStatus = "approved idle atlas load failed"
		return
	}
	i := f.index % 8
	r, _, _ := imageDrawRegion.Call(p.g, a.image, 0, 0, uintptr(p.X(baseW)), uintptr(p.Y(152)), uintptr((i%2)*704), uintptr((i/2)*304), 704, 304, 2, 0, 0, 0)
	if r == 0 {
		mascotRenderStatus = "approved idle frame drawn"
	} else {
		p.art(heroArt, 0, 0, baseW, 152)
		mascotRenderStatus = fmt.Sprintf("GDI+ status %d", r)
	}
}
