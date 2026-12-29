package worker

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestStatsWorkerTicksAndStops(t *testing.T) {
	var ticks atomic.Int64

	w := New(15*time.Millisecond, func() (int64, int) {
		n := ticks.Add(1)
		return n, int(n)
	})
	w.Start()

	deadline := time.Now().Add(500 * time.Millisecond)
	for ticks.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if ticks.Load() < 2 {
		t.Fatalf("expected at least 2 worker ticks, got %d", ticks.Load())
	}

	w.Stop()
	// Calling Stop twice must not panic.
	w.Stop()

	done := make(chan struct{})
	go func() {
		w.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("worker did not exit promptly after Stop")
	}
}
