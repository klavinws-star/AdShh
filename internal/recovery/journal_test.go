package recovery

import (
	"path/filepath"
	"testing"
)

func TestRecoveryPrunesOnlyVerifiedGoneProcesses(t *testing.T) {
	j := NewJournal()
	j.Record("a", 42)
	j.Record("b", 43)
	p := filepath.Join(t.TempDir(), "journal.json")
	if err := j.Flush(p); err != nil {
		t.Fatal(err)
	}
	if n := j.PruneGone(nil, false); n != 0 || j.dirty || len(j.Entries) != 2 {
		t.Fatal("failed scan discarded recovery")
	}
	if n := j.PruneGone(map[uint32]bool{42: true}, true); n != 1 || !j.dirty || !j.Matches("a", 42) || j.Matches("b", 43) {
		t.Fatal("incorrect prune")
	}
	if err := j.Flush(p); err != nil {
		t.Fatal(err)
	}
	got, err := ReadJournal(p)
	if err != nil || len(got.Entries) != 1 || !got.Matches("a", 42) {
		t.Fatal("prune not persisted", err)
	}
}
func TestRecoveryRemovesAlreadyAudibleSession(t *testing.T) {
	j := NewJournal()
	j.Record("a", 42)
	j.dirty = false
	j.ObserveUnmuted("a", 42, true, true, false)
	j.ObserveUnmuted("a", 42, false, false, false)
	j.ObserveUnmuted("a", 42, false, true, true)
	j.ObserveUnmuted("a", 43, false, true, false)
	if !j.Matches("a", 42) || j.dirty {
		t.Fatal("discarded uncertain, owned or mismatched entry")
	}
	j.ObserveUnmuted("a", 42, false, true, false)
	if j.Matches("a", 42) || !j.dirty {
		t.Fatal("confirmed restored Record remained")
	}
}
func TestRecoveryCompleteEmptyScan(t *testing.T) {
	j := NewJournal()
	j.Record("a", 42)
	if n := j.PruneGone(map[uint32]bool{}, true); n != 1 || len(j.Entries) != 0 {
		t.Fatal("expired process Record retained")
	}
}
