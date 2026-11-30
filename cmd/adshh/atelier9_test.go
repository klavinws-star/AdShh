package main

import (
	"testing"
	"time"
)

func TestPointerPressAndRelease(t *testing.T) {
	var p panelPointer
	p.begin(176, 412, true, mediaSnapshot{})
	if p.action != "play" {
		t.Fatal(p)
	}
	if a, _ := p.finish(238, 412, mediaSnapshot{}); a != "" {
		t.Fatal("release on another button", a)
	}
	p.begin(176, 412, false, mediaSnapshot{})
	if a, _ := p.finish(176, 412, mediaSnapshot{}); a != "" {
		t.Fatal("disabled control activated")
	}
	p.begin(176, 412, true, mediaSnapshot{})
	if a, _ := p.finish(176, 412, mediaSnapshot{}); a != "play" {
		t.Fatal(a)
	}
	if a, _ := p.finish(176, 412, mediaSnapshot{}); a != "" {
		t.Fatal("duplicate release")
	}
}
func TestPointerSliderDrag(t *testing.T) {
	var p panelPointer
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Duration: 240, Seek: true, received: time.Now()}
	p.begin(seekBar.x, seekBar.y, true, m)
	p.move(seekBar.x + seekBar.w/2)
	if v, ok := p.preview("seek"); !ok || v != .5 {
		t.Fatal(v, ok)
	}
	if a, v := p.finish(999, 100, m); a != "seek" || v != 1 {
		t.Fatal(a, v)
	}
	if _, ok := p.preview("seek"); ok {
		t.Fatal("preview remains")
	}
	p.begin(volumeBar.x, volumeBar.y, true, m)
	if a, v := p.finish(-50, 400, m); a != "volume" || v != 0 {
		t.Fatal(a, v)
	}
}
func TestSeekDragTrackChange(t *testing.T) {
	var p panelPointer
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Artist: "Artist", Duration: 100, Seek: true, received: time.Now()}
	p.begin(seekBar.x, seekBar.y, true, m)
	m.Title = "Other"
	if a, _ := p.finish(100, seekBar.y, m); a != "" {
		t.Fatal("seek applied to new track")
	}
	p.begin(seekBar.x, seekBar.y, true, m)
	p.cancel()
	if a, _ := p.finish(100, seekBar.y, m); a != "" {
		t.Fatal("cancelled gesture")
	}
	p.begin(seekBar.x, seekBar.y, true, m)
	m.Seek = false
	if a, _ := p.finish(100, seekBar.y, m); a != "" {
		t.Fatal("seek disabled mid-gesture")
	}
}
func TestControlAvailability(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", Title: "Song", Play: true, received: time.Now()}
	for _, a := range []string{"menu", "protection", "device", "play"} {
		if !panelAvailable(a, m, false) {
			t.Fatal(a)
		}
	}
	for _, a := range []string{"", "seek", "volume", "next"} {
		if panelAvailable(a, m, false) {
			t.Fatal(a)
		}
	}
	if !panelAvailable("volume", m, true) {
		t.Fatal("volume")
	}
}
