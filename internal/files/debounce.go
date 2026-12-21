package files

import (
	"context"
	"sync"
	"time"
)

// Debouncer schedules one function at a time, canceling the pending call and
// its context whenever a new call is scheduled or Cancel is called.
type Debouncer struct {
	mu     sync.Mutex
	timer  *time.Timer
	cancel context.CancelFunc
	seq    int
}

func NewDebouncer() *Debouncer { return &Debouncer{} }

// Schedule replaces any pending call with fn, run after delay. fn receives a
// context that is canceled if a newer Schedule or Cancel supersedes it.
func (d *Debouncer) Schedule(delay time.Duration, fn func(ctx context.Context)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
	if d.cancel != nil {
		d.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	d.seq++
	seq := d.seq
	d.timer = time.AfterFunc(delay, func() {
		d.mu.Lock()
		current := d.seq == seq
		d.mu.Unlock()
		if current {
			fn(ctx)
		}
	})
}

// Cancel stops the pending call and cancels its context.
func (d *Debouncer) Cancel() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
}
