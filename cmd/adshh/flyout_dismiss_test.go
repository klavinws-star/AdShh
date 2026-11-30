package main

import "testing"

func TestFlyoutDismissAfterLostFocusEvenWithoutActivateMessage(t *testing.T) {
	var d flyoutDismiss
	d.open(10, false)
	if d.sample(20, true, false, false, false, false) {
		t.Fatal("closed while panel focused")
	}
	if !d.sample(10, false, false, false, false, false) {
		t.Fatal("stayed open after focus moved away")
	}
}
func TestFlyoutDismissAfterOutsideClickWhenActivationDenied(t *testing.T) {
	var d flyoutDismiss
	d.open(10, true)
	if d.sample(10, false, true, true, false, false) {
		t.Fatal("opening click dismissed panel")
	}
	d.sample(10, false, false, true, false, false)
	if !d.sample(10, false, true, true, false, false) {
		t.Fatal("outside click ignored")
	}
}
func TestFlyoutDismissProtectsDragAndModal(t *testing.T) {
	var d flyoutDismiss
	d.open(10, false)
	d.sample(20, true, false, false, false, false)
	if d.sample(30, false, true, true, true, false) {
		t.Fatal("closed while dragging")
	}
	if d.sample(30, false, false, true, false, true) {
		t.Fatal("closed during modal")
	}
	if d.sample(20, true, false, false, false, false) {
		t.Fatal("closed on modal return")
	}
	if !d.sample(30, false, false, false, false, false) {
		t.Fatal("did not resume dismissal")
	}
}
func TestFlyoutDismissKeepsInsideClicks(t *testing.T) {
	var d flyoutDismiss
	d.open(10, false)
	if d.sample(20, true, true, false, false, false) {
		t.Fatal("closed on internal click")
	}
}

func TestFlyoutDismissWhenForegroundChangesWithoutEverActivating(t *testing.T) {
	var d flyoutDismiss
	d.open(10, false)
	if d.sample(10, false, false, false, false, false) {
		t.Fatal("dismissed immediately when activation denied")
	}
	if d.sample(0, false, false, false, false, false) {
		t.Fatal("temporary null foreground dismissed panel")
	}
	if !d.sample(11, false, false, false, false, false) {
		t.Fatal("did not dismiss on switch to another application")
	}
}
