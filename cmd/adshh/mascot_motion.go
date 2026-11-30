package main

import (
	"math"
	"time"
)

// UI-only state. No dependency from audio worker or detector.
type mascotFrame struct {
	clip  string
	index int
}
type mascotMotion struct {
	clip              string
	started, pausedAt time.Time
	wasAd             bool
	breathStarted     time.Time
}

const mascotFrameTime = 125 * time.Millisecond

func (a *mascotMotion) sample(on, ad, playing, paused bool, now time.Time) mascotFrame {
	if !on {
		*a = mascotMotion{}
		return mascotFrame{}
	}
	set := func(clip string) { a.clip = clip; a.started = now }
	if a.clip == "" {
		set("idle")
	}
	if paused && !ad {
		if a.pausedAt.IsZero() {
			a.pausedAt = now
		}
	} else {
		a.pausedAt = time.Time{}
	}
	if ad && !a.wasAd {
		set("ad")
	}
	a.wasAd = ad
	elapsed := func() int {
		n := int(now.Sub(a.started) / mascotFrameTime)
		if n < 0 {
			return 0
		}
		return n
	}
	if (a.clip == "ad" || a.clip == "wake") && elapsed() >= 16 {
		set("idle")
	}
	if a.clip == "sleep" && playing && !ad {
		set("wake")
	}
	if a.clip == "idle" && !a.pausedAt.IsZero() && now.Sub(a.pausedAt) >= 20*time.Second {
		set("sleep")
	}
	if a.clip == "sleep" && !paused && !playing && !ad {
		set("idle")
	}
	n := elapsed()
	switch a.clip {
	case "idle":
		n %= 16
	case "sleep":
		if n >= 16 {
			n = 12 + (n-12)%4
		}
	default:
		if n > 15 {
			n = 15
		}
	}
	return mascotFrame{a.clip, n}
}

func (a *mascotMotion) samplePresentation(on, ad, playing, paused, visible bool, now time.Time) mascotFrame {
	f := a.sample(on, ad, playing, paused, now)
	if !visible {
		return mascotFrame{}
	}
	return f
}

func (a *mascotMotion) sampleBreathingPresentation(on, ad, playing, paused, visible bool, now time.Time) mascotFrame {
	a.sample(on, ad, playing, paused, now)
	if !on {
		return mascotFrame{}
	}
	if a.breathStarted.IsZero() {
		a.breathStarted = now
	}
	if !visible {
		return mascotFrame{}
	}
	elapsed := now.Sub(a.breathStarted)
	if elapsed < 0 {
		elapsed = 0
	}
	phase := float64(elapsed%(4*time.Second)) / float64(4*time.Second)
	level := int(math.Round(32 * (1 - math.Cos(2*math.Pi*phase))))
	return mascotFrame{"breath", level}
}

// The approved loop contains 16 frames of 310 ms each, sampled by wall time.
func (a *mascotMotion) sampleApprovedPresentation(on, ad, playing, paused, visible bool, now time.Time) mascotFrame {
	a.sample(on, ad, playing, paused, now)
	if !on {
		return mascotFrame{}
	}
	if a.breathStarted.IsZero() {
		a.breathStarted = now
	}
	if !visible {
		return mascotFrame{}
	}
	elapsed := now.Sub(a.breathStarted)
	if elapsed < 0 {
		elapsed = 0
	}
	return mascotFrame{"approved-idle", int(elapsed/(310*time.Millisecond)) % 16}
}
