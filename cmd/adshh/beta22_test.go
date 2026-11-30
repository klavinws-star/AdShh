package main

import (
	"image/png"
	"os"
	"testing"
	"time"
)

func TestBreathingPresentationNeverChangesClipOrResetsOnEvents(t *testing.T) {
	var a mascotMotion
	start := time.Unix(100, 0)
	samples := []struct {
		elapsed                      time.Duration
		ad, playing, paused, visible bool
		want                         mascotFrame
	}{
		{0, false, true, false, true, mascotFrame{"breath", 0}},
		{time.Second, true, false, false, true, mascotFrame{"breath", 32}},
		{2 * time.Second, true, false, false, true, mascotFrame{"breath", 64}},
		{3 * time.Second, false, true, false, false, mascotFrame{}},
		{4 * time.Second, false, false, true, true, mascotFrame{"breath", 0}},
		{25 * time.Second, false, false, true, true, mascotFrame{"breath", 32}},
		{26 * time.Second, false, true, false, true, mascotFrame{"breath", 64}},
	}
	for _, s := range samples {
		got := a.sampleBreathingPresentation(true, s.ad, s.playing, s.paused, s.visible, start.Add(s.elapsed))
		if got != s.want {
			t.Fatalf("at %s: got %+v want %+v", s.elapsed, got, s.want)
		}
	}
	if f := a.sampleBreathingPresentation(false, false, true, false, true, start.Add(27*time.Second)); f != (mascotFrame{}) {
		t.Fatal(f)
	}
	if f := a.sampleBreathingPresentation(true, false, true, false, true, start.Add(28*time.Second)); f != (mascotFrame{"breath", 0}) {
		t.Fatal(f)
	}
}
func TestBreathingAtlasHasTransparentBoundaries(t *testing.T) {
	f, err := os.Open("assets/atelier/breath.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds().Dx() != 1930 || im.Bounds().Dy() != 1352 {
		t.Fatal(im.Bounds())
	}
	for i := 0; i <= 64; i++ {
		x, y := (i%5)*386, (i/5)*104
		for j := 0; j < 386; j++ {
			for _, dy := range []int{0, 103} {
				_, _, _, a := im.At(x+j, y+dy).RGBA()
				if a != 0 {
					t.Fatal("edge", i, j, dy)
				}
			}
		}
		for j := 0; j < 104; j++ {
			for _, dx := range []int{0, 385} {
				_, _, _, a := im.At(x+dx, y+j).RGBA()
				if a != 0 {
					t.Fatal("edge", i, dx, j)
				}
			}
		}
	}
}
