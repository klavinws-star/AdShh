package main

import (
	"testing"
	"time"
)

func TestAtelierHit(t *testing.T) {
	for _, v := range []struct {
		x, y int32
		want string
	}{{318, 30, "menu"}, {28, 179, "protection"}, {52, 412, "shuffle"}, {114, 412, "previous"}, {176, 412, "play"}, {238, 412, "next"}, {300, 412, "repeat"}, {100, 367, "seek"}, {100, 470, "volume"}, {280, 470, "device"}, {5, 200, ""}, {80, 240, ""}, {351, 501, ""}} {
		if got := atelierHit(v.x, v.y); got != v.want {
			t.Errorf("%v got %s", v, got)
		}
	}
}
func TestSpotifyIdentity(t *testing.T) {
	for _, v := range []string{"Spotify.exe", "SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify", "spotify"} {
		if !spotifySource(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"Chrome.exe", "notspotify.exe", "SpotifyOther", ""} {
		if spotifySource(v) {
			t.Fatal(v)
		}
	}
}
func TestMediaGate(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Next: true, Duration: 200, Position: 300, received: time.Now()}
	if !m.can("next") || m.can("previous") || m.can("seek") || m.fraction() != 1 {
		t.Fatal(m)
	}
	m.received = time.Now().Add(-10 * time.Second)
	if m.can("next") {
		t.Fatal("stale")
	}
}
func TestClamp(t *testing.T) {
	if fractionAt(10, 25, 278) != 0 || fractionAt(400, 25, 278) != 1 || fractionAt(164, 25, 278) != .5 {
		t.Fatal("fraction")
	}
}
func TestCommandAge(t *testing.T) {
	now := time.Now()
	if !commandFresh(now.Add(-time.Second), now) || commandFresh(now.Add(-3*time.Second), now) || commandFresh(now.Add(time.Second), now) {
		t.Fatal("command age")
	}
}
func TestKeyboardOrder(t *testing.T) {
	if keyboardNext("", false) != "menu" || keyboardNext("menu", false) != "protection" || keyboardNext("menu", true) != "device" || keyboardNext("device", false) != "menu" {
		t.Fatal("keyboard cycle")
	}
}
