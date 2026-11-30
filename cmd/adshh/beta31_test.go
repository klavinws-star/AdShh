package main

import (
	"adshh/internal/audio"
	recoverycore "adshh/internal/recovery"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyStatsSeparateLegacyAndSplitMidnight(t *testing.T) {
	c := options{Count: 123, QuietSeconds: 450}
	now := time.Date(2026, 11, 29, 0, 0, 0, 100000000, time.FixedZone("local", 3600))
	recordDailyBlock(&c, now.Add(-time.Hour))
	recordDailyBlock(&c, now)
	recordDailyQuiet(&c, now, 300*time.Millisecond)
	if c.Count != 123 || c.QuietSeconds != 450 {
		t.Fatal("daily history altered legacy totals")
	}
	if got := periodStats(c, now, 1); got.Blocks != 1 || got.Millis != 100 {
		t.Fatal(got)
	}
	if got := periodStats(c, now, 7); got.Blocks != 2 || got.Millis != 300 {
		t.Fatal(got)
	}
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := writeSettings(p, c); err != nil {
		t.Fatal(err)
	}
	if got, _ := readSettings(p); got != c {
		t.Fatal("history not preserved")
	}
}
func TestDailyStatsRollOverWithoutCountingOldOrFuture(t *testing.T) {
	var c options
	n := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	recordDailyBlock(&c, n.AddDate(0, 0, -32))
	recordDailyBlock(&c, n)
	recordDailyBlock(&c, n.AddDate(0, 0, 1))
	if got := periodStats(c, n, 30); got.Blocks != 1 {
		t.Fatal(got)
	}
}
func TestRecoveryJournalOnlyExactSessionAndPID(t *testing.T) {
	j := recoverycore.NewJournal()
	j.Record("endpoint/session", 42)
	if !j.Matches("endpoint/session", 42) || j.Matches("endpoint/session", 43) || j.Matches("other/session", 42) {
		t.Fatal("incorrect ownership match")
	}
	p := filepath.Join(t.TempDir(), "recovery.json")
	if err := j.Flush(p); err != nil {
		t.Fatal(err)
	}
	got, err := recoverycore.ReadJournal(p)
	if err != nil || !got.Matches("endpoint/session", 42) {
		t.Fatal(err)
	}
	got.Forget("endpoint/session", 42)
	if err := got.Flush(p); err != nil {
		t.Fatal(err)
	}
	got, err = recoverycore.ReadJournal(p)
	if err != nil || got.Matches("endpoint/session", 42) {
		t.Fatal("restored session persisted", err)
	}
}
func TestMediaCommandAlbumIdentity(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Same title", Artist: "Same artist", Album: "Original"}
	q := newMediaRequest(m, "seek", 0.8, time.Now())
	if q.Album != "Original" || q.Title != m.Title || q.Fraction != 0.8 {
		t.Fatal(q)
	}
}

func TestMuteReadbackBeforeClaimingSuccess(t *testing.T) {
	muted := false
	changed, confirmed := audio.MuteAndConfirm(func() (bool, bool) { return muted, true }, func(bool) bool { return true })
	if !changed || confirmed {
		t.Fatal("claimed mute without readback")
	}
	changed, confirmed = audio.MuteAndConfirm(func() (bool, bool) { return muted, true }, func(v bool) bool { muted = v; return true })
	if !changed || !confirmed {
		t.Fatal("confirmed mute not recorded")
	}
	changed, confirmed = audio.MuteAndConfirm(func() (bool, bool) { return muted, true }, func(bool) bool { t.Fatal("already muted session written"); return false })
	if changed || !confirmed {
		t.Fatal("user mute falsely owned")
	}
}
func TestSavedStateExpiresAndIsTrackBound(t *testing.T) {
	n := time.Now()
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Album: "Record"}
	if !saveResultVisible(m, m, "saved", n, n.Add(time.Second)) || saveResultVisible(m, m, "saved", n, n.Add(20*time.Second)) {
		t.Fatal("stale liked state")
	}
	a := m
	a.Album = "Other"
	if saveResultVisible(a, m, "saved", n, n) {
		t.Fatal("wrong track liked")
	}
}

func TestDailyQuietAtExactMidnight(t *testing.T) {
	var c options
	n := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	recordDailyQuiet(&c, n, 250*time.Millisecond)
	if got := periodStats(c, n, 1); got.Millis != 0 {
		t.Fatal(got)
	}
	if got := periodStats(c, n, 2); got.Millis != 250 {
		t.Fatal(got)
	}
}
func TestStatsRecoveryMenuRows(t *testing.T) {
	rows := dashboardMenuRows(atelierMenuRows(true, true, true, "Playing", "1", true, true))
	for _, id := range []uint16{111, 112} {
		found := false
		for i, r := range rows {
			if r.id == id {
				b := menuLayout(rows)[i]
				found = menuHit(rows, b.L+1, b.T+1) == id
			}
		}
		if !found {
			t.Fatal("missing actionable row", id)
		}
	}
}
