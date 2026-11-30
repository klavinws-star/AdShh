package main

import (
	"testing"
	"time"
)

func TestHiddenSpotifySignal(t *testing.T) {
	cases := []struct {
		visible, hidden []string
		want            string
	}{
		{[]string{"Spotify"}, []string{"Advertisement"}, "Advertisement"},
		{nil, []string{"Artist - Track"}, "Artist - Track"},
		{[]string{"Artist - Track"}, []string{"Advertisement"}, "Artist - Track"},
		{[]string{"Advertisement"}, []string{"Artist - Track"}, "Advertisement"},
		{[]string{"Spotify Free"}, []string{"Artist - Track"}, "Spotify Free"},
		{[]string{"AdvertiserName"}, []string{"Artist - Track"}, "AdvertiserName"},
		{[]string{"Spotify"}, []string{"Spotify Free"}, "Spotify Free"},
	}
	for _, c := range cases {
		if got := chooseWindowSignal(c.visible, c.hidden); got != c.want {
			t.Errorf("got %q want %q", got, c.want)
		}
	}
}
func TestMediaAdSignal(t *testing.T) {
	now := time.Now()
	ad := mediaSnapshot{Source: "Spotify.exe", Title: "Advertisement", Status: "Playing", received: now}
	if title, kind := detectionSignal("Spotify", true, false, ad, now); kind != "ad" || title != "Advertisement" {
		t.Fatalf("%q %q", title, kind)
	}
	for _, m := range []mediaSnapshot{{Source: "Other.exe", Title: "Advertisement", Status: "Playing", received: now}, {Source: "Spotify.exe", Title: "Advertisement", Status: "Playing", received: now.Add(-3 * time.Second)}, {Source: "Spotify.exe", Title: "Advertisement", Status: "Paused", received: now}, {Source: "Spotify.exe", Title: "Track", Artist: "Artist", Status: "Playing", received: now}} {
		if _, kind := detectionSignal("Spotify", true, false, m, now); kind == "ad" {
			t.Fatal("false positive", m.Source, m.Title, m.Status)
		}
	}
	if _, kind := detectionSignal("Artist - Track", true, false, ad, now); kind != "ad" {
		t.Fatal("fresh explicit media ad must not be masked by a track window")
	}
	if _, kind := detectionSignal("Advertisement", false, false, mediaSnapshot{}, now); kind != "ad" {
		t.Fatal("window fallback")
	}
}
func TestBridgeNeeded(t *testing.T) {
	if !mediaNeeded(false, true, true) || !mediaNeeded(true, false, false) || mediaNeeded(false, false, true) || mediaNeeded(false, true, false) {
		t.Fatal("background protection requires media observations; hidden inactive does not")
	}
}
