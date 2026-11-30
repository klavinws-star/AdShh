package main

import (
	"testing"
	"time"
)

func TestPanelMotionToggleStartsAtCurrentPositionAndSettles(t *testing.T) {
	now := time.Unix(100, 0)
	var a panelMotion
	if f := a.sample(false, "", now); f.toggle != 0 || f.active {
		t.Fatal(f)
	}
	if f := a.sample(true, "", now); f.toggle != 0 || !f.active {
		t.Fatal(f)
	}
	mid := a.sample(true, "", now.Add(90*time.Millisecond))
	if mid.toggle <= 0 || mid.toggle >= 1 || !mid.active {
		t.Fatal(mid)
	}
	end := a.sample(true, "", now.Add(200*time.Millisecond))
	if end.toggle != 1 || end.active {
		t.Fatal(end)
	}
}
func TestPanelMotionReversalDoesNotJump(t *testing.T) {
	now := time.Unix(100, 0)
	var a panelMotion
	a.sample(false, "", now)
	a.sample(true, "", now)
	mid := a.sample(true, "", now.Add(70*time.Millisecond))
	rev := a.sample(false, "", now.Add(70*time.Millisecond))
	if mid.toggle != rev.toggle {
		t.Fatal(mid, rev)
	}
	if f := a.sample(false, "", now.Add(300*time.Millisecond)); f.toggle != 0 || f.active {
		t.Fatal(f)
	}
}
func TestPanelMotionCoverRevealDoesNotRestartOnRepeatedPoll(t *testing.T) {
	now := time.Unix(100, 0)
	var a panelMotion
	if f := a.sample(true, "old", now); f.shade != 0 {
		t.Fatal(f)
	}
	start := a.sample(true, "new", now.Add(time.Second))
	if start.shade != 160 || !start.active {
		t.Fatal(start)
	}
	mid := a.sample(true, "new", now.Add(1100*time.Millisecond))
	if mid.shade == 0 || mid.shade >= 160 {
		t.Fatal(mid)
	}
	end := a.sample(true, "new", now.Add(1300*time.Millisecond))
	if end.shade != 0 || end.active {
		t.Fatal(end)
	}
	if f := a.sample(true, "", now.Add(1400*time.Millisecond)); f.shade != 0 || f.active {
		t.Fatal(f)
	}
}
