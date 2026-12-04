package main

import (
	"adshh/internal/storage"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type options struct {
	AutoUpdateCheck  bool                       `json:"auto_update_check,omitempty"`
	MascotOff        bool                       `json:"mascot_off"`
	AdCueOff         bool                       `json:"ad_cue_off"`
	DetectionModeSet bool                       `json:"detection_mode_set"`
	Enabled          bool                       `json:"enabled"`
	Count            uint64                     `json:"muted_ads"`
	QuietSeconds     uint64                     `json:"quiet_seconds"`
	QuietMillis      uint16                     `json:"quiet_millis,omitempty"`
	Compatibility    bool                       `json:"compatibility_mode"`
	Language         string                     `json:"language,omitempty"`
	FirstRunDone     bool                       `json:"first_run_done"`
	Daily            [dailyHistoryDays]dayStats `json:"daily_history,omitempty"`
}

func writeSettings(p string, c options) error {
	if p == "" {
		return fmt.Errorf("configuration directory unavailable")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	// Retain the previous valid snapshot, never overwrite a good backup
	// with malformed primary contents. On first save create a fallback.
	old, readErr := os.ReadFile(p)
	if readErr == nil {
		if _, err := decodeSettings(old); err == nil {
			if err := storage.ReplaceFile(p+".bak", old); err != nil {
				return err
			}
		} else if _, err := readSettingsFile(p + ".bak"); err != nil {
			if err := storage.ReplaceFile(p+".bak", b); err != nil {
				return err
			}
		}
	} else if os.IsNotExist(readErr) {
		if _, err := readSettingsFile(p + ".bak"); err != nil {
			if err := storage.ReplaceFile(p+".bak", b); err != nil {
				return err
			}
		}
	} else {
		return readErr
	}
	return storage.ReplaceFile(p, b)
}

func decodeSettings(b []byte) (options, error) {
	c := options{Enabled: true}
	// Reject JSON null as well as arrays, scalars and malformed objects.
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(b, &obj); err != nil {
		return c, err
	}
	if obj == nil {
		return c, fmt.Errorf("settings must be an object")
	}
	for _, k := range []string{"enabled", "muted_ads", "quiet_seconds", "quiet_millis", "compatibility_mode", "first_run_done", "detection_mode_set", "ad_cue_off", "mascot_off", "auto_update_check"} {
		if v, ok := obj[k]; ok && string(v) == "null" {
			return c, fmt.Errorf("null setting: %s", k)
		}
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return options{Enabled: true}, err
	}
	if c.QuietMillis >= 1000 {
		return options{Enabled: true}, fmt.Errorf("invalid quiet_millis")
	}
	return c, nil
}

func readSettingsFile(p string) (options, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return options{Enabled: true}, err
	}
	return decodeSettings(b)
}

func readSettings(p string) (options, string) {
	if p == "" {
		return options{Enabled: true}, "unavailable"
	}
	c, err := readSettingsFile(p)
	if err == nil {
		return c, "primary"
	}
	backup, backupErr := readSettingsFile(p + ".bak")
	if backupErr == nil {
		return backup, "backup recovered"
	}
	if os.IsNotExist(err) && os.IsNotExist(backupErr) {
		return options{Enabled: true}, "first run"
	}
	return options{Enabled: true}, "invalid or unreadable"
}

// Restore the pre-1.6 default once, without losing other user settings.
func migrateDetectionMode(c options) options {
	if !c.DetectionModeSet {
		c.Compatibility = true
		c.DetectionModeSet = true
	}
	return c
}
