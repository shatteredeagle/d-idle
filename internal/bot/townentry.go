package bot

import (
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

// Town entries (card causefields-bot): every change of area into a town writes exactly one `town entry` line with an
// emitter and a cause, so the count of entries equals the count of cause lines whatever way the hero came home. Logging
// only: nothing here feeds a decision. The cause is read at the arrival from, in order: a recorded death, the intent a
// town exit noted just before (the guard's portal or chicken, a boss portal trip), the activity's why code, then the
// state as an explicit "unattributed" so a missing cause shows up in the count instead of as a missing line.

// townIntentWindow is how long a noted exit intent stays valid: a portal walk, the cast and a game rejoin after a chicken.
const townIntentWindow = 3 * time.Minute

// townDeathWindow is how recent a recorded death must be for an arrival in town to be its respawn.
const townDeathWindow = 2 * time.Minute

// Emitters of a town entry that are not a combat emitter.
const (
	emitterPlan  = "plan"  // the activity's own why code
	emitterWorld = "world" // the game moved the hero: a death respawn or a fresh game
	emitterNone  = "none"  // nothing named the exit; the line says so
)

type townIntent struct {
	emitter, cause string
	at             time.Time
}

// NoteTownIntent records why the hero is about to enter town, for the next `town entry` line. Safe from any goroutine.
func (r *Runner) NoteTownIntent(emitter, cause string) {
	r.obMu.Lock()
	r.ob.townIntent = townIntent{emitter, cause, r.e.Clock.Now()}
	r.obMu.Unlock()
}

// noteGuardExit records a safety action that leaves the field (town portal, chicken, crowd exits) as a guard intent.
func (r *Runner) noteGuardExit(a SafetyAction) {
	switch a {
	case SafetyTownPortal, SafetyChicken, SafetyCrowdAbandon, SafetyCrowdRetreat:
		r.NoteTownIntent(combat.EmitterGuard, a.String())
	}
}

// townEntryCause reads the emitter and cause of an arrival; the caller holds obMu.
func (r *Runner) townEntryCause(o *observer, now time.Time) (emitter, cause string) {
	fresh := !o.townIntent.at.IsZero() && now.Sub(o.townIntent.at) <= townIntentWindow
	died := o.dead || (!o.lastDeathAt.IsZero() && now.Sub(o.lastDeathAt) <= townDeathWindow)
	switch {
	case o.area == 0 && fresh:
		return o.townIntent.emitter, o.townIntent.cause + ":rejoin"
	case died:
		return emitterWorld, "death-respawn"
	case o.area == 0:
		return emitterWorld, "game-start"
	case fresh:
		return o.townIntent.emitter, o.townIntent.cause
	}
	r.mu.Lock()
	code, st := r.why.Code, r.st
	r.mu.Unlock()
	if code != "" {
		return emitterPlan, code
	}
	return emitterNone, "unattributed:" + string(st)
}

// noteTownEntry writes the one line of an arrival in town; the caller holds obMu and has not yet moved o.area.
func (r *Runner) noteTownEntry(o *observer, p *d2.Player, now time.Time) {
	emitter, cause := r.townEntryCause(o, now)
	o.townIntent = townIntent{}
	r.e.Log.Info("town entry", "area", p.Area, "from", o.area, "emitter", emitter, "cause", cause)
}
