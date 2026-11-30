package storage

import "time"

// RunSaveWorker batches requests and always persists the latest state on orderly
// stop. The caller must stop producers before closing stop for a final flush.
func RunSaveWorker(wake, stop <-chan struct{}, delay time.Duration, persist func()) {
	for {
		select {
		case <-stop:
			persist()
			return
		case <-wake:
			timer := time.NewTimer(delay)
			select {
			case <-timer.C:
				persist()
			case <-stop:
				timer.Stop()
				persist()
				return
			}
		}
	}
}
