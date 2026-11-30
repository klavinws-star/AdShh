package main

import (
	"fmt"
	"math"
	"time"
)

func quietTotal(saved uint64, since, now time.Time) uint64 {
	if since.IsZero() || now.Before(since) {
		return saved
	}
	elapsed := uint64(now.Sub(since) / time.Second)
	if elapsed > ^uint64(0)-saved {
		return ^uint64(0)
	}
	return saved + elapsed
}

// An unsuccessful query must never refresh the timestamp of prior metadata.
// A successful query returning no Spotify session invalidates it immediately.
func mergeBridgeSnapshot(old, incoming mediaSnapshot, now time.Time) mediaSnapshot {
	if incoming.BridgeError {
		return old
	}
	if !spotifySource(incoming.Source) {
		return mediaSnapshot{}
	}
	if incoming.Art != "" {
		if _, state := decodeCover(incoming.Art); state != "ready" {
			incoming.Art, incoming.ArtState = "", state
		}
	}
	if sameCoverTrack(old, incoming) {
		if incoming.Art == "" {
			incoming.Art = old.Art
			if incoming.ArtState == "" {
				incoming.ArtState = old.ArtState
			}
		}
		if incoming.SeekResult == "" {
			incoming.SeekResult = old.SeekResult
		}
	}
	incoming.received = now
	return incoming
}

func volumePercent(v float64, available bool) string {
	if !available || math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	return fmt.Sprintf("%d%%", int(math.Round(100*math.Max(0, math.Min(1, v)))))
}
