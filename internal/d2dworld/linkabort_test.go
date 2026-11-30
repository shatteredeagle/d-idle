package d2dworld

import (
	"testing"
	"time"
)

// Pal seed 12 Barracks (docs/research/pal-seed12-deaths-2026-11-30.md): a world that never links kept the hero in the
// full LinkWait while hostiles stood around it. Before LinkAbort the wait ran to the timeout; now it ends at the first
// poll that reports danger.
func TestLinkWaitEndsOnDanger(t *testing.T) {
	run := func(abort func() string) (*World, int) {
		b := newBorderStub() // level 3 never links
		polls := 0
		w := New(b, Options{LinkWait: 300 * time.Millisecond, LinkAbort: abort, Sleep: func(time.Duration) {
			polls++
			time.Sleep(10 * time.Millisecond)
		}})
		if _, err := w.Update(); err != nil {
			t.Fatal(err)
		}
		return w, polls
	}
	w, polls := run(nil)
	if w.LinkEnd != "timeout" || polls < 10 {
		t.Fatalf("without abort: ended by %q after %d polls", w.LinkEnd, polls)
	}
	calls := 0
	w, polls = run(func() string {
		if calls++; calls == 3 {
			return "hostile near"
		}
		return ""
	})
	if w.LinkEnd != "hostile near" || polls != 2 {
		t.Fatalf("with abort: ended by %q after %d polls", w.LinkEnd, polls)
	}
}

func TestLinkWaitIdleCap(t *testing.T) {
	b := newBorderStub()
	w := New(b, Options{LinkWait: 5 * time.Second, LinkIdle: 50 * time.Millisecond, Sleep: func(time.Duration) { time.Sleep(10 * time.Millisecond) }})
	t0 := time.Now()
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	if w.LinkEnd != "idle" || time.Since(t0) > 2*time.Second {
		t.Fatalf("ended by %q after %v", w.LinkEnd, time.Since(t0))
	}
}
