package recovery

import (
	"testing"
	"time"
)

func TestExplicitRecoveryRetry(t *testing.T) {
	now := time.Unix(100, 0)
	var r Retry
	if r.Due(now) || r.Done(now, false, 1) {
		t.Fatal("inactive retry")
	}
	r.Start(now)
	if !r.Due(now) {
		t.Fatal("first attempt delayed")
	}
	r.Attempted(now, 1)
	if r.Due(now.Add(249 * time.Millisecond)) {
		t.Fatal("retry too early")
	}
	if !r.Due(now.Add(250 * time.Millisecond)) {
		t.Fatal("retry missed")
	}
	if r.restored != 1 {
		t.Fatal("count lost")
	}
	if r.Done(now, false, 1) {
		t.Fatal("stopped early")
	}
	if !r.Done(now, false, 0) || !r.Done(now, true, 1) {
		t.Fatal("completion or cancel missing")
	}
	if r.Due(now.Add(5*time.Second)) || !r.Done(now.Add(5*time.Second), false, 1) {
		t.Fatal("deadline ignored")
	}
}
