package main

import "testing"

func TestRoomierPanelControls(t *testing.T) {
	for _, c := range []struct {
		x, y int32
		want string
	}{
		{176, 412, "play"}, {52, 412, "shuffle"}, {300, 412, "repeat"},
		{176, 367, "seek"}, {110, 470, "volume"}, {285, 470, "device"},
		{176, 214, ""}, {176, 281, ""}, {176, 448, ""}, {176, 495, ""},
	} {
		if got := atelierHit(c.x, c.y); got != c.want {
			t.Errorf("(%d,%d) = %q; want %q", c.x, c.y, got, c.want)
		}
	}
}
