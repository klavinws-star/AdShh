package main

import (
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMascotAdOnceAndReturn(t *testing.T) {
	var a mascotMotion
	now := time.Unix(100, 0)
	if f := a.sample(true, false, true, false, now); f.clip != "idle" {
		t.Fatal(f)
	}
	if f := a.sample(true, true, false, false, now.Add(time.Second)); f != (mascotFrame{"ad", 0}) {
		t.Fatal(f)
	}
	if f := a.sample(true, true, false, false, now.Add(4*time.Second)); f.clip != "idle" {
		t.Fatal("ad repeated", f)
	}
	a.sample(true, false, true, false, now.Add(5*time.Second))
	if f := a.sample(true, true, false, false, now.Add(6*time.Second)); f.clip != "ad" {
		t.Fatal("new ad not animated", f)
	}
}
func TestMascotSleepAndWake(t *testing.T) {
	var a mascotMotion
	now := time.Unix(100, 0)
	a.sample(true, false, true, false, now)
	a.sample(true, false, false, true, now.Add(time.Second))
	if f := a.sample(true, false, false, true, now.Add(20*time.Second)); f.clip != "idle" {
		t.Fatal(f)
	}
	if f := a.sample(true, false, false, true, now.Add(21*time.Second)); f != (mascotFrame{"sleep", 0}) {
		t.Fatal(f)
	}
	if f := a.sample(true, false, false, true, now.Add(30*time.Second)); f.clip != "sleep" || f.index < 12 {
		t.Fatal("sleep restarts", f)
	}
	if f := a.sample(true, false, true, false, now.Add(31*time.Second)); f != (mascotFrame{"wake", 0}) {
		t.Fatal(f)
	}
	if f := a.sample(true, false, true, false, now.Add(35*time.Second)); f.clip != "idle" {
		t.Fatal(f)
	}
	if f := a.sample(false, false, true, false, now.Add(36*time.Second)); f.clip != "" {
		t.Fatal(f)
	}
}
func TestMascotMenuAndPreference(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	c, _ := readSettings(p)
	if c.MascotOff {
		t.Fatal("default off")
	}
	c.MascotOff = true
	if err := writeSettings(p, c); err != nil {
		t.Fatal(err)
	}
	c, _ = readSettings(p)
	if !c.MascotOff {
		t.Fatal("lost preference")
	}
	for _, on := range []bool{true, false} {
		rows := dashboardMenuRows(atelierMenuRows(true, true, true, "Playing", "1", true, on))
		found := false
		for i, r := range rows {
			if r.id == 110 {
				found = true
				if r.checked != on || menuHit(rows, 20, menuLayout(rows)[i].T+1) != 110 {
					t.Fatal(r)
				}
			}
		}
		if !found {
			t.Fatal("missing setting")
		}
	}
}

func TestMascotFramesShipped(t *testing.T) {
	for _, clip := range []string{"idle", "ad", "sleep", "wake"} {
		for i := 0; i < 16; i++ {
			p := fmt.Sprintf("assets/atelier/mascot/%s-%02d.jpg", clip, i)
			f, err := os.Open(p)
			if err != nil {
				t.Fatal(err)
			}
			c, err := jpeg.DecodeConfig(f)
			f.Close()
			if err != nil || c.Width != 704 || c.Height != 304 {
				t.Fatal(p, c, err)
			}
		}
	}
}
