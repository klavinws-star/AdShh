package main

import "time"

// A bounded ring of local calendar days. Legacy lifetime totals are kept separately.
const dailyHistoryDays = 32

type dayStats struct {
	Day    int64  `json:"day,omitempty"`
	Blocks uint64 `json:"blocks,omitempty"`
	Millis uint64 `json:"millis,omitempty"`
}

func calendarDay(t time.Time) int64 {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}
func addSaturated(a, b uint64) uint64 {
	if b > ^uint64(0)-a {
		return ^uint64(0)
	}
	return a + b
}
func dailySlot(c *options, t time.Time) *dayStats {
	day := calendarDay(t)
	idx := int((day%dailyHistoryDays + dailyHistoryDays) % dailyHistoryDays)
	s := &c.Daily[idx]
	if s.Day != day {
		*s = dayStats{Day: day}
	}
	return s
}
func recordDailyBlock(c *options, t time.Time) {
	s := dailySlot(c, t)
	s.Blocks = addSaturated(s.Blocks, 1)
}
func recordDailyQuiet(c *options, end time.Time, d time.Duration) {
	if d <= 0 || d > 2*time.Second {
		return
	}
	start := end.Add(-d)
	if calendarDay(start) != calendarDay(end) {
		midnight := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location())
		before := midnight.Sub(start)
		if before > 0 && before <= d {
			s := dailySlot(c, start)
			s.Millis = addSaturated(s.Millis, uint64(before/time.Millisecond))
			d -= before
		}
	}
	s := dailySlot(c, end)
	s.Millis = addSaturated(s.Millis, uint64(d/time.Millisecond))
}
func periodStats(c options, now time.Time, days int) dayStats {
	day := calendarDay(now)
	out := dayStats{}
	if days < 1 {
		return out
	}
	if days > dailyHistoryDays {
		days = dailyHistoryDays
	}
	for _, s := range c.Daily {
		if s.Day <= day && s.Day > day-int64(days) {
			out.Blocks = addSaturated(out.Blocks, s.Blocks)
			out.Millis = addSaturated(out.Millis, s.Millis)
		}
	}
	return out
}
