package main

import "testing"

func TestMenuModel(t *testing.T) {
	rows := atelierMenuRows(true, true, false, "Музыка играет", "367")
	ids := map[uint16]bool{}
	for _, r := range rows {
		if ids[r.id] {
			t.Fatalf("duplicate %d", r.id)
		}
		ids[r.id] = true
		if r.separator && !r.disabled {
			t.Fatal("separator selectable")
		}
	}
	for _, id := range []uint16{101, 102, 103, 104, 105, 106, 107, 108} {
		if !ids[id] {
			t.Fatalf("missing %d", id)
		}
	}
	if !rows[0].checked || !rows[1].checked || !rows[3].disabled {
		t.Fatal("incorrect state")
	}
	if atelierMenuRows(false, false, true, "", "0")[0].checked {
		t.Fatal("stale state")
	}
}
func TestMenuDPI(t *testing.T) {
	if menuScale(300, 96) != 300 || menuScale(300, 144) != 450 || menuScale(32, 0) != 32 {
		t.Fatal("DPI")
	}
}
