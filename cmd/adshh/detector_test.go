package main

import "testing"

func TestClassifyTitle(t *testing.T) {
	cases := []struct {
		title string
		seen  bool
		want  string
	}{
		{"Artist - Track", false, "music"},
		{"Артист — Трек", false, "music"},
		{"Advertisement", false, "ad"},
		{"Advertisement - Example", true, "ad"},
		{"Реклама — магазин", true, "ad"},
		{"Реклама", false, "ad"},
		{"Spotify Free", false, "unknown"},
		{"Spotify Free", true, "ad"},
		{"Spotify Premium", true, "unknown"},
		{"", true, "unknown"},
		{"Your Library", true, "unknown"},
		{"Ваша медиатека", true, "unknown"},
		{"CompanyName", true, "unknown"},
		{"Spotify", true, "unknown"},
	}
	for _, c := range cases {
		if got := classifyTitle(c.title, c.seen); got != c.want {
			t.Errorf("%q seen %v got %s want %s", c.title, c.seen, got, c.want)
		}
	}
}

func TestCompatibilityAndTitleSelection(t *testing.T) {
	if classifyWithMode("CompanyName", true, true) != "ad" {
		t.Fatal("compatibility mode")
	}
	if classifyWithMode("Settings", true, true) != "unknown" {
		t.Fatal("settings misclassified")
	}
	if chooseTitle([]string{"Artist - Track", "Advertisement"}) != "Advertisement" {
		t.Fatal("stale music wins")
	}
	if chooseTitle([]string{"Spotify Free", "Artist - Track"}) != "Artist - Track" {
		t.Fatal("ambiguous title wins")
	}
	if explicitAd("Advertisementology - track") {
		t.Fatal("prefix false positive")
	}
	for _, s := range []string{"Werbung", "Publicidad: Marca", "广告", "広告", "Реклама — магазин"} {
		if !explicitAd(s) {
			t.Fatal(s)
		}
	}
}
