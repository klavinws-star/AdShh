package main

import (
	"math"
	"time"
)

// UI-thread-only clock. Small measurement errors are corrected by changing
// the speed rather than jumping the thumb. Real seeks and track changes snap.
type smoothTimeline struct {
	source, title, artist, album, status string
	duration, shown                      float64
	at                                   time.Time
}

func (s *smoothTimeline) position(m mediaSnapshot, now time.Time) float64 {
	if !m.freshAt(now) || m.Duration <= 0 || math.IsNaN(m.Duration) || math.IsInf(m.Duration, 0) || math.IsNaN(m.Position) || math.IsInf(m.Position, 0) {
		*s = smoothTimeline{}
		return 0
	}
	target := displayPosition(m, now)
	dt := now.Sub(s.at).Seconds()
	reset := s.at.IsZero() || dt < 0 || dt > 1 || s.source != m.Source || s.title != m.Title || s.artist != m.Artist || s.album != m.Album || s.status != m.Status || math.Abs(s.duration-m.Duration) > 1
	if reset || m.Status != "Playing" || math.Abs(target-(s.shown+dt)) > 2.5 {
		s.shown = target
	} else {
		err := target - (s.shown + dt)
		speed := math.Max(0, math.Min(2, 1+err*2))
		s.shown = math.Min(m.Duration, s.shown+dt*speed)
	}
	s.source, s.title, s.artist, s.album, s.status = m.Source, m.Title, m.Artist, m.Album, m.Status
	s.duration, s.at = m.Duration, now
	return s.shown
}
