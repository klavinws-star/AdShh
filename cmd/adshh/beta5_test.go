package main

import (
	"testing"
	"time"
)

func TestSeekSurvivesTimelineCorrection(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Duration: 240, Seek: true, received: time.Now()}
	var p panelPointer
	p.begin(seekBar.x, seekBar.y, true, m)
	m.Duration = 240.001
	a, f := p.finish(seekBar.x+seekBar.w/2, seekBar.y, m)
	if a != "seek" || f != .5 {
		t.Fatalf("same track seek lost: %q %v", a, f)
	}
}

func TestArtworkDetailedStatus(t *testing.T) {
	for _, state := range []string{"open-error", "read-error", "close-error", "decode-error"} {
		if got := artworkStatus(mediaSnapshot{ArtState: state}); got != state {
			t.Errorf("%s hidden as %s", state, got)
		}
	}
}

func TestSeekResultSurvivesPoll(t *testing.T) {
	now := time.Now()
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", SeekResult: "declined", received: now}
	poll := mediaSnapshot{Source: old.Source, Title: old.Title, Artist: old.Artist, Seek: true}
	if got := mergeBridgeSnapshot(old, poll, now); got.SeekResult != "declined" {
		t.Fatal(got.SeekResult)
	}
	poll.Title = "Other"
	if got := mergeBridgeSnapshot(old, poll, now); got.SeekResult != "" {
		t.Fatal("stale command result", got.SeekResult)
	}
}

func TestSeekCommandSurvivesArtworkDelay(t *testing.T) {
	now := time.Now()
	if !mediaCommandFresh("seek", now.Add(-3*time.Second), now) {
		t.Fatal("seek expired during a normal thumbnail request")
	}
	if mediaCommandFresh("seek", now.Add(-7*time.Second), now) || mediaCommandFresh("play", now.Add(-3*time.Second), now) || mediaCommandFresh("seek", now.Add(time.Second), now) {
		t.Fatal("expired or future request accepted")
	}
}
