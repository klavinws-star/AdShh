package main

import "time"

// Active protection targets 100ms between metadata query starts, with a
// minimum rest to prevent a busy loop when the Windows query is slow.
func bridgePollDelay(protected bool, elapsed time.Duration) time.Duration {
	if !protected {
		return 250 * time.Millisecond
	}
	return max(30*time.Millisecond, 100*time.Millisecond-elapsed)
}

func mediaDetectionChanged(old, m mediaSnapshot, now time.Time) bool {
	return old.Source != m.Source || old.Title != m.Title || old.Artist != m.Artist || old.Status != m.Status || mediaSignal(old, now) != mediaSignal(m, now)
}
