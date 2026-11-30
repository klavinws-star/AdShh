package main

import (
	"math"
	"runtime"
	"sync/atomic"
	"unsafe"
)

var volumeBits atomic.Uint32
var volumeAvailable atomic.Bool
var volumeRequests = make(chan float32, 1)

func volumeState() (float64, bool) {
	return float64(math.Float32frombits(volumeBits.Load())), volumeAvailable.Load() && runtime.GOARCH != "arm64"
}
func requestVolume(f float64) {
	_, ok := volumeState()
	if !ok {
		return
	}
	v := float32(math.Max(0, math.Min(1, f)))
	select {
	case <-volumeRequests:
	default:
	}
	select {
	case volumeRequests <- v:
	default:
	}
	wakeAudio()
}
func (s audioSession) getVolume() (float32, bool) {
	var f float32
	_, ok := comCall(s.vol, 4, uintptr(unsafe.Pointer(&f)))
	return f, ok && f >= 0 && f <= 1
}
func (s audioSession) setVolume(f float32) bool {
	if runtime.GOARCH == "arm64" {
		return false
	}
	_, ok := comCall(s.vol, 3, uintptr(math.Float32bits(f)), 0)
	return ok
}
func updateVolume(sessions []audioSession, pids map[uint32]bool, read bool) {
	var v float32
	change := false
	select {
	case v = <-volumeRequests:
		change = true
	default:
	}
	if change {
		for _, s := range sessions {
			if pids[s.pid] {
				s.setVolume(v)
			}
		}
		read = true
	}
	if !read {
		return
	}
	for _, s := range sessions {
		if pids[s.pid] && s.active {
			if f, ok := s.getVolume(); ok {
				volumeBits.Store(math.Float32bits(f))
				volumeAvailable.Store(true)
				return
			}
		}
	}
	for _, s := range sessions {
		if pids[s.pid] {
			if f, ok := s.getVolume(); ok {
				volumeBits.Store(math.Float32bits(f))
				volumeAvailable.Store(true)
				return
			}
		}
	}
	volumeAvailable.Store(false)
}
