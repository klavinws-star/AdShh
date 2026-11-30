package main

import (
	"strings"
	"time"
)

// Only the current, fresh music track is eligible, never an ad or unknown media.
func canSaveTrack(m mediaSnapshot, now time.Time) bool {
	if !m.freshAt(now) || strings.TrimSpace(m.Title) == "" || strings.TrimSpace(m.Artist) == "" || m.Duration <= 0 {
		return false
	}
	if m.Status != "Playing" && m.Status != "Paused" {
		return false
	}
	return !explicitAd(m.Title) && !explicitAd(m.Artist) && (m.Next || m.Previous || m.Seek) && mediaSignal(m, now) != "branded-ad" && mediaSignal(m, now) != "promo"
}
func sameSaveTrack(a, b mediaSnapshot) bool {
	return a.Source == b.Source && a.Title == b.Title && a.Artist == b.Artist && a.Album == b.Album
}

// A shortcut must be sent only to a window identifying the same track.
func likeWindowTitle(title string, m mediaSnapshot) bool {
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	title = norm(title)
	a, t := norm(m.Artist), norm(m.Title)
	if a == "" || t == "" {
		return false
	}
	for _, sep := range []string{" - ", " — ", " – "} {
		if title == a+sep+t || title == t+sep+a {
			return true
		}
	}
	return false
}

// Retry only a known no-action outcome, after bringing the matching Spotify window into view.
// A possibly successful action is never repeated; no toggle shortcut is sent.
func saveTrackFlow(current func() bool, invoke func() string, reveal func() string) string {
	if !current() {
		return "track-changed"
	}
	result := invoke()
	if result != "fallback" {
		return result
	}
	if !current() {
		return "track-changed"
	}
	if r := reveal(); r != "ready" {
		return r
	}
	if !current() {
		return "track-changed"
	}
	result = invoke()
	if result == "fallback" {
		return "manual"
	}
	return result
}
func likeTargetCurrent(want, current mediaSnapshot, now time.Time, ad bool) bool {
	return !ad && sameSaveTrack(want, current) && canSaveTrack(current, now)
}

// A context menu is a separate, non-toggle route, only after both direct
// searches proved that they did not invoke anything.
func saveContextFallback(result string, current func() bool, invoke func() string) string {
	if result != "manual" {
		return result
	}
	if !current() {
		return "track-changed"
	}
	if r := invoke(); r != "fallback" {
		return r
	}
	return "manual"
}

// UI Automation can only confirm the state at a point in time, not track external changes.
func saveResultVisible(m, target mediaSnapshot, result string, completed, now time.Time) bool {
	if !sameSaveTrack(m, target) {
		return false
	}
	if result == "pending" {
		return true
	}
	age := now.Sub(completed)
	return !completed.IsZero() && age >= 0 && age < 15*time.Second
}
