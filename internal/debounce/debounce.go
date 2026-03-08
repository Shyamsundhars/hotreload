// Package debounce coalesces rapid Trigger calls into a single signal
// after a quiet period elapses with no further triggers.
package debounce

import (
	"sync"
	"time"
)

// Debouncer fires once on C() after delay of silence following the last Trigger().
type Debouncer struct {
	delay time.Duration
	ch    chan struct{}
	mu    sync.Mutex
	timer *time.Timer
}

// New creates a Debouncer with the given quiet-period delay.
func New(delay time.Duration) *Debouncer {
	return &Debouncer{
		delay: delay,
		ch:    make(chan struct{}, 1),
	}
}

// Trigger resets the debounce window. After delay elapses with no further
// calls, a single value is sent on C().
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, func() {
		select {
		case d.ch <- struct{}{}:
		default:
		}
	})
}

// C returns the channel on which debounced signals are delivered.
func (d *Debouncer) C() <-chan struct{} {
	return d.ch
}

// Stop cancels any pending timer.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
}
