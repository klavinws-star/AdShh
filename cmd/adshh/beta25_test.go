package main

import (
	"testing"
	"time"
)

func TestClassicImmediateMuteWithActiveSession(t *testing.T) {
	n := time.Unix(100, 0)
	g := muteGate{classic: true}
	g.update(n, "Artist - Song", "music", true, true, true)
	if !g.update(n.Add(time.Millisecond), "Advertiser", "ad", true, true, true) {
		t.Fatal("classic confirmed advertiser waits before mute")
	}
	g = muteGate{classic: true}
	if g.update(n, "Advertiser", "ad", true, true, false) {
		t.Fatal("ambiguous ad without active session")
	}
}
func TestSaveTrackButton(t *testing.T) {
	if atelierHit(305, 329) != "like" {
		t.Fatal("missing save track hit target")
	}
}
func TestSaveTrackEligibility(t *testing.T) {
	n := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Status: "Playing", Duration: 200, Next: true, received: n}
	if !canSaveTrack(m, n) {
		t.Fatal("song unavailable")
	}
	if canSaveTrack(m, n.Add(6*time.Second)) {
		t.Fatal("stale track")
	}
	m.Title = "Advertisement"
	if canSaveTrack(m, n) {
		t.Fatal("ad eligible")
	}
	m.Title = "Song"
	m.Next = false
	if canSaveTrack(m, n) {
		t.Fatal("unconfirmed track")
	}
}
func TestSaveClickCannotFollowTrackChange(t *testing.T) {
	n := time.Now()
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Status: "Playing", Duration: 200, Next: true, received: n}
	var p panelPointer
	p.begin(305, 329, true, m)
	next := m
	next.Title = "Another"
	if a, _ := p.finish(305, 329, next); a != "" {
		t.Fatal("save action followed changed track")
	}
	p.begin(305, 329, true, m)
	if a, _ := p.finish(305, 329, m); a != "like" {
		t.Fatal("same track save lost")
	}
}
