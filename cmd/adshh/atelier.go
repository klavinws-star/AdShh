package main

import (
	"math"
	"strings"
	"time"
)

type hitRegion struct {
	name       string
	x, y, w, h int32
}

// Logical pixels: keep card edges, drawing and interactive geometry in sync.
const (
	baseW      = 352
	baseH      = 502
	panelInset = 20
	contentW   = baseW - 2*panelInset
	playerY    = 288
	playerH    = 152
	playerCY   = 412
	footerY    = 457
)

var menuRegion = hitRegion{"menu", 300, 14, 36, 32}
var protectionRegion = hitRegion{"protection", panelInset, 156, contentW, 52}
var likeRegion = hitRegion{"like", 286, 311, 34, 36}
var deviceRegion = hitRegion{"device", 240, footerY, 92, 28}
var atelierRegions = []hitRegion{menuRegion, protectionRegion, likeRegion, seekBar.region(), playerRegion("shuffle"), playerRegion("previous"), playerRegion("play"), playerRegion("next"), playerRegion("repeat"), volumeBar.region(), deviceRegion}

func atelierHit(x, y int32) string {
	for _, r := range atelierRegions {
		if x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h {
			return r.name
		}
	}
	return ""
}
func fractionAt(x, left, width int32) float64 {
	return math.Max(0, math.Min(1, float64(x-left)/float64(width)))
}
func spotifySource(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "spotify.exe" || s == "spotify" || s == "spotifyab.spotifymusic_zpdnekdrzrea0!spotify"
}

type mediaSnapshot struct {
	BridgeError                                           bool
	ArtState, SeekResult                                  string
	Source, Title, Artist, Album, Art, Status             string
	Position, Duration                                    float64
	Next, Previous, Play, Seek, Shuffle, Repeat, Shuffled bool
	RepeatMode                                            int
	received                                              time.Time
}

func (m mediaSnapshot) fresh() bool { return m.freshAt(time.Now()) }
func (m mediaSnapshot) freshAt(now time.Time) bool {
	age := now.Sub(m.received)
	return spotifySource(m.Source) && !m.received.IsZero() && age >= 0 && age < 5*time.Second
}
func (m mediaSnapshot) can(a string) bool {
	if !m.fresh() {
		return false
	}
	switch a {
	case "next":
		return m.Next
	case "previous":
		return m.Previous
	case "play":
		return m.Play
	case "seek":
		return m.Seek && m.Duration > 0 && !math.IsNaN(m.Duration) && !math.IsInf(m.Duration, 0)
	case "shuffle":
		return m.Shuffle
	case "repeat":
		return m.Repeat
	}
	return false
}
func (m mediaSnapshot) fraction() float64 {
	if m.Duration <= 0 || math.IsNaN(m.Duration) || math.IsInf(m.Duration, 0) || math.IsNaN(m.Position) || math.IsInf(m.Position, 0) {
		return 0
	}
	return math.Max(0, math.Min(1, m.Position/m.Duration))
}
func commandFresh(issued, now time.Time) bool {
	d := now.Sub(issued)
	return d >= 0 && d <= 2*time.Second
}
func keyboardNext(current string, reverse bool) string {
	for i, r := range atelierRegions {
		if r.name == current {
			if reverse {
				return atelierRegions[(i+len(atelierRegions)-1)%len(atelierRegions)].name
			}
			return atelierRegions[(i+1)%len(atelierRegions)].name
		}
	}
	if reverse {
		return atelierRegions[len(atelierRegions)-1].name
	}
	return atelierRegions[0].name
}

func mediaCommandFresh(action string, issued, now time.Time) bool {
	if action == "seek" {
		d := now.Sub(issued)
		return d >= 0 && d <= 5*time.Second
	}
	return commandFresh(issued, now)
}
