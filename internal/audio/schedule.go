package audio

// A strong ad signal does not require the cached session to have been active
// at the last scan. Use it before enumerating devices; ambiguous titles still
// require active-session evidence. With no valid cache, enumerate first.
func SessionScanPlan(kind string, explicit, cached, active, due, onset, enabled bool) (before, after bool) {
	if kind != "ad" || !enabled {
		return due, false
	}
	if cached && (active || explicit) {
		return false, due || onset
	}
	return due || onset, false
}

func ScanPlan(kind string, explicit, cached, active, due, onset, enabled, owned bool) (bool, bool) {
	if owned && (kind == "music" || !enabled) {
		return false, due
	}
	return SessionScanPlan(kind, explicit, cached, active, due, onset, enabled)
}

func RestoreBeforeScan(due bool, restore, refresh func(), pending func() bool) {
	restore()
	if due {
		refresh()
		if pending() {
			restore()
		}
	}
}
