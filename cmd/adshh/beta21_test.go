package main

import (
	"testing"
	"time"
)

func TestHiddenMascotDoesNotReplayAd(t *testing.T) {
	var a mascotMotion
	now := time.Unix(100, 0)
	a.samplePresentation(true, true, false, false, true, now)
	if f := a.samplePresentation(true, true, false, false, false, now.Add(time.Second)); f.clip != "" {
		t.Fatal("hidden returned artwork", f)
	}
	a.samplePresentation(true, true, false, false, false, now.Add(3*time.Second))
	if f := a.samplePresentation(true, true, false, false, true, now.Add(4*time.Second)); f.clip != "idle" {
		t.Fatal("reopened during same ad", f)
	}
}
func TestHiddenMascotTracksPauseAndWake(t *testing.T) {
	var a mascotMotion
	now := time.Unix(100, 0)
	a.samplePresentation(true, false, true, false, true, now)
	a.samplePresentation(true, false, false, true, false, now.Add(time.Second))
	a.samplePresentation(true, false, false, true, false, now.Add(21*time.Second))
	if f := a.samplePresentation(true, false, false, true, true, now.Add(25*time.Second)); f.clip != "sleep" || f.index < 12 {
		t.Fatal("should already be asleep", f)
	}
	a.samplePresentation(true, false, true, false, false, now.Add(26*time.Second))
	if f := a.samplePresentation(true, false, true, false, true, now.Add(29*time.Second)); f.clip != "idle" {
		t.Fatal("wake completed while hidden", f)
	}
}
