package main

import "time"

// Pointer state belongs to the GUI thread. Sliders preview locally and commit
// only on release; seeking never follows a track change during a gesture.
type panelPointer struct {
	action string
	value  float64
	media  mediaSnapshot
}

func panelAvailable(a string, m mediaSnapshot, volumeOK bool) bool {
	switch a {
	case "menu", "protection", "device":
		return true
	case "volume":
		return volumeOK
	case "like":
		return canSaveTrack(m, time.Now())
	default:
		return m.can(a)
	}
}
func (p *panelPointer) begin(x, y int32, available bool, m mediaSnapshot) {
	p.cancel()
	if !available {
		return
	}
	p.action = atelierHit(x, y)
	if p.action == "seek" || p.action == "like" {
		p.media = m
		p.media.Art = ""
	}
	p.move(x)
}
func (p *panelPointer) move(x int32) {
	switch p.action {
	case "seek":
		p.value = seekBar.fraction(x)
	case "volume":
		p.value = volumeBar.fraction(x)
	}
}
func (p *panelPointer) preview(a string) (float64, bool) {
	return p.value, p.action == a && (a == "seek" || a == "volume")
}
func (p *panelPointer) finish(x, y int32, m mediaSnapshot) (string, float64) {
	defer p.cancel()
	a := p.action
	switch a {
	case "seek":
		if !m.can(a) || p.media.Source != m.Source || p.media.Title != m.Title || p.media.Artist != m.Artist {
			return "", 0
		}
		return a, seekBar.fraction(x)
	case "like":
		if atelierHit(x, y) == a && sameSaveTrack(p.media, m) && canSaveTrack(m, time.Now()) {
			return a, 0
		}
		return "", 0
	case "volume":
		return a, volumeBar.fraction(x)
	default:
		if a != "" && atelierHit(x, y) == a {
			return a, 0
		}
	}
	return "", 0
}
func (p *panelPointer) cancel() { *p = panelPointer{} }
