package main

import "testing"

func TestFlyoutPlacement(t *testing.T) {
	for _, c := range []struct {
		name         string
		work, anchor box
		want         box
	}{
		{"bottom", box{0, 0, 1920, 1040}, box{1700, 1040, 1720, 1080}, box{1550, 764, 1870, 1032}},
		{"top", box{0, 40, 1920, 1080}, box{1700, 0, 1720, 40}, box{1550, 48, 1870, 316}},
		{"left negative", box{-1880, 0, 0, 1080}, box{-1920, 900, -1880, 920}, box{-1872, 776, -1552, 1044}},
		{"right", box{0, 0, 1880, 1080}, box{1880, 900, 1920, 920}, box{1552, 776, 1872, 1044}},
		{"overflow", box{0, 0, 800, 600}, box{770, 30, 790, 50}, box{472, 58, 792, 326}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := flyoutPlacement(c.work, c.anchor, 320, 268, 8)
			if got != c.want {
				t.Fatalf("got %+v want %+v", got, c.want)
			}
		})
	}
}
func TestFlyoutSmallScreen(t *testing.T) {
	w := box{0, 0, 300, 200}
	r := flyoutPlacement(w, box{260, 200, 280, 220}, 480, 402, 8)
	if r.L < 8 || r.T < 8 || r.R > 292 || r.B > 192 {
		t.Fatal(r)
	}
}
