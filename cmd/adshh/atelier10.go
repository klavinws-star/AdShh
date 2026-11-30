package main

import (
	"math"
	"time"
)

// Presentation-only extrapolation; the actual media command and detector keep the original snapshot.
func displayPosition(m mediaSnapshot, now time.Time) float64 {
	if m.Duration <= 0 || math.IsNaN(m.Duration) || math.IsInf(m.Duration, 0) || math.IsNaN(m.Position) || math.IsInf(m.Position, 0) {
		return 0
	}
	p := m.Position
	age := now.Sub(m.received)
	if m.Status == "Playing" && spotifySource(m.Source) && !m.received.IsZero() && age >= 0 && age < 5*time.Second {
		p += age.Seconds()
	}
	return math.Max(0, math.Min(m.Duration, p))
}
func availableFocus(current string, reverse bool, m mediaSnapshot, volumeOK bool) string {
	for range atelierRegions {
		current = keyboardNext(current, reverse)
		if panelAvailable(current, m, volumeOK) {
			return current
		}
	}
	return ""
}
func menuRelease(down, up uint16) uint16 {
	if down != 0 && down == up {
		return up
	}
	return 0
}
func repeatOne(m mediaSnapshot) bool { return m.can("repeat") && m.RepeatMode == 1 }
