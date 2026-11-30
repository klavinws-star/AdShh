package main

import (
	"math"
	"testing"
)

func TestAdaptiveTypography(t *testing.T) {
	for _, c := range []struct {
		width float32
		want  int32
	}{{150, 16}, {125, 15}, {100, 12}, {1, 12}} {
		got := fitTypeSize(16, 12, c.width, func(n int32) float32 { return float32(n) * 8 })
		if got != c.want {
			t.Fatalf("width %v: got %d want %d", c.width, got, c.want)
		}
	}
	if fitTypeSize(15, 12, 120, func(int32) float32 { return float32(math.NaN()) }) != 15 {
		t.Fatal("measurement error must preserve preferred font")
	}
}
func TestSingleLineMetadata(t *testing.T) {
	if got := singleLineMetadata("  Мэйби\n\tБэйби\x00 — 🎵  "); got != "Мэйби Бэйби — 🎵" {
		t.Fatal(got)
	}
	if got := singleLineMetadata("夜に駆ける"); got != "夜に駆ける" {
		t.Fatal(got)
	}
}
func TestGroupedStat(t *testing.T) {
	for _, c := range []struct {
		n    uint64
		want string
	}{{0, "0"}, {367, "367"}, {1000, "1\u202f000"}, {1234567, "1\u202f234\u202f567"}, {18446744073709551615, "18\u202f446\u202f744\u202f073\u202f709\u202f551\u202f615"}} {
		if got := groupedStat(c.n); got != c.want {
			t.Fatalf("%d: %q", c.n, got)
		}
	}
}
func TestTrackStateLabel(t *testing.T) {
	for _, c := range []struct {
		status string
		want   string
	}{{"Playing", "Сейчас играет"}, {"Paused", "На паузе"}, {"Stopped", "Воспроизведение остановлено"}, {"", "Spotify"}} {
		if got := trackStateLabel(c.status); got != c.want {
			t.Fatal(got)
		}
	}
}
