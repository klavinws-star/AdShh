package main

import "math"

type visualTone uint8

const (
	toneNeutral visualTone = iota
	toneActive
	toneMuted
	toneWarning
)
const atelierInk uint32 = 0xffede6da
const atelierSecondary uint32 = 0xffbdbcb0
const atelierBase uint32 = 0xff121817

type surfacePalette struct{ top, bottom, edge uint32 }

func protectionVisual(enabled, found, muted bool, status string) (string, visualTone) {
	if status == "Восстанавливаем звук" {
		return status, toneWarning
	}
	if !enabled {
		return "Выключено", toneNeutral
	}
	switch status {
	case "Ошибка аудио: перезапустите AdShh", "Нет доступа к Windows Audio":
		return "Ошибка аудио", toneWarning
	case "Не удалось заглушить звук":
		return "Ошибка заглушения", toneWarning
	case "Нет аудиосессии Spotify":
		return "Нет аудиосессии", toneWarning
	case "Реклама обнаружена":
		return "Реклама обнаружена", toneNeutral
	}
	if muted {
		return "Реклама заглушена", toneMuted
	}
	if !found {
		return "Ожидание Spotify", toneNeutral
	}
	return "Активно", toneActive
}
func protectionSurface(t visualTone, hover bool) surfacePalette {
	var p surfacePalette
	switch t {
	case toneActive:
		p = surfacePalette{0xff30392e, 0xff202922, 0xff475144}
	case toneMuted:
		p = surfacePalette{0xff344033, 0xff243024, 0xff66755a}
	case toneWarning:
		p = surfacePalette{0xff3a3029, 0xff29231f, 0xff5e4b3b}
	default:
		p = surfacePalette{0xff2b302e, 0xff212624, 0xff424a44}
	}
	if hover {
		p.top += 0x00050505
		p.bottom += 0x00030303
	}
	return p
}
func contrastRatio(a, b uint32) float64 {
	lum := func(c uint32) float64 {
		ch := func(s uint) float64 {
			x := float64((c>>s)&255) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return .2126*ch(16) + .7152*ch(8) + .0722*ch(0)
	}
	x, y := lum(a), lum(b)
	return (math.Max(x, y) + .05) / (math.Min(x, y) + .05)
}
