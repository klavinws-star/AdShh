package main

import (
	"strings"
	"time"
)

func classifyTitle(title string, musicSeen bool) string {
	return classifyWithMode(title, musicSeen, false)
}

// Balanced mode never treats arbitrary window titles as ads. Compatibility mode
// retains the older heuristic for clients that display only an advertiser name.
func classifyWithMode(title string, musicSeen, compatibility bool) string {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return "unknown"
	}
	if explicitAd(t) {
		return "ad"
	}
	switch t {
	case "spotify free":
		if musicSeen {
			return "ad"
		}
		return "unknown"
	case "spotify", "spotify premium", "your library", "ваша медиатека", "home", "главная", "search", "поиск", "settings", "настройки", "spotify settings", "spotify — settings":
		return "unknown"
	}
	if strings.Contains(t, " - ") || strings.Contains(t, " — ") || strings.Contains(t, " – ") {
		return "music"
	}
	if compatibility && musicSeen {
		return "ad"
	}
	return "unknown"
}

// Explicit ad indicators outrank stale music windows. In the absence of an
// explicit indicator, prefer a normal track over an ambiguous title.
func chooseTitle(titles []string) string {
	for _, t := range titles {
		if explicitAd(t) {
			return t
		}
	}
	for _, t := range titles {
		if classifyTitle(t, false) == "music" {
			return t
		}
	}
	for _, t := range titles {
		if strings.EqualFold(strings.TrimSpace(t), "Spotify Free") {
			return t
		}
	}
	// Keep the original 1.4 RC title ranking: an advertiser-only title
	// must not be hidden by a generic Spotify window. The selected title
	// remains unknown in balanced mode; only classic mode can mute it.
	for _, t := range titles {
		if classifyWithMode(t, true, true) == "ad" {
			return t
		}
	}
	for _, t := range titles {
		if strings.EqualFold(strings.TrimSpace(t), "Spotify") || strings.EqualFold(strings.TrimSpace(t), "Spotify Premium") {
			return t
		}
	}
	if len(titles) > 0 {
		return titles[0]
	}
	return ""
}

// A minimized or tray-hidden client may expose its playback title on a hidden
// top-level window. Prefer a meaningful visible title over hidden stale titles.
func chooseWindowSignal(visible, hidden []string) string {
	v := chooseTitle(visible)
	if classifyTitle(v, true) != "unknown" {
		return v
	}
	h := chooseTitle(hidden)
	if v == "" {
		return h
	}
	// Preserve advertiser-only visible titles for the compatibility mode.
	if explicitAd(h) {
		return h
	}
	if strings.EqualFold(strings.TrimSpace(v), "Spotify") && strings.EqualFold(strings.TrimSpace(h), "Spotify Free") {
		return h
	}
	return v
}

// Only recent, playing metadata from Spotify may influence detection.
func mediaSignal(m mediaSnapshot, now time.Time) string {
	age := now.Sub(m.received)
	if !spotifySource(m.Source) || m.received.IsZero() || age < 0 || age > 1500*time.Millisecond || !strings.EqualFold(m.Status, "Playing") {
		return "unavailable"
	}
	if explicitAd(m.Title) || explicitAd(m.Artist) || (strings.EqualFold(strings.TrimSpace(m.Title), "Ad") && strings.TrimSpace(m.Artist) == "") {
		return "ad"
	}
	// A branded Spotify promotion is not a normal music track. Require the
	// brand AND a known promotional phrase, never the brand by itself.
	if strings.EqualFold(strings.TrimSpace(m.Artist), "Spotify") {
		t := strings.ToLower(strings.Trim(strings.TrimSpace(m.Title), ".!?"))
		switch t {
		case "reklamfri musik", "ad-free music", "music without ads", "музыка без рекламы", "ad":
			return "promo"
		}
		return "unknown"
	}
	// Spotify can expose a commercial as ordinary title/artist metadata.
	// Require the short, unskippable, self-branded profile; Netflix is the
	// observed advertiser, whose seek capability may vary by client.
	name := strings.TrimSpace(m.Title)
	if name != "" && strings.EqualFold(name, strings.TrimSpace(m.Artist)) &&
		m.Duration >= 5 && m.Duration <= 90 && !m.Next && !m.Previous &&
		(!m.Seek || strings.EqualFold(name, "Netflix")) {
		return "branded-ad"
	}
	if strings.TrimSpace(m.Title) != "" && strings.TrimSpace(m.Artist) != "" && m.Duration > 0 {
		return "music"
	}
	return "unknown"
}

func detectionSignal(window string, seen, compatibility bool, m mediaSnapshot, now time.Time) (string, string) {
	kind := classifyWithMode(window, seen, compatibility)
	ms := mediaSignal(m, now)
	if explicitAd(window) {
		return window, "ad"
	}
	// Explicit, recent playback metadata outranks a stale track window.
	if ms == "promo" || ms == "ad" || ms == "branded-ad" {
		return "Advertisement", "ad"
	}
	// A generic unknown window can be resolved using playback metadata.
	// Keep the established Spotify Free transition heuristic, since media
	// metadata may still describe the preceding song.
	if ms == "music" && kind == "unknown" {
		// In classic mode, unskippable metadata alone is not proof that
		// music has resumed after an ad. Preserve the window-based fallback.
		if compatibility && seen && !m.Next && !m.Previous && !m.Seek {
			return window, "unknown"
		}
		return m.Title, "music"
	}
	if kind != "unknown" {
		return window, kind
	}
	return window, kind
}

func mediaNeeded(visible, enabled, found bool) bool { return visible || (enabled && found) }
