package main

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Fit text in native pixel coordinates without reducing the font below its
// readable minimum. GDI+ ellipsis handles text that still does not fit.
func fitTypeSize(preferred, minimum int32, width float32, measure func(int32) float32) int32 {
	for n := preferred; n >= minimum; n-- {
		w := measure(n)
		if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) || w < 0 {
			return preferred
		}
		if w <= width {
			return n
		}
	}
	return minimum
}
func singleLineMetadata(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			if unicode.IsSpace(r) {
				return ' '
			}
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
func groupedStat(n uint64) string {
	s := strconv.FormatUint(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune('\u202f')
		}
		b.WriteRune(c)
	}
	return b.String()
}
func trackStateLabel(status string) string {
	switch status {
	case "Playing":
		return "Сейчас играет"
	case "Paused":
		return "На паузе"
	case "Stopped":
		return "Воспроизведение остановлено"
	}
	return "Spotify"
}
