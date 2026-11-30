package main

import "testing"

func TestMascotRowShowsSwitchInBothMenus(t *testing.T) {
	for _, on := range []bool{false, true} {
		full := atelierMenuRows(true, true, true, "Playing", "1", true, on)
		for _, rows := range [][]atelierMenuRow{full, dashboardMenuRows(full)} {
			found := false
			for i, r := range rows {
				if r.id != 110 {
					continue
				}
				found = true
				if !r.hasToggle() {
					t.Fatal("mascot row lacks visible switch")
				}
				if r.checked != on || menuHit(rows, menuWidth-32, menuLayout(rows)[i].T+14) != 110 {
					t.Fatalf("wrong switch state or hit area: %+v", r)
				}
			}
			if !found {
				t.Fatal("mascot row missing")
			}
		}
	}
}
