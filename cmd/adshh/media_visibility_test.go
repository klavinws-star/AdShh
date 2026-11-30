package main

import "testing"

func TestPendingPlayerCommandSurvivesClosingPanel(t *testing.T) {
	if !mediaNeededForWork(false, false, false, 1) {
		t.Fatal("closing a panel discarded queued player command")
	}
	if mediaNeededForWork(false, false, false, 0) {
		t.Fatal("idle disabled bridge kept running")
	}
	if !mediaNeededForWork(false, true, true, 0) {
		t.Fatal("background protection lost metadata")
	}
}
