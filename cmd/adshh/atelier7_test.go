package main

import (
	"image"
	"image/color"
	"testing"
)

func TestPlayerRhythm(t *testing.T) {
	for i, a := range []string{"shuffle", "previous", "play", "next", "repeat"} {
		x := int32(52 + i*62)
		if playerCenter(a) != x || atelierHit(x, playerCY) != a {
			t.Fatalf("%s center=%d", a, playerCenter(a))
		}
	}
}
func TestSliderVisualHit(t *testing.T) {
	for _, s := range []sliderSpec{seekBar, volumeBar} {
		if atelierHit(s.x, s.y) != s.name || atelierHit(s.x+s.w, s.y) != s.name {
			t.Fatalf("unreachable endpoint: %+v", s)
		}
		if s.fraction(s.x) != 0 || s.fraction(s.x+s.w) != 1 {
			t.Fatal(s)
		}
	}
	if atelierHit(29, 470) == "volume" {
		t.Fatal("speaker icon is not a slider")
	}
}
func TestArtworkCrop(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 80, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 80; x++ {
			c := color.RGBA{0, 200, 0, 255}
			if x < 20 || x >= 60 {
				c = color.RGBA{200, 0, 0, 255}
			}
			src.SetRGBA(x, y, c)
		}
	}
	a := roundedCover(src, 132, 18)
	if a.Bounds().Dx() != 132 || a.Bounds().Dy() != 132 {
		t.Fatal(a.Bounds())
	}
	if a.RGBAAt(0, 0).A != 0 || a.RGBAAt(66, 0).A != 255 || a.RGBAAt(66, 66).G != 200 {
		t.Fatal("bad rounded center crop")
	}
	for y := 20; y < 112; y++ {
		if a.RGBAAt(0, y).R != 0 {
			t.Fatal("uncropped side")
		}
	}
}
func TestPlayerSurfaces(t *testing.T) {
	for _, s := range []surfacePalette{playerSurface, statSurface} {
		for _, c := range []uint32{s.top, s.bottom} {
			if contrastRatio(atelierSecondary, c) < 4.5 || contrastRatio(atelierInk, c) < 7 {
				t.Fatal(c)
			}
		}
	}
}

func TestStatusCaption(t *testing.T) {
	for _, c := range []struct {
		tone         visualTone
		status, want string
	}{
		{toneActive, "Музыка играет", "Музыка играет"},
		{toneActive, "Слушаем Spotify", "Слушаем Spotify"},
		{toneMuted, "Музыка играет", "Звук Spotify выключен"},
		{toneWarning, "Нет аудиосессии Spotify", "Диагностика"},
		{toneNeutral, "Защита выключена", "Заглушение рекламы"},
	} {
		if got := protectionCaption(c.tone, c.status); got != c.want {
			t.Fatalf("%+v: %q", c, got)
		}
	}
}
