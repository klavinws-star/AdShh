package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsReplacement(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := writeSettings(p, options{Enabled: true, Count: 3}); err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(p, options{Enabled: false, Count: 4, Language: "en"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var result options
	if err = json.Unmarshal(b, &result); err != nil {
		t.Fatal(err)
	}
	if result.Enabled || result.Count != 4 || result.Language != "en" {
		t.Fatal(result)
	}
}

func TestSettingsBackupRetainsLastValidState(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	first := options{Enabled: false, Count: 11, QuietSeconds: 73, Language: "ru"}
	if err := writeSettings(p, first); err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(p, options{Enabled: true, Count: 12}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p + ".bak")
	if err != nil {
		t.Fatal(err)
	}
	var got options
	if err = json.Unmarshal(b, &got); err != nil || got != first {
		t.Fatalf("backup = %+v, err=%v", got, err)
	}
}

func TestSettingsRecovery(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	first := options{Enabled: false, Count: 11, QuietSeconds: 73, Language: "ru", Compatibility: true}
	if err := writeSettings(p, first); err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(p, options{Enabled: true, Count: 12}); err != nil {
		t.Fatal(err)
	}
	if got, source := readSettings(p); got.Count != 12 || source != "primary" {
		t.Fatal(got, source)
	}
	for _, corrupt := range []string{"{", "null", `{"enabled":null}`, `{"muted_ads":-1}`} {
		if err := os.WriteFile(p, []byte(corrupt), 0600); err != nil {
			t.Fatal(err)
		}
		if got, source := readSettings(p); got != first || source != "backup recovered" {
			t.Fatal(corrupt, got, source)
		}
	}
	if err := writeSettings(p, first); err != nil {
		t.Fatal(err)
	}
	if got, source := readSettings(p); got != first || source != "primary" {
		t.Fatal(got, source)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if got, source := readSettings(p); got != first || source != "backup recovered" {
		t.Fatal(got, source)
	}
}

func TestSettingsFirstRunAndInvalidFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if c, source := readSettings(p); !c.Enabled || source != "first run" {
		t.Fatal(c, source)
	}
	if err := os.WriteFile(p, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if c, source := readSettings(p); !c.Enabled || source != "invalid or unreadable" {
		t.Fatal(c, source)
	}
	if c, source := readSettings(""); !c.Enabled || source != "unavailable" {
		t.Fatal(c, source)
	}
}
