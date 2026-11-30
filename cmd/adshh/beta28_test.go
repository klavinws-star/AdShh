package main

import "testing"

func TestSaveContextOnlyAfterNoAction(t *testing.T) {
	for _, initial := range []string{"manual", "saved", "unconfirmed", "track-changed", "unavailable"} {
		calls := 0
		got := saveContextFallback(initial, func() bool { return true }, func() string { calls++; return "saved" })
		want, count := initial, 0
		if initial == "manual" {
			want, count = "saved", 1
		}
		if got != want || calls != count {
			t.Errorf("%s: %s (%d calls)", initial, got, calls)
		}
	}
}
func TestSaveContextRejectsChangedTrack(t *testing.T) {
	got := saveContextFallback("manual", func() bool { return false }, func() string { t.Fatal("context invoked on changed track"); return "saved" })
	if got != "track-changed" {
		t.Fatalf("got %s", got)
	}
}
func TestSaveContextNoMenuRemainsManual(t *testing.T) {
	got := saveContextFallback("manual", func() bool { return true }, func() string { return "fallback" })
	if got != "manual" {
		t.Fatalf("got %s", got)
	}
}
