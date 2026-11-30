package main

import (
	"math"
	"time"
)

// Presentation only; never delays applying a protection setting or selecting a track.
type panelMotion struct {
	initialized bool
	enabled     bool
	from        float64
	toggleAt    time.Time
	art         string
	coverAt     time.Time
}
type motionFrame struct {
	toggle float64
	shade  uint8
	active bool
}

func motionEase(at, now time.Time, duration time.Duration) float64 {
	if at.IsZero() {
		return 1
	}
	x := math.Max(0, math.Min(1, float64(now.Sub(at))/float64(duration)))
	return x * x * (3 - 2*x)
}
func (a *panelMotion) sample(enabled bool, art string, now time.Time) motionFrame {
	target := func(b bool) float64 {
		if b {
			return 1
		}
		return 0
	}
	if !a.initialized {
		*a = panelMotion{initialized: true, enabled: enabled, from: target(enabled), art: art}
		return motionFrame{toggle: target(enabled)}
	}
	t := motionEase(a.toggleAt, now, 180*time.Millisecond)
	shown := a.from + (target(a.enabled)-a.from)*t
	if enabled != a.enabled {
		a.from, a.enabled, a.toggleAt = shown, enabled, now
		t = 0
	}
	if art != a.art {
		a.art = art
		a.coverAt = time.Time{}
		if art != "" {
			a.coverAt = now
		}
	}
	c := motionEase(a.coverAt, now, 240*time.Millisecond)
	return motionFrame{toggle: shown, shade: uint8(math.Round(160 * (1 - c))), active: t < 1 || c < 1}
}
func mixARGB(a, b uint32, f float64) uint32 {
	f = math.Max(0, math.Min(1, f))
	var out uint32
	for _, s := range []uint{0, 8, 16, 24} {
		x, y := float64((a>>s)&255), float64((b>>s)&255)
		out |= uint32(math.Round(x+(y-x)*f)) << s
	}
	return out
}
