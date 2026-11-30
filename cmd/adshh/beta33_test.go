package main

import (
	"os"
	"strings"
	"testing"
)

// Contract regression for the real Spotify UI labels and confirmed-save route.
func TestLikePlaylistCheckboxRoute(t *testing.T) {
	b, err := os.ReadFile("save_track.ps1")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{"function ConfirmPlaylistMembership", "Любимые треки Удалить из плейлиста «Любимые треки»", "TogglePattern", "ToggleState", "Готово", "ConfirmPlaylistMembership $v $false"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing actual Spotify UI contract: %s", want)
		}
	}
}
