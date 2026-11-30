package main

import (
	"strings"
	"testing"
	"time"
)

func TestTraceIncludesSubsecondTransitions(t *testing.T) {
	var h traceHistory
	n := time.Date(2026, 11, 27, 1, 0, 0, 123000000, time.UTC)
	h.add(n, traceState{Result: "ad"})
	h.add(n.Add(47*time.Millisecond), traceState{Result: "ad", Held: 1})
	r := h.report()
	if !strings.Contains(r, "01:00:00.123Z") || !strings.Contains(r, "01:00:00.170Z") {
		t.Fatal(r)
	}
}

func TestProtectionRefreshLatencyBudget(t *testing.T) {
	if sessionInterval > 100*time.Millisecond {
		t.Fatalf("audio session refresh too slow: %s", sessionInterval)
	}
	if bridgePollDelay(true, 20*time.Millisecond) != 80*time.Millisecond {
		t.Fatal("active poll should target 100ms between starts")
	}
	if bridgePollDelay(true, 250*time.Millisecond) != 30*time.Millisecond {
		t.Fatal("slow query needs minimum rest")
	}
	if bridgePollDelay(false, 20*time.Millisecond) != 250*time.Millisecond {
		t.Fatal("idle bridge should retain original delay")
	}
}
func TestCapabilityChangeWakesAudioWithoutTrackChange(t *testing.T) {
	now := time.Unix(100, 0)
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Netflix", Artist: "Netflix", Status: "Playing", Duration: 30, Next: true, received: now}
	next := old
	next.Next = false
	next.received = now.Add(10 * time.Millisecond)
	if !mediaDetectionChanged(old, next, next.received) {
		t.Fatal("ad classification changed without title change")
	}
	same := next
	same.Position = 1
	same.received = now.Add(20 * time.Millisecond)
	if mediaDetectionChanged(next, same, same.received) {
		t.Fatal("position alone should not wake audio")
	}
}
