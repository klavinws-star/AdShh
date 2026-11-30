package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
	"time"
)

func testArtwork(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b.Bytes())
}
func TestInvalidArtworkNotCached(t *testing.T) {
	now := time.Now()
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", received: now}
	incoming := old
	incoming.Art = "YWJj"
	incoming.ArtState = "ready"
	got := mergeBridgeSnapshot(old, incoming, now)
	if got.Art != "" || got.ArtState != "unsupported-image" {
		t.Fatalf("invalid artwork cached: %+v", got)
	}
}
func TestArtworkDoesNotCarryAcrossAlbum(t *testing.T) {
	now := time.Now()
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Album: "Original", Art: testArtwork(t), received: now}
	incoming := old
	incoming.Album = "Live"
	incoming.Art = ""
	got := mergeBridgeSnapshot(old, incoming, now)
	if got.Art != "" {
		t.Fatal("wrong album artwork retained")
	}
}
func TestIndependentArtworkRejectsLateAndInvalidResult(t *testing.T) {
	now := time.Now()
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Album: "Album", received: now}
	r := coverReply{Source: m.Source, Title: m.Title, Artist: m.Artist, Album: m.Album, Art: testArtwork(t), ArtState: "ready"}
	got, ok := applyCoverReply(m, r, now)
	if !ok || got.Art != r.Art || got.received != m.received {
		t.Fatal("valid image rejected or media timestamp modified")
	}
	r.Title = "old song"
	if _, ok := applyCoverReply(m, r, now); ok {
		t.Fatal("late image accepted")
	}
	r.Title = m.Title
	r.Art = "YWJj"
	got, ok = applyCoverReply(m, r, now)
	if !ok || got.Art != "" || got.ArtState != "unsupported-image" {
		t.Fatal("invalid image cached")
	}
	r.Art = testArtwork(t)
	if _, ok := applyCoverReply(m, r, now.Add(6*time.Second)); ok {
		t.Fatal("stale metadata accepted")
	}
}

func TestMetadataPollPreservesOnlySameTrackArtwork(t *testing.T) {
	now := time.Now()
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Album: "Original", Art: testArtwork(t), ArtState: "ready", received: now}
	incoming := mediaSnapshot{Source: old.Source, Title: old.Title, Artist: old.Artist, Album: old.Album, Position: 10}
	got := mergeBridgeSnapshot(old, incoming, now.Add(time.Second))
	if got.Art != old.Art || got.ArtState != "ready" || got.Position != 10 {
		t.Fatal("metadata poll lost artwork or position")
	}
	incoming.Artist = "Another"
	got = mergeBridgeSnapshot(old, incoming, now)
	if got.Art != "" {
		t.Fatal("art from previous artist")
	}
}
