package main

import (
	"math"
	"testing"
	"time"
)

func TestDisplayTimeline(t *testing.T) {
	now := time.Now()
	m := mediaSnapshot{Source: "Spotify.exe", Status: "Playing", Title: "Song", Duration: 100, Position: 20, received: now}
	for _, c := range []struct {
		status              string
		elapsed             time.Duration
		pos, duration, want float64
	}{
		{"Playing", 500 * time.Millisecond, 20, 100, 20.5},
		{"Paused", 500 * time.Millisecond, 20, 100, 20},
		{"Playing", 500 * time.Millisecond, 99.9, 100, 100},
		{"Playing", 6 * time.Second, 20, 100, 20},
		{"Playing", -time.Second, 20, 100, 20},
		{"Playing", time.Second, math.NaN(), 100, 0},
		{"Playing", time.Second, 20, 0, 0},
	} {
		m.Status = c.status
		m.Position = c.pos
		m.Duration = c.duration
		if got := displayPosition(m, now.Add(c.elapsed)); math.Abs(got-c.want) > 0.00001 || math.IsNaN(got) {
			t.Errorf("%+v got %v", c, got)
		}
	}
}
func TestAvailableFocus(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", received: time.Now(), Play: true, Next: true}
	for _, c := range []struct {
		current         string
		reverse, volume bool
		want            string
	}{
		{"", false, false, "menu"}, {"protection", false, false, "play"}, {"play", false, false, "next"}, {"next", false, false, "device"}, {"next", false, true, "volume"}, {"device", true, false, "next"}, {"menu", true, false, "device"},
	} {
		if got := availableFocus(c.current, c.reverse, m, c.volume); got != c.want {
			t.Errorf("%+v got %s", c, got)
		}
	}
}
func TestMenuPress(t *testing.T) {
	for _, c := range []struct{ down, up, want uint16 }{{102, 102, 102}, {102, 103, 0}, {0, 102, 0}, {104, 0, 0}} {
		if got := menuRelease(c.down, c.up); got != c.want {
			t.Errorf("%+v got %d", c, got)
		}
	}
}
func TestRepeatPresentation(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", received: time.Now(), Repeat: true, RepeatMode: 1}
	if !repeatOne(m) {
		t.Fatal("repeat one not displayed")
	}
	m.RepeatMode = 2
	if repeatOne(m) {
		t.Fatal("all repeat shown as one")
	}
	m.Repeat = false
	m.RepeatMode = 1
	if repeatOne(m) {
		t.Fatal("unavailable repeat")
	}
}
