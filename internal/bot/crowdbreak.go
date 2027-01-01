package bot

import (
	"context"
	"strings"
	"time"
)

// crowdAbandonReason is the chore-plan reason of a town trip that a crowd-abandon verdict started (handleSafety).
const crowdAbandonReason = "crowd abandon"

// crowdTripBreakMin: virtual minutes a crowd-abandon trip may make no kill and no xp before the guard escapes itself
// (was the knob bot.crowdTripBreakMin, default 10, never tuned; card crowdtripdec).
const crowdTripBreakMin = 10

// crowdBreaker is the guard-level breaker of task crowdtrip. Two live arms stood 6500 and 7800 virtual seconds in the
// state "Going to town (crowd abandon)" among 11 to 14 hostiles: the portal cast guard refused every cast and the way
// home never returned, so the per-state watchdog (240 s) cancelled an action that did not look at its context and nothing
// else ever ran. The breaker needs no cooperation from the acting goroutine: the guard calls it on every look, also
// after it has cancelled the action. Guarded by obMu.
type crowdBreaker struct {
	since time.Time // first look of this stall window; zero = not running
}

// crowdTripActive: the runner is on the way home of a crowd-abandon trip.
func (r *Runner) crowdTripActive() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.st == StateResupplying && strings.HasSuffix(r.activity, "("+crowdAbandonReason+")")
}

// crowdBreak runs from the guard. When a crowd-abandon trip has had no kill and no xp for crowdTripBreakMin virtual
// minutes it carries out the least bad escape itself: a town portal cast (Act skips the portal cast guard, which only
// judges the verdict) when a scroll or tome is carried, else the chicken exit. The window then restarts, so a failed
// escape is tried again later, not on every look. It reports whether it acted.
func (r *Runner) crowdBreak(now time.Time) bool {
	active := r.crowdTripActive()
	r.obMu.Lock()
	b := &r.ob.crowdBrk
	if !active {
		b.since = time.Time{}
		r.obMu.Unlock()
		return false
	}
	if b.since.IsZero() {
		b.since = now
	}
	if r.ob.killXPAt.After(b.since) { // a kill or xp gain restarts the window
		b.since = r.ob.killXPAt
	}
	due := now.Sub(b.since) >= crowdTripBreakMin*time.Minute
	r.obMu.Unlock()
	if !due {
		return false
	}
	snap := r.pollWith(true)
	if snap == nil || snap.Player == nil || snap.Player.InTown() || isDead(snap.Player) {
		return false
	}
	r.obMu.Lock()
	r.ob.crowdBrk.since = now
	r.obMu.Unlock()
	a := SafetyChicken
	if r.hasPortalSource(snap) {
		a = SafetyTownPortal
	}
	r.e.Log.Warn("crowd trip breaker: no kill or xp on the way home, the guard carries the escape out itself", "minutes", crowdTripBreakMin, "action", a.String(), "area", snap.Player.Area, "hostiles", r.hostileNear(snap, r.e.Tune.Combat.FightRadius))
	if err := r.carryOut(context.Background(), a); err != nil {
		r.e.Log.Warn("crowd trip breaker: the escape failed", "action", a.String(), "err", err)
	}
	return true
}
