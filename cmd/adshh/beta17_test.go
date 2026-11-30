package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSmoothTimelineResistsSmallBackwardPoll(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Status: "Playing", Duration: 30, Position: 10, received: now}
	var s smoothTimeline
	if got := s.position(m, now); got != 10 {
		t.Fatal(got)
	}
	a := s.position(m, now.Add(400*time.Millisecond))
	m.received = now.Add(400 * time.Millisecond)
	m.Position = 10.05
	b := s.position(m, m.received)
	c := s.position(m, m.received.Add(33*time.Millisecond))
	if b < a || c < b || c-b > 0.0661 {
		t.Fatalf("jump or reversal: %v %v %v", a, b, c)
	}
}
func TestSmoothTimelineSeekPauseAndTrackChange(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Status: "Playing", Duration: 60, Position: 5, received: now}
	var s smoothTimeline
	s.position(m, now)
	m.received = now.Add(time.Second)
	m.Position = 35
	if got := s.position(m, m.received); got != 35 {
		t.Fatal("seek", got)
	}
	m.Status = "Paused"
	m.Position = 35.1
	m.received = m.received.Add(time.Second)
	if got := s.position(m, m.received); got != 35.1 {
		t.Fatal("pause", got)
	}
	m.Title = "Next"
	m.Status = "Playing"
	m.Position = 0
	m.received = m.received.Add(time.Second)
	if got := s.position(m, m.received); got != 0 {
		t.Fatal("new track", got)
	}
	if got := s.position(m, m.received.Add(5*time.Second)); got != 0 {
		t.Fatal("expired", got)
	}
}
func TestAdCuePreferencePersistsAndDefaultsOn(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	c, _ := readSettings(p)
	if c.AdCueOff {
		t.Fatal("default off")
	}
	c.AdCueOff = true
	if err := writeSettings(p, c); err != nil {
		t.Fatal(err)
	}
	c, _ = readSettings(p)
	if !c.AdCueOff {
		t.Fatal("lost preference")
	}
	if _, err := decodeSettings([]byte(`{"ad_cue_off":null}`)); err == nil {
		t.Fatal("null accepted")
	}
}
func TestAdCueMenuToggle(t *testing.T) {
	for _, on := range []bool{true, false} {
		rows := dashboardMenuRows(atelierMenuRows(true, true, true, "Playing", "1", on))
		found := false
		for i, r := range rows {
			if r.id == 109 {
				found = true
				if r.checked != on || menuHit(rows, 20, menuLayout(rows)[i].T+1) != 109 {
					t.Fatal(r)
				}
			}
		}
		if !found {
			t.Fatal("no toggle")
		}
	}
}
