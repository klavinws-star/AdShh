package main

import (
	"math"
	"time"
)

// Comparable presentation key, not a second media cache. The Win32 UI
// samples it only while visible, so unchanged polls do not allocate a new
// backbuffer. A stale snapshot still changes the key even if the bridge stalls.
type panelFrame struct {
	Media           mediaSnapshot
	SeekPixels      int32
	PositionSeconds int64
	Count, Quiet    uint64
	Volume          float64
	VolumeOK        bool
	LikeState       string
}

func panelFrameAt(m mediaSnapshot, now time.Time, count, quiet uint64, volume float64, volumeOK bool) panelFrame {
	return panelFramePosition(m, now, displayPosition(m, now), count, quiet, volume, volumeOK)
}

func panelFramePosition(m mediaSnapshot, now time.Time, position float64, count, quiet uint64, volume float64, volumeOK bool) panelFrame {
	f := panelFrame{Count: count, Quiet: quiet, VolumeOK: volumeOK}
	if !math.IsNaN(volume) && !math.IsInf(volume, 0) {
		f.Volume = math.Max(0, math.Min(1, volume))
	}
	if !m.freshAt(now) {
		return f
	}
	if m.Duration > 0 && !math.IsNaN(m.Duration) && !math.IsInf(m.Duration, 0) {
		f.SeekPixels = sliderLength(seekBar.w, position/m.Duration)
		if position <= 1e9 {
			f.PositionSeconds = int64(position)
		}
	} else {
		m.Duration = 0
	}
	m.Position = 0
	m.received = time.Time{}
	m.BridgeError = false
	m.ArtState = ""
	f.Media = m
	return f
}
