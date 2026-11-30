package main

import (
	"math"
	"testing"
	"time"
)

func TestRestoringStatusBeta(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		label, tone := protectionVisual(enabled, true, true, "Восстанавливаем звук")
		if label != "Восстанавливаем звук" || tone != toneWarning {
			t.Errorf("enabled=%v: %s %v", enabled, label, tone)
		}
	}
}
func TestInvalidMediaFractionBeta(t *testing.T) {
	for _, m := range []mediaSnapshot{{Position: math.NaN(), Duration: 100}, {Position: 10, Duration: math.NaN()}, {Position: math.Inf(1), Duration: 100}, {Position: 10, Duration: math.Inf(1)}} {
		if m.fraction() != 0 {
			t.Errorf("invalid fraction: %v", m.fraction())
		}
	}
}
func TestFutureMediaBeta(t *testing.T) {
	m := mediaSnapshot{Source: "Spotify.exe", received: time.Now().Add(time.Hour)}
	if m.fresh() {
		t.Fatal("future timestamp accepted")
	}
}

func TestQuietTotalBeta(t *testing.T) {
	now := time.Now()
	if got := quietTotal(90, now.Add(-12*time.Second), now); got != 102 {
		t.Fatal(got)
	}
	if got := quietTotal(90, time.Time{}, now); got != 90 {
		t.Fatal(got)
	}
	if got := quietTotal(90, now.Add(time.Second), now); got != 90 {
		t.Fatal(got)
	}
	if got := quietTotal(^uint64(0)-1, now.Add(-3*time.Second), now); got != ^uint64(0) {
		t.Fatal(got)
	}
}
func TestBridgeTransientBeta(t *testing.T) {
	now := time.Now()
	old := mediaSnapshot{Source: "Spotify.exe", Title: "Track", Art: "cover", Status: "Playing", received: now.Add(-time.Second)}
	got := mergeBridgeSnapshot(old, mediaSnapshot{BridgeError: true}, now)
	if got != old {
		t.Fatal("error replaced or refreshed last valid data", got)
	}
	if got := mergeBridgeSnapshot(old, mediaSnapshot{}, now); got != (mediaSnapshot{}) {
		t.Fatal("missing session retained", got)
	}
	newMedia := mediaSnapshot{Source: "Spotify.exe", Title: "Next"}
	if got := mergeBridgeSnapshot(old, newMedia, now); got.Title != "Next" || got.Art != "" || !got.received.Equal(now) {
		t.Fatal(got)
	}
	if got := mergeBridgeSnapshot(old, mediaSnapshot{Source: "Other.exe"}, now); got != (mediaSnapshot{}) {
		t.Fatal(got)
	}
}
func TestVolumePercentBeta(t *testing.T) {
	for _, c := range []struct {
		v    float64
		ok   bool
		want string
	}{{.735, true, "74%"}, {1.2, true, "100%"}, {-.1, true, "0%"}, {.7, false, "—"}, {math.NaN(), true, "—"}} {
		if got := volumePercent(c.v, c.ok); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}

func TestMuteFailureVisualBeta(t *testing.T) {
	label, tone := protectionVisual(true, true, false, "Не удалось заглушить звук")
	if label != "Ошибка заглушения" || tone != toneWarning {
		t.Fatal(label, tone)
	}
}
