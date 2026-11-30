package main

import (
	"math"
	"runtime"
	"testing"
	"unsafe"
)

func TestVectorIconsNativeDPI(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	token, err := startGraphics()
	if err != nil {
		t.Fatal(err)
	}
	defer gdipStop.Call(token)
	screen, _, _ := user32.NewProc("GetDC").Call(0)
	if screen == 0 {
		t.Fatal("screen DC unavailable")
	}
	defer user32.NewProc("ReleaseDC").Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	if mem == 0 {
		t.Fatal("memory DC")
	}
	defer pDeleteDC.Call(mem)
	bm, _, _ := pCreateCompatibleBitmap.Call(screen, 64, 64)
	if bm == 0 {
		t.Fatal("bitmap")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(mem, bm)
	defer pSelectObject.Call(mem, old)
	getPixel := gdi32.NewProc("GetPixel")
	ref := func(c uint32) uintptr { return uintptr((c&255)<<16 | (c & 0xff00) | ((c >> 16) & 255)) }
	bg, fg := ref(cBg), ref(cWhite)
	names := []string{"brand", "power", "clock", "mute", "volume-low", "volume-high", "device", "shuffle", "repeat", "previous", "next", "play", "pause", "more", "check", "chevron", "windows", "heart", "settings", "plus-circle", "check-circle"}
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, name := range names {
			var g uintptr
			if s, _, _ := gdipFromHDC.Call(mem, uintptr(unsafe.Pointer(&g))); s != 0 || g == 0 {
				t.Fatal("graphics", s)
			}
			gdipSmoothing.Call(g, 5)
			pixelOffset.Call(g, 4)
			gdipClear.Call(g, uintptr(cBg))
			p := &gfx{g: g, hdc: mem, sx: scale, sy: scale, brushCache: map[uint32]uintptr{}}
			ok := p.vectorSymbol(name, 4, 4, 24, "normal")
			for _, b := range p.brushCache {
				gdipDeleteBrush.Call(b)
			}
			gdipDeleteG.Call(g)
			if !ok {
				t.Errorf("%s at %.2f: native path failed", name, scale)
				continue
			}
			var colored, partial int
			lo, hi := int(math.Floor(4*scale)), int(math.Ceil(28*scale))
			for y := 0; y < 64; y++ {
				for x := 0; x < 64; x++ {
					q, _, _ := getPixel.Call(mem, uintptr(x), uintptr(y))
					if q == bg {
						continue
					}
					if q == 0xffffffff {
						t.Fatalf("GetPixel failed")
					}
					colored++
					if q != fg {
						partial++
					}
					if x < lo || x > hi || y < lo || y > hi {
						t.Fatalf("%s at %.2f escapes canvas: %d,%d", name, scale, x, y)
					}
				}
			}
			if colored < 10 || partial < 3 {
				t.Errorf("%s at %.2f: visible=%d, antialiased=%d", name, scale, colored, partial)
			}
		}
	}
}
