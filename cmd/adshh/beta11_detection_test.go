package main

import (
	"testing"
	"time"
)

func TestNetflixAdWithDisabledSkip(t *testing.T) {
	now := time.Unix(100, 0)
	// The reported ad displays Netflix / Netflix, 30 seconds, disabled skip controls.
	// Seek capability is not known from the screenshot: test both possibilities.
	for _, seek := range []bool{false, true} {
		m := mediaSnapshot{Source: "Spotify.exe", Title: "Netflix", Artist: "Netflix", Status: "Playing", Duration: 30, Position: 13, Seek: seek, received: now}
		for _, window := range []string{"Spotify", "Netflix", "Netflix - Netflix", "Artist - Prior song", ""} {
			title, kind := detectionSignal(window, true, false, m, now)
			if kind != "ad" {
				t.Errorf("reported ad ignored, seek=%t window=%q: %s", seek, window, kind)
				continue
			}
			var g muteGate
			if !g.update(now, title, kind, true, true, true) {
				t.Error("reported ad should mute immediately")
			}
		}
	}
}

func TestBrandedAudioAdAndMusicGuard(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Example Brand", Artist: "Example Brand", Status: "Playing", Duration: 30, received: now}
	if _, kind := detectionSignal("Spotify", true, false, m, now); kind != "ad" {
		t.Errorf("short non-seekable self-branded audio ad: %s", kind)
	}
	for _, c := range []struct {
		name string
		edit func(*mediaSnapshot)
	}{
		{"next available", func(m *mediaSnapshot) { m.Next = true }},
		{"previous available", func(m *mediaSnapshot) { m.Previous = true }},
		{"seekable unknown brand", func(m *mediaSnapshot) { m.Seek = true }},
		{"long same-name track", func(m *mediaSnapshot) { m.Duration = 180 }},
		{"ordinary short song", func(m *mediaSnapshot) { m.Title = "A short song" }},
		{"duration unknown", func(m *mediaSnapshot) { m.Duration = 0 }},
		{"not Spotify", func(m *mediaSnapshot) { m.Source = "other.exe" }},
		{"stale", func(m *mediaSnapshot) { m.received = now.Add(-3 * time.Second) }},
		{"paused", func(m *mediaSnapshot) { m.Status = "Paused" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := m
			c.edit(&x)
			if _, kind := detectionSignal("Spotify", true, false, x, now); kind == "ad" {
				t.Fatal("false positive")
			}
		})
	}
}

func TestBrandedAdRestoresOnNextSong(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Netflix", Artist: "Netflix", Status: "Playing", Duration: 30, received: now}
	var g muteGate
	title, kind := detectionSignal("Spotify", true, false, m, now)
	if !g.update(now, title, kind, true, true, true) {
		t.Fatal("not muted")
	}
	m.Title = "Next song"
	m.Artist = "Musician"
	m.Duration = 180
	m.Next = true
	m.received = now.Add(time.Second)
	title, kind = detectionSignal("Spotify", true, false, m, m.received)
	if g.update(m.received, title, kind, true, true, true) {
		t.Fatal("normal track remains muted")
	}
}
