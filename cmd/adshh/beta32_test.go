package main

import (
	"adshh/internal/audio"
	recoverycore "adshh/internal/recovery"
	"os"
	"path/filepath"
	"testing"
)

func TestScanPlanMutesCachedSessionBeforeRefresh(t *testing.T) {
	for _, c := range []struct {
		name, kind                                                   string
		explicit, cached, active, due, onset, enabled, before, after bool
	}{
		{"explicit inactive cache", "ad", true, true, false, true, true, true, false, true},
		{"explicit no cache", "ad", true, false, false, false, true, true, true, false},
		{"ambiguous inactive cache", "ad", false, true, false, false, true, true, true, false},
		{"active cache", "ad", false, true, true, true, true, true, false, true},
		{"explicit onset not due", "ad", true, true, false, false, true, true, false, true},
		{"music", "music", false, true, true, true, false, true, true, false},
		{"disabled", "ad", true, true, false, true, true, false, true, false},
		{"no refresh needed", "ad", true, true, true, false, false, true, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, a := audio.SessionScanPlan(c.kind, c.explicit, c.cached, c.active, c.due, c.onset, c.enabled)
			if b != c.before || a != c.after {
				t.Fatalf("before=%v after=%v", b, a)
			}
		})
	}
}

func TestRecoveryJournalRejectsTrailingGarbage(t *testing.T) {
	p := filepath.Join(t.TempDir(), "journal.json")
	if err := os.WriteFile(p, []byte(`{"sessions":{}}{"sessions":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := recoverycore.ReadJournal(p); err == nil {
		t.Fatal("accepted trailing JSON in recovery journal")
	}
}
