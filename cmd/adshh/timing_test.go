package main

import (
	"testing"
	"time"
)

func TestMuteGate(t *testing.T) {
	start := time.Unix(100, 0)
	var g muteGate
	step := func(ms int, title, kind string, enabled, found, active, want bool) {
		t.Helper()
		if got := g.update(start.Add(time.Duration(ms)*time.Millisecond), title, kind, enabled, found, active); got != want {
			t.Fatalf("%d %q: got %v want %v", ms, title, got, want)
		}
	}
	step(0, "Artist - Song", "music", true, true, true, false)
	step(10, "Advertisement", "ad", true, true, false, true)
	step(11, "", "unknown", true, true, true, true)
	step(1000, "", "unknown", true, true, true, true)
	step(1001, "Artist - Next", "music", true, true, true, false)
	step(1010, "Spotify Free", "ad", true, true, true, false)
	step(1011, "Spotify Free", "ad", true, true, true, false)
	step(1050, "Spotify Free", "ad", true, true, true, true)
	step(1060, "Spotify Free", "ad", false, true, true, false)
	step(1070, "Spotify Free", "ad", true, true, true, false)
	step(1110, "Spotify Free", "ad", true, true, false, false)
	step(1120, "Реклама", "ad", true, true, true, true)
	step(1130, "", "unknown", true, true, true, true)
	step(2630, "", "unknown", true, true, true, false)
	step(2640, "Реклама", "ad", true, true, true, true)
	step(2650, "Реклама", "ad", true, false, false, false)
}
func TestChangingCandidateDoesNotConfirm(t *testing.T) {
	var g muteGate
	n := time.Now()
	if g.update(n, "A", "ad", true, true, true) || g.update(n.Add(100*time.Millisecond), "B", "ad", true, true, true) {
		t.Fatal("different ambiguous title confirmed")
	}
}

func TestIdlePollingAndPIDs(t *testing.T) {
	if nextPoll(false, true, false) != 500*time.Millisecond || nextPoll(true, true, false) != 40*time.Millisecond || nextPoll(false, false, true) != 40*time.Millisecond {
		t.Fatal("poll schedule")
	}
	if !samePIDs(map[uint32]bool{1: true, 2: true}, map[uint32]bool{2: true, 1: true}) || samePIDs(map[uint32]bool{1: true}, map[uint32]bool{2: true}) {
		t.Fatal("PID change")
	}
}
