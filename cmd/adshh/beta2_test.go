package main

import (
	"testing"
	"time"
)

func TestCompactSettingsMenu(t *testing.T) {
	full := atelierMenuRows(true, true, false, "playing", "367")
	compact := dashboardMenuRows(full)
	if menuHeightFor(compact) >= 318 || menuHeightFor(full) >= 388 {
		t.Fatalf("oversized menu %d / %d", menuHeightFor(compact), menuHeightFor(full))
	}
	want := []uint16{102, 103, 201, 105, 106, 107, 108, 113, 205, 104}
	if len(compact) != len(want) {
		t.Fatal(compact)
	}
	for i, r := range compact {
		if r.id != want[i] {
			t.Fatal(r)
		}
		b := menuLayout(compact)[i]
		if !r.disabled && menuHit(compact, b.L+1, b.T+1) != r.id {
			t.Fatal(r)
		}
	}
	if len(full) != 14 {
		t.Fatal("tray rows mutated")
	}
	if menuStep(compact, 103, 1) != 105 {
		t.Fatal("wrong navigation")
	}
}
func TestCoverSurvivesHiddenPolling(t *testing.T) {
	now := time.Now()
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Art: "cover", received: now.Add(-time.Second)}
	next := mediaSnapshot{Source: old.Source, Title: old.Title, Artist: old.Artist}
	if got := mergeBridgeSnapshot(old, next, now); got.Art != "cover" || !got.received.Equal(now) {
		t.Fatal(got)
	}
	next.Title = "Different song"
	if got := mergeBridgeSnapshot(old, next, now); got.Art != "" {
		t.Fatal("cover leaked to next track")
	}
}
