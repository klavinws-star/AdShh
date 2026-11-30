package main

import (
	"testing"
	"time"
)

func TestOriginalAdvertiserWindowNotDiscarded(t *testing.T) {
	for _, windows := range [][]string{{"Spotify", "Netflix"}, {"Netflix", "Spotify"}, {"Spotify Premium", "Brand Audio"}, {"Spotify", "Settings", "Advertiser"}} {
		title := chooseTitle(windows)
		if classifyWithMode(title, true, true) != "ad" {
			t.Errorf("original detector would see advertiser in %q, selected %q", windows, title)
		}
		if classifyWithMode(title, true, false) == "ad" {
			t.Errorf("balanced mode should remain conservative: %q", title)
		}
	}
}
func TestClassicConsecutiveAdsWithUnavailableMedia(t *testing.T) {
	now := time.Unix(100, 0)
	g := muteGate{classic: true}
	step := func(ms int, titles []string, seen, want bool) {
		t.Helper()
		at := now.Add(time.Duration(ms) * time.Millisecond)
		title, kind := detectionSignal(chooseTitle(titles), seen, true, mediaSnapshot{}, at)
		if got := g.update(at, title, kind, true, true, true); got != want {
			t.Errorf("%d %q %s: mute=%t want %t", ms, title, kind, got, want)
		}
	}
	step(0, []string{"Artist - Track", "Spotify"}, false, false)
	step(10, []string{"Spotify", "Netflix"}, true, true)
	step(60, []string{"Spotify", "Netflix"}, true, true)
	step(1000, []string{"Spotify", "Second advertiser"}, true, true)
	step(2000, []string{"Spotify", "Third advertiser"}, true, true)
	step(3000, []string{"Artist - Next track", "Spotify"}, true, false)
}
func TestOriginalModeRestoredForExistingSettings(t *testing.T) {
	c, err := decodeSettings([]byte(`{"enabled":true,"muted_ads":23,"quiet_seconds":50,"compatibility_mode":false}`))
	if err != nil {
		t.Fatal(err)
	}
	c = migrateDetectionMode(c)
	if !c.Compatibility || c.Count != 23 || c.QuietSeconds != 50 || !c.Enabled || !c.DetectionModeSet {
		t.Fatalf("migration lost state: %+v", c)
	}
	c.Compatibility = false
	if migrateDetectionMode(c).Compatibility {
		t.Fatal("explicit balanced selection must persist")
	}
	if !migrateDetectionMode(options{Enabled: true}).Compatibility {
		t.Fatal("fresh install must use original behavior")
	}
}

func TestClassicAdBreakSurvivesBriefMetadataGap(t *testing.T) {
	now := time.Unix(100, 0)
	var g muteGate
	g.classic = true
	if !g.update(now, "Advertisement", "ad", true, true, true) {
		t.Fatal("explicit ad not muted")
	}
	// A neutral title and unskippable stale metadata cannot positively confirm a song.
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Previous song", Artist: "Artist", Status: "Playing", Duration: 180, received: now.Add(time.Second)}
	title, kind := detectionSignal("Spotify", true, true, m, m.received)
	if kind != "unknown" {
		t.Errorf("uncertain metadata ended ad break: %q", kind)
	}
	if !g.update(now.Add(time.Second), title, kind, true, true, true) {
		t.Error("mute released during metadata gap")
	}
	if !g.update(now.Add(3*time.Second), "Spotify", "unknown", true, true, true) {
		t.Error("classic grace shorter than original")
	}
	if g.update(now.Add(6*time.Second), "Spotify", "unknown", true, true, true) {
		t.Error("mute held indefinitely")
	}
}
