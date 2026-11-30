package main

import "time"

type mediaRequest struct {
	Action, Source, Title, Artist, Album string
	Fraction                             float64
	IncludeArt                           bool
	Issued                               time.Time `json:"-"`
}

// The metadata bridge never requests artwork: a separate worker owns it.
func pollMediaRequest() mediaRequest { return mediaRequest{Action: "poll"} }

func seekCaption(m mediaSnapshot) string {
	if !m.fresh() || m.Title == "" {
		return ""
	}
	if !m.can("seek") {
		return "Перемотка недоступна"
	}
	switch m.SeekResult {
	case "declined":
		return "Spotify отклонил"
	case "unsupported":
		return "Перемотка недоступна"
	case "invalid-timeline", "command-error":
		return "Ошибка перемотки"
	case "track-changed":
		return "Трек изменился"
	}
	return ""
}

// A command explicitly requested in the panel remains eligible for dispatch
// after dismissal. Its track identity and age are still checked separately.
func mediaNeededForWork(visible, enabled, found bool, pending int) bool {
	return mediaNeeded(visible, enabled, found) || pending > 0
}

func newMediaRequest(m mediaSnapshot, action string, fraction float64, now time.Time) mediaRequest {
	return mediaRequest{Action: action, Source: m.Source, Title: m.Title, Artist: m.Artist, Album: m.Album, Fraction: fraction, Issued: now}
}
