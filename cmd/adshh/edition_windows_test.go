package main

import "testing"

func TestLiteRowsKeepProtection(t *testing.T) {
	all := atelierMenuRows(true, true, false, "music", "0", true, true, true)
	lite := editionRows(all, true)
	present := map[uint16]bool{}
	for _, r := range lite {
		present[r.id] = true
	}
	for _, id := range []uint16{102, 103, 104, 105, 106, 107, 112, 113, 114, 202, 203} {
		if !present[id] {
			t.Fatalf("Lite missing safety/status command %d", id)
		}
	}
	for _, id := range []uint16{101, 110, 111} {
		if present[id] {
			t.Fatalf("Lite exposes full dashboard command %d", id)
		}
	}
	if len(editionRows(all, false)) != len(all) {
		t.Fatal("Full menu changed")
	}
}
