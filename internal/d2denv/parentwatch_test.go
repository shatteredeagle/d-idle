package d2denv

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchParentFiresOnceOnChange(t *testing.T) {
	var ppid, fired atomic.Int32
	ppid.Store(500)
	tick := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		WatchParent(func() int { return int(ppid.Load()) }, tick, func() { fired.Add(1) })
		close(done)
	}()
	tick <- time.Time{}
	tick <- time.Time{}
	tick <- time.Time{} // returns only after the previous tick's body ended
	if fired.Load() != 0 {
		t.Fatal("fired while the parent is unchanged")
	}
	ppid.Store(1) // launchd adopted the orphan
	for {
		select {
		case tick <- time.Time{}:
			continue
		case <-done:
		}
		break
	}
	if fired.Load() != 1 {
		t.Fatalf("fired %d times", fired.Load())
	}
}

func TestStartParentWatchGuards(t *testing.T) {
	env := func(v string) func(string) string { return func(string) string { return v } }
	for name, c := range map[string]struct {
		env  string
		ppid int
	}{"unset": {"", 500}, "junk": {"x", 500}, "zero": {"0s", 500}, "already orphaned": {"1s", 1}} {
		if StartParentWatch(env(c.env), func() int { return c.ppid }, func() {}) {
			t.Errorf("%s: started", name)
		}
	}
	gone := make(chan struct{})
	var ppid, calls atomic.Int32
	ppid.Store(500)
	started := make(chan struct{})
	if !StartParentWatch(env("5ms"), func() int {
		if calls.Add(1) == 2 { // call 1 is the guard, call 2 the watch's own start value
			close(started)
		}
		return int(ppid.Load())
	}, func() { close(gone) }) {
		t.Fatal("not started")
	}
	<-started
	ppid.Store(1)
	select {
	case <-gone:
	case <-time.After(10 * time.Second): // only reached on failure
		t.Fatal("watch did not fire")
	}
}
