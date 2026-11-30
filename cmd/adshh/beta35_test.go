package main

import (
	"testing"
	"time"
)

func TestObservedGermanPromotion(t *testing.T) {
	now := time.Now()
	for _, s := range []string{"Hör Musik ohne Werbepausen.", "hör musik ohne werbepausen!", " Hör Musik ohne Werbepausen "} {
		if !explicitAd(s) {
			t.Errorf("known promotion not explicit: %q", s)
		}
		_, kind := detectionSignal(s, false, false, mediaSnapshot{}, now)
		if kind != "ad" {
			t.Errorf("expected ad, got %s", kind)
		}
		var g muteGate
		if !g.update(now, s, kind, true, true, false) {
			t.Error("explicit promotion must not wait for active session")
		}
	}
	if explicitAd("Artist - Hör Musik ohne Werbepausen") {
		t.Fatal("normal track misclassified")
	}
}
func TestExternalMuteClassification(t *testing.T) {
	for _, c := range []struct {
		active, known, muted, owned int
		want                        bool
	}{
		{0, 0, 0, 0, false}, {1, 1, 1, 0, true}, {1, 1, 1, 1, false}, {2, 2, 1, 0, false}, {2, 1, 1, 0, false}, {2, 2, 2, 0, true}, {1, 1, 0, 0, false},
	} {
		if got := externalMute(c.active, c.known, c.muted, c.owned); got != c.want {
			t.Errorf("%+v => %v", c, got)
		}
	}
}
func TestExternalMuteCaption(t *testing.T) {
	label, tone := protectionVisual(true, true, false, externalMuteStatus)
	if label != "Активно" || tone != toneActive || protectionCaption(tone, externalMuteStatus) != externalMuteStatus {
		t.Fatal(label, tone)
	}
}
