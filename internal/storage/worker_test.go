package storage

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestSaveWorkerFlushOnStop(t *testing.T) {
	for _, pending := range []bool{false, true} {
		wake, stop, done := make(chan struct{}, 1), make(chan struct{}), make(chan struct{})
		var calls atomic.Int32
		if pending {
			wake <- struct{}{}
		}
		go func() { defer close(done); RunSaveWorker(wake, stop, time.Hour, func() { calls.Add(1) }) }()
		close(stop)
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("stop blocked")
		}
		if calls.Load() != 1 {
			t.Fatal("final save missing or repeated", calls.Load())
		}
	}
}

func TestSaveWorkerDoesNotBlockProducer(t *testing.T) {
	wake, stop, done := make(chan struct{}, 1), make(chan struct{}), make(chan struct{})
	entered, release := make(chan struct{}, 1), make(chan struct{})
	go func() {
		defer close(done)
		RunSaveWorker(wake, stop, 0, func() {
			select {
			case entered <- struct{}{}:
			default:
			}
			<-release
		})
	}()
	wake <- struct{}{}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("save not started")
	}
	for i := 0; i < 10000; i++ {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	close(stop)
	close(release)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not terminate")
	}
}
