package bot

import (
	"time"

	"d2lod-bot/internal/d2"
)

// Bot-side filters of the guard's leave verdict (moved out of loop.go unchanged; the filters that are inline in
// guardOnce stay there).

// walkHomeNoScroll: the walk to town (a Resupplying step outside town) with no portal scroll and no tome must not be
// cancelled by a portal or crowd-abandon verdict. Nothing can carry it out, so each cancel only restarted the walk
// (ToTown, walkChainToTown, "context canceled" every ~10 s among 24 to 26 hostiles, 2026-11-26). Drinks and the chicken
// exit still cancel. Knob bot.typedOutcome 0: as before.
func (r *Runner) walkHomeNoScroll(st State, a SafetyAction, snap *d2.Snapshot) bool {
	if r.e.Tune.Bot.TypedOutcome == 0 || st != StateResupplying || snap.Player.InTown() {
		return false
	}
	if a != SafetyTownPortal && a != SafetyCrowdAbandon {
		return false
	}
	return !r.hasPortalSource(snap)
}

// portalInFlight asks the fighter whether a town portal cast it began is still under way.
func (r *Runner) portalInFlight() bool {
	pf, ok := r.d.Fighter.(interface{ PortalInFlight() bool })
	return ok && pf.PortalInFlight()
}

// safetyDue rate-limits repeats of the same drink so a potion cooldown does not turn into an interrupt storm.
func (r *Runner) safetyDue(a SafetyAction, now time.Time) bool {
	const gap = 800 * time.Millisecond
	r.obMu.Lock()
	defer r.obMu.Unlock()
	if a == r.ob.lastSafety && now.Sub(r.ob.lastSafetyAt) < gap && a != SafetyTownPortal && a != SafetyChicken {
		return false
	}
	r.ob.lastSafety, r.ob.lastSafetyAt = a, now
	return true
}
