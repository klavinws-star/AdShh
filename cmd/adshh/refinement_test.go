package main

import "testing"

func TestAtelierStatePalette(t *testing.T) {
	cases := []struct {
		enabled, found, muted bool
		status, want          string
		tone                  visualTone
	}{
		{true, true, false, "Музыка играет", "Активно", toneActive},
		{false, true, false, "Музыка играет", "Выключено", toneNeutral},
		{true, false, false, "Spotify не запущен", "Ожидание Spotify", toneNeutral},
		{true, true, true, "Реклама заглушена", "Реклама заглушена", toneMuted},
		{true, true, false, "Реклама обнаружена", "Реклама обнаружена", toneNeutral},
		{true, true, false, "Нет аудиосессии Spotify", "Нет аудиосессии", toneWarning},
		{true, true, false, "Нет доступа к Windows Audio", "Ошибка аудио", toneWarning},
	}
	for _, c := range cases {
		label, tone := protectionVisual(c.enabled, c.found, c.muted, c.status)
		if label != c.want || tone != c.tone {
			t.Errorf("%+v: got %q %v", c, label, tone)
		}
	}
}
func TestAtelierSurfaceContrast(t *testing.T) {
	for _, tone := range []visualTone{toneActive, toneNeutral, toneMuted, toneWarning} {
		s := protectionSurface(tone, false)
		h := protectionSurface(tone, true)
		for _, c := range []uint32{s.top, s.bottom, h.top, h.bottom} {
			if contrastRatio(atelierInk, c) < 7 {
				t.Errorf("insufficient main text contrast: %x", c)
			}
			if contrastRatio(atelierSecondary, c) < 4.5 {
				t.Errorf("insufficient secondary contrast: %x", c)
			}
		}
		if s.top == s.bottom || s.top == h.top {
			t.Errorf("surface %v lacks subtle depth or hover", tone)
		}
	}
}
