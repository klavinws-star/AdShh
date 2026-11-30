package main

import (
	"image/png"
	"os"
	"testing"
)

func TestPolishedIcons(t *testing.T) {
	for _, name := range []string{"brand", "power", "clock", "mute", "shuffle", "previous", "play", "pause", "next", "repeat", "volume-low", "device", "more", "check", "chevron", "settings", "windows", "volume-high", "heart"} {
		for _, state := range []string{"normal", "disabled"} {
			for _, size := range []int{15, 18, 20, 24, 32, 48, 96} {
				path := iconAssetPath(name, state, size)
				f, e := os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				im, e := png.Decode(f)
				f.Close()
				if e != nil {
					t.Fatal(e)
				}
				if im.Bounds().Dx() != size || im.Bounds().Dy() != size {
					t.Fatal(path, im.Bounds())
				}
				var alpha, partial bool
				for y := 0; y < size; y++ {
					for x := 0; x < size; x++ {
						_, _, _, a := im.At(x, y).RGBA()
						alpha = alpha || a == 0
						partial = partial || (a > 0 && a < 65535)
					}
				}
				if !alpha || !partial {
					t.Fatal("missing alpha/antialiasing", path)
				}
			}
		}
	}
}
func TestSliderGeometry(t *testing.T) {
	for _, tc := range []struct {
		f    float64
		want int32
	}{{-1, 0}, {0, 0}, {.5, 139}, {1, 278}, {2, 278}} {
		if got := sliderLength(278, tc.f); got != tc.want {
			t.Errorf("%v: %v", tc, got)
		}
	}
}
