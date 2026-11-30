package main

import (
	"image"
	"image/color"
	"math"
)

// A single geometry source for drawing and pointer hit testing in DIP.
type sliderSpec struct {
	name    string
	x, y, w int32
}

var seekBar = sliderSpec{"seek", 34, 367, 284}
var volumeBar = sliderSpec{"volume", 56, 470, 140}

func (s sliderSpec) fraction(x int32) float64 { return fractionAt(x, s.x, s.w) }
func (s sliderSpec) region() hitRegion        { return hitRegion{s.name, s.x - 4, s.y - 6, s.w + 9, 15} }
func playerCenter(a string) int32 {
	switch a {
	case "shuffle":
		return 52
	case "previous":
		return 114
	case "play":
		return 176
	case "next":
		return 238
	case "repeat":
		return 300
	}
	return 0
}
func playerRegion(a string) hitRegion {
	w := int32(36)
	if a == "play" {
		w = 42
	}
	return hitRegion{a, playerCenter(a) - w/2, playerCY - w/2, w, w}
}

var statSurface = surfacePalette{0xff222a25, 0xff1c231f, 0xff34403a}
var playerSurface = surfacePalette{0xff252c28, 0xff1b211e, 0xff39423c}

// Center-crop album art, rather than stretch it. The alpha edge is sampled
// four times in each axis. Original embedded mascot is never modified.
func roundedCover(src image.Image, size, radius int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	if side <= 0 || size <= 0 {
		return dst
	}
	ox := b.Min.X + (b.Dx()-side)/2
	oy := b.Min.Y + (b.Dy()-side)/2
	r := float64(radius)
	n := float64(size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := color.NRGBAModel.Convert(src.At(ox+x*side/size, oy+y*side/size)).(color.NRGBA)
			coverage := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					px := float64(x) + (float64(sx)+.5)/4
					py := float64(y) + (float64(sy)+.5)/4
					dx := px - math.Max(r, math.Min(n-r, px))
					dy := py - math.Max(r, math.Min(n-r, py))
					if dx*dx+dy*dy <= r*r {
						coverage++
					}
				}
			}
			c.A = uint8(int(c.A) * coverage / 16)
			dst.Set(x, y, c)
		}
	}
	return dst
}

func volumeIcon(v float64) string {
	if v <= 0 {
		return "mute"
	}
	if v >= 0.65 {
		return "volume-high"
	}
	return "volume-low"
}

// The secondary label reports the actual detector state instead of repeating
// the name of the feature. Long strings are deliberately avoided in the panel.
func protectionCaption(t visualTone, status string) string {
	switch t {
	case toneMuted:
		return "Звук Spotify выключен"
	case toneWarning:
		return "Диагностика"
	case toneActive:
		if status == "Музыка играет" || status == "Слушаем Spotify" || status == externalMuteStatus {
			return status
		}
	}
	return "Заглушение рекламы"
}
