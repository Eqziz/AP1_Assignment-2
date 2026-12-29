package worker

import (
	"log"
	"sync"
	"time"
)

// StatsWorker periodically logs request and key counts until stopped.
type StatsWorker struct {
	interval time.Duration
	statsFn  func() (requests int64, keys int)
	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
}

// New creates a StatsWorker that invokes statsFn on every interval tick.
func New(interval time.Duration, statsFn func() (int64, int)) *StatsWorker {
	return &StatsWorker{
		interval: interval,
		statsFn:  statsFn,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

// Start launches the worker loop in a background goroutine.
func (w *StatsWorker) Start() {
	go w.run()
}

func (w *StatsWorker) run() {
	defer close(w.done)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			reqs, keys := w.statsFn()
			log.Printf("[worker] stats: requests=%d keys=%d", reqs, keys)
		case <-w.stop:
			log.Println("[worker] stopped")
			return
		}
	}
}

// Stop signals the worker goroutine to exit. It is safe to call more than once.
func (w *StatsWorker) Stop() {
	w.stopOnce.Do(func() {
		close(w.stop)
	})
}

// Wait blocks until the worker goroutine has stopped its ticker and exited.
func (w *StatsWorker) Wait() {
	<-w.done
}
