package bot

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
)

// stuckCtx is the context of a slice the watchdog cancelled (errStuck is the cause).
func stuckCtx() context.Context {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errStuck)
	return ctx
}

func TestStallMemoryCountsBySpot(t *testing.T) {
	var m stallMemory
	now := time.Unix(1000, 0)
	if n := m.note("q/c", 37, 82, 142, 15, now); n != 1 {
		t.Fatalf("first cancel: %d", n)
	}
	if n := m.note("q/c", 37, 86, 146, 15, now); n != 2 {
		t.Fatalf("same spot: %d", n)
	}
	if n := m.note("q/c", 37, 140, 90, 15, now); n != 1 {
		t.Fatalf("another spot of the level starts over: %d", n)
	}
	if n := m.note("q/c", 36, 140, 90, 15, now); n != 1 {
		t.Fatalf("another level starts over: %d", n)
	}
	m.forget("q/c")
	if n := m.note("q/c", 36, 140, 90, 15, now); n != 1 {
		t.Fatalf("after forget: %d", n)
	}
}

// The watchdog's second cancel of a step at one spot fails typed; the first is a replan. Two classes (the rule reads no
// class data); the knob 0 keeps the old silent retry.
func TestWatchdogCancelBecomesTypedFailure(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.class = class
		g.w.area, g.w.x, g.w.y = 37, 82, 142
		g.r.poll()
		in := task.Result{Outcome: task.OutInterrupted}
		if _, ok := g.r.stallAnswer(stuckCtx(), in, "sisters_to_the_slaughter/andariel", nil); ok {
			t.Fatalf("%v: the first cancel is a replan", class)
		}
		out, ok := g.r.stallAnswer(stuckCtx(), in, "sisters_to_the_slaughter/andariel", nil)
		if !ok || out.Outcome != task.OutRetry || out.Err == nil {
			t.Fatalf("%v: second cancel at the same spot: %+v ok=%v", class, out, ok)
		}
		if !strings.HasPrefix(out.Err.Error(), questboard.CodeNavNoProgress+":") {
			t.Fatalf("%v: text %q", class, out.Err)
		}
		// the board turns that text into the park code
		if got := questboard.ParkCode(out.Err.Error()); got != questboard.CodeNavNoProgress {
			t.Fatalf("%v: park code %q", class, got)
		}
		// not the watchdog: nothing changes
		if _, ok := g.r.stallAnswer(context.Background(), in, "k", nil); ok {
			t.Fatalf("%v: a plain context is no stall", class)
		}
		if _, ok := g.r.stallAnswer(stuckCtx(), task.Result{Outcome: task.OutRan}, "k", nil); ok {
			t.Fatalf("%v: a step that ran is no stall", class)
		}
		g.r.e.Tune.Bot.NavStallReplans = 0
		for i := 0; i < 3; i++ {
			if _, ok := g.r.stallAnswer(stuckCtx(), in, "off", nil); ok {
				t.Fatalf("%v: knob 0 must keep the old retry", class)
			}
		}
	}
	_ = errors.New
}
