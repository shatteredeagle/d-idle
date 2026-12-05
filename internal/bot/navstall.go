package bot

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/journal"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
)

// Card navstall (docs/probes/nav-stall-2026-12-05.md). The progress watchdog (stuckCheck: no kill, no damage dealt, no
// real move for StuckAfterSec) cancelled a board step with errStuck, but boardSlice read the cancelled slice as "interrupted"
// and the board counted nothing: the same boss run started again at the same spot eight times (Paladin gate cells, seeds
// 1403 and 1404). A step the watchdog cancels is now remembered by spot; the first cancel at a spot is a replan (the step
// starts over, as before), the next ones fail the step with the typed text "nav_no_progress: ..." that the board turns into
// a counted failure and then the park code nav_no_progress (timed retry, data/questboard/resume.json).

// stallSpot is where a step was last cancelled by the watchdog.
type stallSpot struct {
	area, x, y, n int
	at            time.Time
}

// stallMemory is the per-step memory of watchdog cancels; guarded by its own mutex (the guard goroutine and the loop
// thread both reach the runner).
type stallMemory struct {
	mu    sync.Mutex
	spots map[string]stallSpot
}

// note records one cancel of step key at the hero's place and returns how many cancels happened at this spot, this one
// included. A cancel in another area or farther than radius subtiles from the last one starts a new count.
func (m *stallMemory) note(key string, area, x, y, radius int, now time.Time) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.spots == nil {
		m.spots = map[string]stallSpot{}
	}
	s := m.spots[key]
	dx, dy := x-s.x, y-s.y
	if s.n == 0 || s.area != area || dx*dx+dy*dy > radius*radius {
		s = stallSpot{area: area, x: x, y: y}
	}
	s.n++
	s.at = now
	m.spots[key] = s
	return s.n
}

// forget drops the memory of a step that ran or moved on.
func (m *stallMemory) forget(key string) {
	m.mu.Lock()
	delete(m.spots, key)
	m.mu.Unlock()
}

// stallAnswer turns a slice the watchdog cancelled into the step result the board counts. It returns ok false when
// nothing changes (the cause is not the watchdog, the knob is 0, or this is the replan).
func (r *Runner) stallAnswer(ctx context.Context, res task.Result, key string, snap *d2.Snapshot) (task.Result, bool) {
	if !errors.Is(context.Cause(ctx), errStuck) {
		return res, false
	}
	switch res.Outcome {
	case task.OutInterrupted, task.OutWait, task.OutRetry:
	default:
		return res, false
	}
	t := r.e.Tune.Bot
	if t.NavStallReplans <= 0 {
		return res, false
	}
	p := r.latestPlayer(snap)
	if p == nil {
		return res, false
	}
	n := r.navStall.note(key, p.Area, p.X, p.Y, t.NavStallRadius, r.e.Clock.Now())
	why := r.stuckReasonNow()
	r.e.Log.Info(journal.Msg, journal.KV(journal.EvStall, "quest", key, "chunk", "", "mins", 0, "cause", "nav_no_progress",
		"area", p.Area, "x", p.X, "y", p.Y, "n", n, "why", why, "vtMs", r.e.Clock.Now().UnixMilli())...)
	if n <= t.NavStallReplans {
		return res, false
	}
	err := fmt.Errorf("%s: no progress at (%d,%d) in %s (%d) after %d cancels: %s", questboard.CodeNavNoProgress, p.X, p.Y, r.areaName(p.Area), p.Area, n, why)
	return task.Result{Outcome: task.OutRetry, Err: err, Kind: task.KindDanger}, true
}

func (r *Runner) latestPlayer(snap *d2.Snapshot) *d2.Player {
	if s := r.latest(); s != nil && s.Player != nil {
		return s.Player
	}
	if snap != nil {
		return snap.Player
	}
	return nil
}

func (r *Runner) stuckReasonNow() string {
	r.obMu.Lock()
	defer r.obMu.Unlock()
	return r.ob.stuckReason
}
