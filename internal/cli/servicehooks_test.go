package cli

import (
	"context"
	"errors"
	"testing"
	"time"
)

// W57: the sleep hook ran inside the service's control loop with no
// limit; a hung agent blocked stop and power events.
func TestBackgroundHookNeverBlocksAndEnds(t *testing.T) {
	var h backgroundHook
	h.name = "test hook"
	ended := make(chan error, 1)
	began := time.Now()
	if !h.start(50*time.Millisecond, func(ctx context.Context) error {
		<-ctx.Done() // a hook that hangs
		ended <- ctx.Err()
		return ctx.Err()
	}) {
		t.Fatal("first start refused")
	}
	if d := time.Since(began); d > 20*time.Millisecond {
		t.Fatalf("start waited %v for the hook", d)
	}
	if h.start(time.Second, func(context.Context) error { t.Error("a second run while the first goes on"); return nil }) {
		t.Fatal("a second run started while the first goes on")
	}
	select {
	case err := <-ended:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("hook ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the hung hook was not ended by its limit")
	}
	deadline := time.Now().Add(5 * time.Second)
	for h.running.Load() {
		if time.Now().After(deadline) {
			t.Fatal("still marked running")
		}
		time.Sleep(time.Millisecond)
	}
	ran := make(chan struct{})
	if !h.start(time.Second, func(context.Context) error { close(ran); return nil }) {
		t.Fatal("refused after the first ended")
	}
	<-ran
}

// W57: the upgrade check did close(stop); return without waiting for the
// running cycle.
func TestStopCycleWaitsForTheCycle(t *testing.T) {
	stop := make(chan struct{})
	done := make(chan error, 1)
	finished := false
	go func() {
		<-stop
		time.Sleep(30 * time.Millisecond)
		finished = true
		done <- nil
	}()
	if !stopCycle(stop, done, 5*time.Second) {
		t.Fatal("reported not ended")
	}
	if !finished {
		t.Fatal("returned before the cycle ended")
	}

	stop2 := make(chan struct{})
	began := time.Now()
	if stopCycle(stop2, make(chan error), 50*time.Millisecond) {
		t.Fatal("a cycle that never ends reported ended")
	}
	if d := time.Since(began); d > 2*time.Second {
		t.Fatalf("waited %v past its limit", d)
	}
	select {
	case <-stop2:
	default:
		t.Fatal("stop not closed")
	}
}
