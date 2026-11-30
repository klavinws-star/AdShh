package main

import "testing"

func TestAiryLayoutHitRegions(t *testing.T) {
	for _, v := range []struct {
		x, y int32
		want string
	}{
		{314, 30, "menu"}, {28, 179, "protection"}, {51, 412, "shuffle"}, {176, 412, "play"}, {301, 412, "repeat"}, {176, 367, "seek"}, {110, 470, "volume"}, {285, 470, "device"},
		{14, 179, ""}, {176, 214, ""}, {176, 281, ""}, {176, 448, ""}, {176, 495, ""},
	} {
		if got := atelierHit(v.x, v.y); got != v.want {
			t.Errorf("(%d,%d): %q want %q", v.x, v.y, got, v.want)
		}
	}
}

func TestAiryLayoutBounds(t *testing.T) {
	for i, a := range atelierRegions {
		if a.x < 14 || a.y < 14 || a.x+a.w > baseW-14 || a.y+a.h > baseH-12 {
			t.Errorf("control too close to window edge: %+v", a)
		}
		for _, b := range atelierRegions[i+1:] {
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				t.Errorf("overlapping controls: %s %s", a.name, b.name)
			}
		}
	}
	for _, name := range []string{"shuffle", "previous", "play", "next", "repeat"} {
		r := playerRegion(name)
		if r.x < panelInset+10 || r.x+r.w > baseW-panelInset-10 || r.y+r.h > playerY+playerH-6 {
			t.Errorf("player padding: %+v", r)
		}
	}
	if footerY-(playerY+playerH) < 10 || baseH-(deviceRegion.y+deviceRegion.h) < 14 {
		t.Fatal("footer spacing")
	}
}
