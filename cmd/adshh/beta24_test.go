package main

import (
	"image/gif"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestApprovedIdleUsesOriginalSequence(t *testing.T) {
	var a mascotMotion
	start := time.Unix(100, 0)
	for _, s := range []struct {
		ms          int
		on, visible bool
		want        mascotFrame
	}{
		{0, true, true, mascotFrame{"approved-idle", 0}},
		{309, true, true, mascotFrame{"approved-idle", 0}},
		{310, true, true, mascotFrame{"approved-idle", 1}},
		{4650, true, true, mascotFrame{"approved-idle", 15}},
		{4959, true, true, mascotFrame{"approved-idle", 15}},
		{4960, true, true, mascotFrame{"approved-idle", 0}},
		{5270, true, false, mascotFrame{}},
		{5580, true, true, mascotFrame{"approved-idle", 2}},
		{6000, false, true, mascotFrame{}},
		{9000, true, true, mascotFrame{"approved-idle", 0}},
	} {
		got := a.sampleApprovedPresentation(s.on, false, true, false, s.visible, start.Add(time.Duration(s.ms)*time.Millisecond))
		if got != s.want {
			t.Fatalf("at %dms: %+v != %+v", s.ms, got, s.want)
		}
	}
}
func TestApprovedIdleAssets(t *testing.T) {
	f, e := os.Open("assets/atelier/approved-idle.gif")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gif.DecodeAll(f)
	if e != nil {
		t.Fatal(e)
	}
	if len(g.Image) != 16 || g.LoopCount != 0 {
		t.Fatal("wrong source loop")
	}
	for _, d := range g.Delay {
		if d != 31 {
			t.Fatal("wrong frame timing", d)
		}
	}
	for _, p := range []string{"assets/atelier/approved-idle-0.png", "assets/atelier/approved-idle-1.png"} {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		c, e := png.DecodeConfig(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if c.Width != 1408 || c.Height != 1216 {
			t.Fatal(c)
		}
		info, e := os.Stat(p)
		if e != nil || info.Size() > 2<<20 {
			t.Fatal("atlas exceeds loader limit", p)
		}
	}
}
