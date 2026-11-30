package main

import (
	_ "embed"
	"sync/atomic"
	"syscall"
	"unsafe"
)

//go:embed assets/ad-start.wav
var adCueWAV []byte
var adCueBusy atomic.Bool
var playAdCue = syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW")

// Only the already-successful adActive transition calls this. The synchronous
// WinMM operation runs off the audio worker; no default beep on failure.
func queueAdCue() {
	if !adCueBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer adCueBusy.Store(false)
		app.mu.Lock()
		enabled := app.cfg.Enabled && !app.cfg.AdCueOff
		app.mu.Unlock()
		if !enabled || !app.running.Load() || len(adCueWAV) == 0 {
			return
		}
		if playAdCue.Find() != nil {
			return
		}
		playAdCue.Call(uintptr(unsafe.Pointer(&adCueWAV[0])), 0, 0x0004|0x0002|0x0010) // MEMORY | NODEFAULT | NOSTOP; synchronous
	}()
}
