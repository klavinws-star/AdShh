package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFreshExplicitMediaAdOverridesStaleMusicWindow(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Advertisement", Status: "Playing", received: now}
	title, kind := detectionSignal("Artist - Previous track", true, false, m, now)
	if kind != "ad" || !explicitAd(title) {
		t.Fatalf("fresh explicit ad ignored: %q %q", title, kind)
	}
}
func TestShortAdMarker(t *testing.T) {
	now := time.Unix(100, 0)
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Ad", Status: "Playing", received: now}
	_, kind := detectionSignal("Spotify", false, false, m, now)
	if kind != "ad" {
		t.Fatalf("standalone ad marker ignored: %q", kind)
	}
	m.Artist = "A musician"
	m.Duration = 180
	_, kind = detectionSignal("Spotify", false, false, m, now)
	if kind != "music" {
		t.Fatalf("track named Ad should remain music: %q", kind)
	}
}
func TestStableStartupCopy(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "Downloads", "beta7.exe")
	dst := filepath.Join(d, "local", "AdShh", "AdShh.exe")
	if err := os.MkdirAll(filepath.Dir(src), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("old version"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ensureStartupCopy(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("updated version"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ensureStartupCopy(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(dst); err != nil || string(b) != "updated version" {
		t.Fatalf("startup copy %q %v", b, err)
	}
	if err := ensureStartupCopy(dst, dst); err != nil {
		t.Fatal(err)
	}
}
func TestStartupCopyFailurePreservesExisting(t *testing.T) {
	d := t.TempDir()
	dst := filepath.Join(d, "AdShh.exe")
	if err := os.WriteFile(dst, []byte("working"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ensureStartupCopy(filepath.Join(d, "missing.exe"), dst); err == nil {
		t.Fatal("expected error")
	}
	if b, err := os.ReadFile(dst); err != nil || string(b) != "working" {
		t.Fatal("existing binary lost", err)
	}
}

func TestTraceHistoryDeduplicatesAndBounds(t *testing.T) {
	var history traceHistory
	start := time.Unix(100, 0)
	first := traceState{Window: "unknown", Media: "unavailable", Result: "unknown", Enabled: true}
	history.add(start, first)
	history.add(start.Add(time.Second), first)
	if len(history.entries) != 1 {
		t.Fatal("duplicate scan stored")
	}
	for i := 1; i <= 100; i++ {
		s := first
		s.Sessions = i
		history.add(start.Add(time.Duration(i)*time.Second), s)
	}
	if len(history.entries) != 64 || history.entries[0].State.Sessions != 37 || history.entries[63].State.Sessions != 100 {
		t.Fatal("trace must preserve newest 64 transitions")
	}
}
