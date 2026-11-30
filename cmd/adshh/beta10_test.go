package main

import (
	"testing"
	"time"
)

func TestPanelFrameIgnoresIdenticalPausedPoll(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Art: "cover", Status: "Paused", Position: 12, Duration: 200, Play: true, received: now}
	a := panelFrameAt(m, now, 12, 45, 0.6, true)
	m.received = now.Add(time.Second)
	m.ArtState = "not-requested"
	b := panelFrameAt(m, now.Add(time.Second), 12, 45, 0.6, true)
	if a != b {
		t.Fatal("unchanged paused view must not request repaint")
	}
}

func TestPanelFrameInvalidatesExpiredMedia(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Status: "Playing", Position: 12, Duration: 200, Play: true, received: now}
	a := panelFrameAt(m, now, 0, 0, .6, true)
	b := panelFrameAt(m, now.Add(5*time.Second), 0, 0, .6, true)
	empty := panelFrameAt(mediaSnapshot{}, now.Add(5*time.Second), 0, 0, .6, true)
	if a == b || b != empty {
		t.Fatal("stale metadata must invalidate the view and become empty")
	}
}

func TestPanelFrameTracksVisibleChanges(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Status: "Playing", Position: 12, Duration: 60, Seek: true, received: now}
	a := panelFrameAt(m, now, 12, 45, .6, true)
	if a == panelFrameAt(m, now.Add(time.Second), 12, 45, .6, true) {
		t.Fatal("progress change ignored")
	}
	if a == panelFrameAt(m, now, 13, 45, .6, true) {
		t.Fatal("ad count change ignored")
	}
	if a == panelFrameAt(m, now, 12, 46, .6, true) {
		t.Fatal("quiet time change ignored")
	}
	if a == panelFrameAt(m, now, 12, 45, .7, true) {
		t.Fatal("external volume change ignored")
	}
	if a == panelFrameAt(m, now, 12, 45, .6, false) {
		t.Fatal("volume availability change ignored")
	}
	m.SeekResult = "declined"
	if a == panelFrameAt(m, now, 12, 45, .6, true) {
		t.Fatal("seek feedback ignored")
	}
}

func TestPanelFrameIgnoresSubpixelProgress(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Status: "Playing", Duration: 3600, Position: 10, received: now}
	a := panelFrameAt(m, now, 0, 0, 0, false)
	b := panelFrameAt(m, now.Add(100*time.Millisecond), 0, 0, 0, false)
	if a != b {
		t.Fatal("no visual position change expected")
	}
}
