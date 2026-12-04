package main

// Lite keeps the same detection, mute, recovery and media-signal workers.
// Only the presentation and album artwork worker are omitted.
import (
	"os"
	"path/filepath"
	"strings"
)

var liteEdition bool

func loadEdition() {
	b, _ := os.ReadFile(filepath.Join(os.Getenv("LOCALAPPDATA"), "AdShh", "edition.txt"))
	liteEdition = strings.EqualFold(strings.TrimSpace(string(b)), "Lite")
}

func editionRows(rows []atelierMenuRow, lite bool) []atelierMenuRow {
	if !lite {
		return rows
	}
	result := make([]atelierMenuRow, 0, len(rows))
	for _, r := range rows {
		switch r.id {
		case 101, 110, 111:
			continue
		}
		result = append(result, r)
	}
	return result
}

func menuTitle() string {
	if liteEdition {
		return "AdShh Lite"
	}
	return tr("Настройки")
}

func showRequested() bool {
	for _, a := range os.Args[1:] {
		if a == "--show" {
			return true
		}
	}
	return false
}
