package main

import "testing"

func TestAtelierMenuLayout(t *testing.T) {
	rows := atelierMenuRows(true, true, false, "Music playing", "367")
	l := menuLayout(rows)
	if len(l) != len(rows) || l[0].T != menuHeader || l[len(l)-1].B != menuHeight-10 {
		t.Fatal(l)
	}
	for i, b := range l {
		if b.L != 8 || b.R != menuWidth-8 || b.B <= b.T {
			t.Fatal(b)
		}
		if i > 0 && b.T < l[i-1].B {
			t.Fatal("overlap")
		}
	}
	if menuHit(rows, 20, 50) != 102 || menuHit(rows, 20, l[2].T+1) != 0 || menuHit(rows, 20, l[3].T+1) != 0 || menuHit(rows, 2, 50) != 0 {
		t.Fatal("hit testing")
	}
	if menuStep(rows, 102, 1) != 103 || menuStep(rows, 103, 1) != 101 || menuStep(rows, 102, -1) != 104 {
		t.Fatal("navigation")
	}
}
func TestMenuSidePlacement(t *testing.T) {
	w := box{0, 0, 1920, 1040}
	a := box{1500, 500, 1828, 900}
	b := menuPlacement(w, a, 320, 390, 8, true)
	if b.R > a.L-8 || b.T < 8 || b.B > 1032 {
		t.Fatal(b)
	}
	a = box{20, 500, 348, 900}
	b = menuPlacement(w, a, 320, 390, 8, true)
	if b.L < a.R+8 {
		t.Fatal(b)
	}
	w = box{-800, 0, 0, 600}
	a = box{-350, 200, -22, 600}
	b = menuPlacement(w, a, 320, 390, 8, true)
	if b.L < -792 || b.R > -8 || b.B > 592 {
		t.Fatal(b)
	}
}
