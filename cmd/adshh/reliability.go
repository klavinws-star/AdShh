package main

import "time"

// Count only intervals bounded by successful observations. Do not extrapolate
// across sleep, a stalled worker, a clock jump, or an unconfirmed mute.
type quietMeter struct {
	last      time.Time
	confirmed bool
}

func (m *quietMeter) observe(now time.Time, confirmed bool) time.Duration {
	d := now.Sub(m.last)
	valid := !m.last.IsZero() && m.confirmed && confirmed && d > 0 && d <= 2*time.Second
	m.last, m.confirmed = now, confirmed
	if valid {
		return d
	}
	return 0
}

func addQuietDuration(c *options, d time.Duration) {
	if d <= 0 {
		return
	}
	ms := uint64(d/time.Millisecond) + uint64(c.QuietMillis)
	seconds := ms / 1000
	if seconds > ^uint64(0)-c.QuietSeconds {
		c.QuietSeconds = ^uint64(0)
		c.QuietMillis = 999
		return
	}
	c.QuietSeconds += seconds
	c.QuietMillis = uint16(ms % 1000)
}
