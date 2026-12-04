package main

import "testing"

func TestAutomaticUpdateChecksAreOptIn(t *testing.T) {
	legacy, err := decodeSettings([]byte(`{"enabled":true}`))
	if err != nil || legacy.AutoUpdateCheck {
		t.Fatalf("legacy defaults: %+v %v", legacy, err)
	}
	optIn, err := decodeSettings([]byte(`{"enabled":true,"auto_update_check":true}`))
	if err != nil || !optIn.AutoUpdateCheck {
		t.Fatalf("opt-in: %+v %v", optIn, err)
	}
	if _, err := decodeSettings([]byte(`{"auto_update_check":null}`)); err == nil {
		t.Fatal("accepted null preference")
	}
	for _, enabled := range []bool{false, true} {
		rows := atelierMenuRows(true, true, false, "music", "0", true, true, enabled)
		found := false
		for _, row := range rows {
			if row.id == 114 {
				found = true
				if row.checked != enabled || !row.hasToggle() {
					t.Fatal(row)
				}
			}
		}
		if !found {
			t.Fatal("automatic update check missing")
		}
	}
}
