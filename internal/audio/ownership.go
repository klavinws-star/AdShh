package audio

// Restore only sessions owned by AdShh; verify mixer readback before releasing ownership.
func RestoreOwnedMute(get func() (bool, bool), set func(bool) bool) bool {
	if muted, ok := get(); ok && !muted {
		return true
	}
	if !set(false) {
		return false
	}
	muted, ok := get()
	return ok && !muted
}

// An already muted session is not owned by AdShh. Confirm the result after a write.
func MuteAndConfirm(get func() (bool, bool), set func(bool) bool) (changed, confirmed bool) {
	muted, ok := get()
	if !ok {
		return false, false
	}
	if muted {
		return false, true
	}
	if !set(true) {
		return false, false
	}
	muted, ok = get()
	return true, ok && muted
}
