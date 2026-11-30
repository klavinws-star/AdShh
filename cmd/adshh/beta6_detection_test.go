package main

import (
	"testing"
	"time"
)

func TestSpotifyBrandedPromo(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Reklamfri musik.", Artist: "Spotify", Status: "Playing", received: now}
	for _, w := range []string{"Spotify", "Reklamfri musik.", "Artist - Previous song"} {
		title, kind := detectionSignal(w, false, false, m, now)
		if kind != "ad" {
			t.Errorf("window %q: %q %q", w, title, kind)
			continue
		}
		var g muteGate
		if !g.update(now, title, kind, true, true, false) {
			t.Errorf("confirmed promo should mute immediately: %q", title)
		}
	}
	for _, change := range []func(*mediaSnapshot){
		func(m *mediaSnapshot) { m.Artist = "Independent artist" },
		func(m *mediaSnapshot) { m.Source = "Other.exe" },
		func(m *mediaSnapshot) { m.received = now.Add(-2 * time.Second) },
		func(m *mediaSnapshot) { m.Status = "Paused" },
		func(m *mediaSnapshot) { m.Title = "Spotify original podcast" },
	} {
		x := m
		change(&x)
		if _, kind := detectionSignal("Spotify", true, false, x, now); kind == "ad" {
			t.Errorf("false positive: %+v", x)
		}
	}
}

func TestMediaMusicEstablishesHistory(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Динамо", Artist: "Убийцы", Status: "Playing", Duration: 164, received: now}
	if _, kind := detectionSignal("Spotify", false, false, m, now); kind != "music" {
		t.Fatalf("normal Spotify metadata should establish history; got %s", kind)
	}
	m.Status = "Paused"
	if _, kind := detectionSignal("Spotify", false, false, m, now); kind != "unknown" {
		t.Fatalf("paused media is not active playback; got %s", kind)
	}
}
