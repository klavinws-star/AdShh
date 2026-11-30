package main

import (
	"adshh/internal/audio"
	"testing"
	"time"
)

func TestQuietMeterOnlyCountsConfirmedContinuousIntervals(t *testing.T) {
	var m quietMeter
	start := time.Unix(100, 0)
	samples := []struct {
		offset time.Duration
		on     bool
		want   time.Duration
	}{
		{0, true, 0}, {100 * time.Millisecond, true, 100 * time.Millisecond}, {200 * time.Millisecond, false, 0},
		{300 * time.Millisecond, true, 0}, {400 * time.Millisecond, true, 100 * time.Millisecond},
		{time.Hour, true, 0}, {time.Hour + 100*time.Millisecond, true, 100 * time.Millisecond},
		{time.Hour - time.Second, true, 0},
	}
	for _, s := range samples {
		if got := m.observe(start.Add(s.offset), s.on); got != s.want {
			t.Errorf("at %s: %s want %s", s.offset, got, s.want)
		}
	}
}
func TestQuietDurationKeepsFractionAcrossBlocks(t *testing.T) {
	c := options{QuietSeconds: 73, QuietMillis: 700}
	addQuietDuration(&c, 450*time.Millisecond)
	if c.QuietSeconds != 74 || c.QuietMillis != 150 {
		t.Fatalf("got %+v", c)
	}
	addQuietDuration(&c, -time.Second)
	if c.QuietSeconds != 74 || c.QuietMillis != 150 {
		t.Fatal("negative duration changed totals")
	}
	c.QuietSeconds = ^uint64(0)
	c.QuietMillis = 900
	addQuietDuration(&c, time.Second)
	if c.QuietSeconds != ^uint64(0) || c.QuietMillis != 999 {
		t.Fatal("overflow")
	}
}
func TestRestoreAlreadyUnmutedDoesNotWrite(t *testing.T) {
	writes := 0
	if !audio.RestoreOwnedMute(func() (bool, bool) { return false, true }, func(bool) bool { writes++; return false }) || writes != 0 {
		t.Fatal("already restored session was written")
	}
}
func TestRestoreRequiresReadback(t *testing.T) {
	if audio.RestoreOwnedMute(func() (bool, bool) { return true, true }, func(bool) bool { return true }) {
		t.Fatal("write success alone isn't confirmed restoration")
	}
	muted := true
	if !audio.RestoreOwnedMute(func() (bool, bool) { return muted, true }, func(v bool) bool { muted = v; return true }) || muted {
		t.Fatal("restoration failed")
	}
}

func TestQuietFractionSettingsMigration(t *testing.T) {
	c, err := decodeSettings([]byte(`{"enabled":true,"muted_ads":370,"quiet_seconds":41220}`))
	if err != nil || c.Count != 370 || c.QuietSeconds != 41220 || c.QuietMillis != 0 {
		t.Fatal(c, err)
	}
	c.QuietMillis = 650
	p := t.TempDir() + "/settings.json"
	if err := writeSettings(p, c); err != nil {
		t.Fatal(err)
	}
	if got, source := readSettings(p); got != c || source != "primary" {
		t.Fatal(got, source)
	}
	for _, bad := range []string{`{"quiet_millis":1000}`, `{"quiet_millis":null}`} {
		if _, err := decodeSettings([]byte(bad)); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}
