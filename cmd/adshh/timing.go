package main

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	pollInterval        = 40 * time.Millisecond
	processInterval     = 800 * time.Millisecond
	sessionInterval     = 100 * time.Millisecond
	ambiguousDelay      = 40 * time.Millisecond
	unknownGrace        = 1500 * time.Millisecond
	classicUnknownGrace = 3750 * time.Millisecond
)

func explicitAd(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	// Exact observed promotional title, not a generic substring.
	if strings.TrimRight(t, ".!?") == "hör musik ohne werbepausen" {
		return true
	}
	for _, prefix := range []string{"advertisement", "реклама", "объявление", "anzeige", "werbung", "publicité", "publicidad", "pubblicità", "advertentie", "anúncio", "reklama", "reklam", "広告", "广告", "광고"} {
		if t == prefix {
			return true
		}
		if strings.HasPrefix(t, prefix) {
			r, _ := utf8.DecodeRuneInString(t[len(prefix):])
			if unicode.IsSpace(r) || strings.ContainsRune(":-–—·", r) {
				return true
			}
		}
	}
	return false
}

// All timing is wall-clock based, so a burst of native events cannot count as
// several independent confirmations. Explicit ads require no debounce.
type muteGate struct {
	classic   bool
	candidate string
	since     time.Time
	muted     bool
}

func (g *muteGate) update(now time.Time, title, kind string, enabled, found, active bool) bool {
	if !enabled || !found {
		*g = muteGate{}
		return false
	}
	candidate := kind
	if kind == "ad" {
		candidate += ":" + title
	}
	if candidate != g.candidate {
		g.candidate = candidate
		g.since = now
	}
	switch kind {
	case "music":
		g.muted = false
	case "ad":
		if explicitAd(title) || (active && (g.classic || now.Sub(g.since) >= ambiguousDelay)) {
			g.muted = true
		}
	case "unknown":
		grace := unknownGrace
		if g.classic && active {
			grace = classicUnknownGrace
		}
		if now.Sub(g.since) >= grace {
			g.muted = false
		}
	}
	return g.muted
}

// Slow down when there is no Spotify process, while keeping title events as a
// fast wakeup and restoring immediately when the user disables protection.
func nextPoll(found, enabled, restoring bool) time.Duration {
	if restoring {
		return pollInterval
	}
	if !found || !enabled {
		return 500 * time.Millisecond
	}
	return pollInterval
}
