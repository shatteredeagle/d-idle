package bot

import (
	"context"
	"log/slog"
	"time"
)

// Card stallwatch (docs/probes/nest-fight-2026-12-05.md): one line when the bot process itself was starved (App Nap, CPU
// pressure: a ticker that fires far later than it was asked to), so a report separates a starved process from a logic
// loop without ssh to the owner's machine. The watch runs on its own goroutine and reads the wall clock only.
const (
	schedTick = 250 * time.Millisecond // how often the watch looks
	schedGap  = 500 * time.Millisecond // a tick later than schedTick plus this logs "sched: late tick"
)

// nestProbe is what the Fighter offers for the nested-fight invariant (combat.Fighter implements it).
type nestProbe interface {
	FightDepth() int
	NestRefusals() int64
}

// schedWatch is the pure part: feed it the time of each tick.
type schedWatch struct {
	log      *slog.Logger
	last     time.Time
	probe    nestProbe
	refused  int64
	episode  bool // an invariant line was written and the fight has not ended since
	nestSeen int  // nested-fight lines written (tests)
}

// Observe takes the time of one tick and logs a late tick and, once per episode, a refused nested fight.
func (w *schedWatch) Observe(now time.Time) {
	if !w.last.IsZero() {
		if gap := now.Sub(w.last); gap > schedTick+schedGap {
			w.log.Warn("sched: late tick", "gap", gap.Round(time.Millisecond), "expected", schedTick)
		}
	}
	w.last = now
	if w.probe == nil {
		return
	}
	if w.probe.FightDepth() == 0 {
		w.episode = false
	}
	if n := w.probe.NestRefusals(); n > w.refused {
		w.refused = n
		if !w.episode {
			w.episode = true
			w.nestSeen++
			w.log.Warn("invariant: a nested fight was refused", "depth", w.probe.FightDepth(), "refused", n)
		}
	}
}

// watchSched runs the watch until ctx ends.
func (r *Runner) watchSched(ctx context.Context) {
	w := &schedWatch{log: r.e.Log}
	if p, ok := r.d.Fighter.(nestProbe); ok {
		w.probe = p
	}
	t := time.NewTicker(schedTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			w.Observe(now)
		}
	}
}
