package bot

import (
	"time"

	"d2lod-bot/internal/d2"
)

// Engagement hold (card engagefix, docs/research/combat-flow-review-2026-12-04.md E2/Y2/Y4): the guard used to cancel
// a running fight for a level-up re-plan ("character level changed": 100 Paladin fights in the lab chains) or for a
// routine town trip (30 and 49 fights). While hostiles are within combat.fightRadius the cancels in engagedHeld wait;
// every other pre-emptor keeps its right of way. The list is data: add a cause to engagedAllow to let it pre-empt.

// preemptor names the guard's pre-emption causes.
type preemptor string

const (
	preSurvive     preemptor = "survive"      // safety verdicts: potion, portal, chicken, crowd abandon
	prePause       preemptor = "pause"        // the player's pause
	prePlayer      preemptor = "player"       // player commands
	preAreaReplan  preemptor = "area-replan"  // the target area differs from where the hero stands
	preLevelReplan preemptor = "level-replan" // ReachLevel and the character level changed
	preEmergTrip   preemptor = "emergency-trip"
	preRoutineTrip preemptor = "routine-trip"
	preStall       preemptor = "stall" // fight stall, stuck ladder, drought
)

// engagedAllow is the allow-list: causes that pre-empt an engagement. A cause not listed waits for the fight.
var engagedAllow = map[preemptor]bool{
	preSurvive: true, prePause: true, prePlayer: true, preAreaReplan: true, preEmergTrip: true, preStall: true,
}

// engagedHeld reports whether cause must wait for the running engagement.
func (r *Runner) engagedHeld(cause preemptor, snap *d2.Snapshot, st State) bool {
	if engagedAllow[cause] || r.e.Tune.Bot.HoldEngaged == 0 || !r.engagementOn(snap, st) {
		return false
	}
	return true
}

// engagementOn reports whether a fight is on: the guard looks at a field step with a hostile within combat.fightRadius
// (units the fighter gave up on do not count, hostileNear), for at most bot.engageHoldMaxSec of one engagement.
// Called from the guard goroutine only.
func (r *Runner) engagementOn(snap *d2.Snapshot, st State) bool {
	now := r.e.Clock.Now()
	if (st != StateClearing && st != StateTraveling) || snap == nil || snap.Player == nil || snap.Player.InTown() ||
		r.hostileNear(snap, r.e.Tune.Combat.FightRadius) == 0 {
		r.engagedSince.Store(0)
		return false
	}
	since := r.engagedSince.Load()
	if since == 0 {
		r.engagedSince.Store(now.UnixNano())
		return true
	}
	return now.Sub(time.Unix(0, since)) < time.Duration(r.e.Tune.Bot.EngageHoldMaxSec)*time.Second
}

// noteHeld logs one line per second per engagement hold (log only) and counts them.
func (r *Runner) noteHeld(cause preemptor) {
	r.engageHolds.Add(1)
	now := r.e.Clock.Now().UnixNano()
	if last := r.engagedLogAt.Load(); now-last < int64(time.Second) {
		return
	}
	r.engagedLogAt.Store(now)
	r.e.Log.Info("engaged: pre-emption held until the fight is over", "cause", string(cause), "holds", r.engageHolds.Load())
}
