package main

import (
	"testing"
	"time"
)

func TestCoverFallbackPreservesUsefulFailure(t *testing.T) {
	now := time.Now()
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Album: "Album", received: now}
	raw := coverReply{Source: m.Source, Title: m.Title, Artist: m.Artist, Album: m.Album, ArtState: "unsupported-image"}
	fallback := coverReply{ArtState: "worker-timeout"}
	r := preferCoverReply(m, raw, fallback)
	if r.ArtState != "unsupported-image" || r.Title != "Song" {
		t.Fatalf("lost specific error: %+v", r)
	}
	fallback = coverReply{Source: m.Source, Title: m.Title, Artist: m.Artist, Album: m.Album, Art: testArtwork(t), ArtState: "ready"}
	if got := preferCoverReply(m, raw, fallback); got.Art == "" {
		t.Fatal("valid fallback lost")
	}
	fallback.Title = "Other"
	if got := preferCoverReply(m, raw, fallback); got.Art != "" {
		t.Fatal("accepted image from different track")
	}
}
func TestCoverFallbackStopsOnMissingThumbnail(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song"}
	r := coverReply{Source: m.Source, Title: m.Title, ArtState: "no-thumbnail"}
	if shouldTryCoverFallback(m, r) {
		t.Fatal("unnecessary decoding fallback without thumbnail")
	}
	r.ArtState = "unsupported-image"
	if !shouldTryCoverFallback(m, r) {
		t.Fatal("unsupported raw image needs Windows decoder")
	}
	r.Art = testArtwork(t)
	r.ArtState = "ready"
	if shouldTryCoverFallback(m, r) {
		t.Fatal("already valid artwork")
	}
	r.Title = "Other"
	if !shouldTryCoverFallback(m, r) {
		t.Fatal("late response needs a new attempt")
	}
}
