package main

import "testing"

func TestSaveFlowRevealsAndRetriesOnlyKnownNoAction(t *testing.T) {
	calls, reveals := 0, 0
	got := saveTrackFlow(func() bool { return true }, func() string {
		calls++
		if calls == 1 {
			return "fallback"
		}
		return "saved"
	}, func() string { reveals++; return "ready" })
	if got != "saved" || calls != 2 || reveals != 1 {
		t.Fatalf("got %s, calls %d, reveals %d", got, calls, reveals)
	}
}
func TestSaveFlowNeverRetriesUncertainInvocation(t *testing.T) {
	for _, status := range []string{"unconfirmed", "saved", "track-changed", "error"} {
		calls := 0
		got := saveTrackFlow(func() bool { return true }, func() string { calls++; return status }, func() string { t.Fatal("unexpected reveal"); return "ready" })
		if got != status || calls != 1 {
			t.Fatalf("got %s, calls %d", got, calls)
		}
	}
}
func TestSaveFlowUnknownStateFallsBackToManual(t *testing.T) {
	got := saveTrackFlow(func() bool { return true }, func() string { return "fallback" }, func() string { return "ready" })
	if got != "manual" {
		t.Fatalf("got %s", got)
	}
}
func TestSaveFlowTrackChangesWhileRevealing(t *testing.T) {
	current := true
	calls := 0
	got := saveTrackFlow(func() bool { return current }, func() string { calls++; return "fallback" }, func() string { current = false; return "ready" })
	if got != "track-changed" || calls != 1 {
		t.Fatalf("got %s, calls %d", got, calls)
	}
}
