package main

import (
	"fmt"
	"strings"
	"time"
)

// Diagnostic history deliberately omits window titles, artists and track names.
type traceState struct {
	Window, Media, Result                        string
	Sessions, Active, Held                       int
	Enabled, Compatibility, WantMute, MuteFailed bool
}
type traceEntry struct {
	At    time.Time
	State traceState
}
type traceHistory struct{ entries []traceEntry }

func (h *traceHistory) add(at time.Time, s traceState) {
	if n := len(h.entries); n > 0 && h.entries[n-1].State == s {
		return
	}
	if len(h.entries) == 64 {
		copy(h.entries, h.entries[1:])
		h.entries = h.entries[:63]
	}
	h.entries = append(h.entries, traceEntry{at, s})
}
func (h *traceHistory) report() string {
	var b strings.Builder
	for _, e := range h.entries {
		s := e.State
		fmt.Fprintf(&b, "%s window=%s media=%s decision=%s enabled=%t compat=%t mute=%t failed=%t sessions=%d active=%d owned=%d\n", e.At.Format("2006-01-02T15:04:05.000Z07:00"), s.Window, s.Media, s.Result, s.Enabled, s.Compatibility, s.WantMute, s.MuteFailed, s.Sessions, s.Active, s.Held)
	}
	return b.String()
}
