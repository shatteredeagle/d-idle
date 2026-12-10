package bot

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/task"
)

func refusedRes(code, why string) task.Result {
	return task.Result{Outcome: task.OutRetry, Kind: task.KindDanger, Code: code, Err: errors.New("danger: " + why)}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		res  task.Result
		kind OutcomeKind
		need string
	}{
		{"done", task.Result{Outcome: task.OutDone}, OutDoneKind, ""},
		{"ran", task.Result{Outcome: task.OutRan}, OutProgressKind, ""},
		{"coded refusal", refusedRes("needs_gold_farm", "not ready: x"), OutRefusedKind, "needs_gold_farm"},
		{"early road, no code", refusedRes("", "not ready: early road (belt 0)"), OutRefusedKind, "route_closed"},
		{"too weak, no code", refusedRes("", "not ready: clvl 5 < 9"), OutRefusedKind, "too_weak"},
		{"blocked not ready, other kind", task.Result{Outcome: task.OutBlocked, Kind: task.KindResource, Err: errors.New("not ready: kit")}, OutRefusedKind, "needs_potions"},
		{"nav fault", task.Result{Outcome: task.OutRetry, Kind: task.KindNotFound, Err: errors.New("no path")}, OutFailedKind, ""},
		{"stuck pause", task.Result{Outcome: task.OutBlocked, Kind: task.KindDanger, Stuck: true, Err: errors.New("not ready")}, OutFailedKind, ""},
		{"interrupted", task.Result{Outcome: task.OutInterrupted}, OutInterruptedKind, ""},
	}
	for _, c := range cases {
		o := classify(c.res)
		if o.Kind != c.kind || o.Need != c.need {
			t.Errorf("%s: got %s/%q want %s/%q", c.name, o.Kind, o.Need, c.kind, c.need)
		}
		if o.Kind == OutRefusedKind && (o.Wake == "" || o.asError() == nil) {
			t.Errorf("%s: a refusal names its wake and travels as an error", c.name)
		}
	}
	for need := range needTable {
		if needTable[need].Wake == "" || needTable[need].PauseSec <= 0 {
			t.Errorf("need %s has no wake or pause", need)
		}
	}
}

// frozenClock is the fake clock whose Sleep neither advances time nor naps. The refusal pause is 100 slices: real naps
// stretch to milliseconds on a loaded host, and advancing 500 s of fake time per run trips the time-driven checkpoint
// and minute work of the step guard, which then cancels the step under test.
type frozenClock struct{ *vclock }

func (frozenClock) Sleep(time.Duration) {}

// 226 refusals in two hours became one line and no failure count: the same refusal 50 times, then a change of the facts.
func TestRefusedHandledOnceNoStrike(t *testing.T) {
	for _, level := range []int{5, 40} { // two heroes: a clvl 5 starter and a clvl 40 hero with other kit numbers
		g := newRig(t)
		g.r.e.Clock = frozenClock{g.clock}
		buf := &lockedBuf{}
		g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
		// The action guard polls the fake world while an action runs and replaces the observed snapshot; whether it polls
		// before the action returns is a scheduling race. So the world IS the hero and the test polls it itself, in town (no town-trip or checkpoint cancel): the
		// guard then sees no change (no arrival, no level-up) however the goroutines interleave.
		heroAt := func(lv int) {
			g.w.set(func(w *world) { w.area, w.level = 1, lv })
			g.r.poll() // the arrival and level-up events fire here, not in the guard of the step under test
		}
		heroAt(level)
		ref := classify(refusedRes("", "not ready: early road (belt 0)")).asError()
		c := control{}
		for i := 0; i < 50; i++ {
			ok := g.r.do(context.Background(), c, StateTraveling, "x", 0, "quest board step", func(context.Context) error { return ref })
			if ok {
				t.Fatal("a refusal is not success")
			}
			if g.r.loop.failures != 0 {
				t.Fatalf("level %d: refusal counted as a failure (%d)", level, g.r.loop.failures)
			}
		}
		out := buf.String()
		if n := strings.Count(out, "step refused"); n != 1 || strings.Contains(out, "action failed") {
			t.Fatalf("level %d: %d refusal lines, log:\n%s", level, n, out)
		}
		if !strings.Contains(out, "need=route_closed") || !strings.Contains(out, "wake=") {
			t.Fatalf("line lacks need or wake: %s", out)
		}
		// a change of the facts (the hero levels up) logs again
		heroAt(level + 1)
		g.r.do(context.Background(), c, StateTraveling, "x", 0, "quest board step", func(context.Context) error { return ref })
		if n := strings.Count(buf.String(), "step refused"); n != 2 {
			t.Fatalf("level %d: want a second line after the wake fact changed, got %d, log:\n%s", level, n, buf.String())
		}
	}
}

// The legacy error path stays: the same words as a plain error still count (knob bot.typedOutcome 0 returns them).
func TestLegacyRefusalStillCounts(t *testing.T) {
	g := newRig(t)
	g.r.do(context.Background(), control{}, StateTraveling, "x", 0, "quest board step", func(context.Context) error {
		return errors.New("danger: not ready: early road (belt 0)")
	})
	if g.r.loop.failures != 1 {
		t.Fatalf("legacy path failures = %d", g.r.loop.failures)
	}
}
