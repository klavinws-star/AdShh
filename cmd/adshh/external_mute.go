package main

import "sync/atomic"

const externalMuteStatus = "Звук выключен в Windows"

var externalMuteFlag atomic.Bool

// Only claim external mute if every active session has a verified muted state,
// and none is owned by us. Never automatically change that state.
func externalMute(active, known, muted, owned int) bool {
	return active > 0 && known == active && muted == active && owned == 0
}
