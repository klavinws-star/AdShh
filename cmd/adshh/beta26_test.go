package main

import (
	"testing"
	"time"
)

func TestLikeWindowIdentity(t *testing.T) {
	m := mediaSnapshot{Title: "Формалин", Artist: "Flëur"}
	for _, s := range []string{"Flëur - Формалин", "Формалин — Flëur", "  FLËUR\u00a0–\u00a0Формалин  "} {
		if !likeWindowTitle(s, m) {
			t.Errorf("valid title rejected: %q", s)
		}
	}
	for _, s := range []string{"Spotify", "Netflix", "Flëur - Другой трек", "Someone - Формалин", "Flëur - Формалин remix"} {
		if likeWindowTitle(s, m) {
			t.Errorf("wrong title accepted: %q", s)
		}
	}
}
func TestLikeRecheckRejectsChangedOrStaleTrack(t *testing.T) {
	n := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Status: "Playing", Duration: 200, Next: true, received: n}
	if !likeTargetCurrent(m, m, n, false) {
		t.Fatal("current song rejected")
	}
	a := m
	a.Title = "Other"
	if likeTargetCurrent(m, a, n, false) {
		t.Fatal("changed song accepted")
	}
	if likeTargetCurrent(m, m, n.Add(6*time.Second), false) || likeTargetCurrent(m, m, n, true) {
		t.Fatal("stale or muted track accepted")
	}
}
