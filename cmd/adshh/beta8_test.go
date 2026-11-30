package main

import (
	"math"
	"testing"
	"time"
)

func TestMetadataPollNeverRequestsArtwork(t *testing.T) {
	q := pollMediaRequest()
	if q.Action != "poll" || q.IncludeArt || q.Source != "" {
		t.Fatalf("artwork leaked into metadata poll: %+v", q)
	}
}
func TestSeekCaptionShowsReason(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Duration: 200, received: time.Now()}
	if got := seekCaption(m); got != "Перемотка недоступна" {
		t.Fatal(got)
	}
	m.Seek = true
	m.SeekResult = "declined"
	if got := seekCaption(m); got != "Spotify отклонил" {
		t.Fatal(got)
	}
	m.SeekResult = "accepted"
	if got := seekCaption(m); got != "" {
		t.Fatal(got)
	}
	m.Duration = math.Inf(1)
	if m.can("seek") {
		t.Fatal("infinite timeline must not be seekable")
	}
	if got := seekCaption(mediaSnapshot{}); got != "" {
		t.Fatal(got)
	}
}
