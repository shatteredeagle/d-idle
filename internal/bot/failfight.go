package bot

import (
	"context"

	"d2lod-bot/internal/d2"
)

// failFight is the first thing a failed field step does before its retry wait (card monkgate). The wait is a blind sleep
// (up to bot.noExitCoolSec after "no exit to that level") in which nothing fights; only the reflex drinks run, and a town
// portal among three or more adjacent attackers is refused by the cast guard. Job 20261206-183352-61d8d-c306c6: a clvl 13
// to 17 Paladin entered the Monastery Gate with a pack, the walk to the Outer Cloister failed at the arrival nook within a
// second, and the hero stood there 20 s among 5 to 16 Dark Stalkers, 11 deaths in a row. With bot.failFightN hostiles within
// bot.clearRadius the hero fights where it stands first (one sweep: the fighter's own crowd, drink and portal rules decide),
// so the wait only ever runs with nobody near. It reports whether it fought. The failure count is kept across the sweep, so a
// step that keeps failing still escalates after MaxStepFailures.
func (r *Runner) failFight(ctx context.Context, c control, s *d2.Snapshot) bool {
	n := r.e.Tune.Bot.FailFightN
	l := &r.loop
	if n <= 0 || l.failFighting || s == nil || s.Player == nil || s.Player.InTown() || isDead(s.Player) || ctx.Err() != nil {
		return false
	}
	// Under the leave line (chicken, portal or crowd abandon asked for) the sweep would only delay the exit the safety guard
	// is about to carry out (card softleave); softcore with a backed-off portal answers none and does sweep.
	if r.d.Fighter != nil {
		switch r.d.Fighter.Safety(s) {
		case SafetyChicken, SafetyTownPortal, SafetyCrowdAbandon:
			return false
		}
	}
	near := r.hostileNear(s, r.e.Tune.Bot.ClearRadius)
	if near < n {
		return false
	}
	r.e.Log.Info("failed step with hostiles near: fighting before the retry wait", "area", s.Player.Area, "hostiles", near, "life", s.Player.LifePct())
	l.failFighting = true
	failures := l.failures
	r.sweep(ctx, s, c, s.Player.Area)
	l.failures = max(l.failures, failures)
	l.failFighting = false
	return true
}
