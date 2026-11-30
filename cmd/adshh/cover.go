package main

import "time"

type coverReply struct {
	Source, Title, Artist, Album, Art, ArtState, Detail string
}

func sameCoverTrack(a, b mediaSnapshot) bool {
	return a.Source == b.Source && a.Title == b.Title && a.Artist == b.Artist && a.Album == b.Album
}
func (r coverReply) track() mediaSnapshot {
	return mediaSnapshot{Source: r.Source, Title: r.Title, Artist: r.Artist, Album: r.Album}
}
func validateCoverReply(r coverReply) coverReply {
	if r.Art != "" {
		_, state := decodeCover(r.Art)
		r.ArtState = state
		if state != "ready" {
			r.Art = ""
		}
	} else if r.ArtState == "ready" {
		r.ArtState = "empty-stream"
	}
	return r
}
func applyValidatedCover(m mediaSnapshot, r coverReply, now time.Time) (mediaSnapshot, bool) {
	if !m.freshAt(now) || m.Title == "" || !sameCoverTrack(m, r.track()) {
		return m, false
	}
	m.ArtState = r.ArtState
	if r.Art != "" {
		m.Art = r.Art
	}
	return m, true
}
func applyCoverReply(m mediaSnapshot, r coverReply, now time.Time) (mediaSnapshot, bool) {
	return applyValidatedCover(m, validateCoverReply(r), now)
}

// A valid reply must belong to the requested media identity. An absent
// thumbnail cannot be fixed by invoking another decoder on the same source.
func shouldTryCoverFallback(m mediaSnapshot, r coverReply) bool {
	if !sameCoverTrack(m, r.track()) {
		return true
	}
	return r.Art == "" && r.ArtState != "no-thumbnail"
}

// Prefer successful, matching images; retain a specific failure from the
// original request rather than replacing it with an anonymous worker error.
func preferCoverReply(m mediaSnapshot, first, fallback coverReply) coverReply {
	if sameCoverTrack(m, fallback.track()) && fallback.Art != "" {
		return fallback
	}
	if sameCoverTrack(m, first.track()) && first.Art != "" {
		return first
	}
	if sameCoverTrack(m, fallback.track()) && fallback.ArtState != "" {
		return fallback
	}
	if sameCoverTrack(m, first.track()) && first.ArtState != "" {
		return first
	}
	if fallback.Source == "" && fallback.Art == "" {
		return fallback
	}
	if first.Source == "" && first.Art == "" {
		return first
	}
	return coverReply{ArtState: "track-changed"}
}
