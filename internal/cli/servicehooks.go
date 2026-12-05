package cli

// servicehooks.go — what the Windows service's control loop starts and
// stops (windows_windows.go), shared so it is tested on Linux too (W57):
// the loop answers Windows at once, whatever a hook or the cycle does.

import (
	"context"
	"log"
	"sync/atomic"
	"time"
)

// sleepHookLimit bounds the sleep hook (`wallpaper before-sleep`).
const sleepHookLimit = 20 * time.Second

// cycleStopLimit bounds the wait for the daemon's cycle to end when the
// service stops or restarts for an upgrade.
const cycleStopLimit = 10 * time.Second

// backgroundHook runs a hook beside the control loop, one at a time, each
// ended after its limit: a hung agent never holds up stop or power events.
type backgroundHook struct {
	name    string
	running atomic.Bool
}

// start runs hook in the background with a context ended after limit; it
// reports false (and runs nothing) while the previous run goes on.
func (b *backgroundHook) start(limit time.Duration, hook func(ctx context.Context) error) bool {
	if !b.running.CompareAndSwap(false, true) {
		log.Printf("service: %s still running; not started again", b.name)
		return false
	}
	go func() {
		defer b.running.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		if err := hook(ctx); err != nil {
			log.Printf("service: %s: %v", b.name, err)
		}
	}()
	return true
}

// stopCycle closes stop and waits up to limit for the cycle to end (its
// error, or nil); false when it did not end in time.
func stopCycle(stop chan struct{}, done <-chan error, limit time.Duration) bool {
	close(stop)
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case err := <-done:
		if err != nil {
			log.Printf("service: the cycle ended: %v", err)
		}
		return true
	case <-t.C:
		log.Printf("service: the cycle did not end within %v", limit)
		return false
	}
}
