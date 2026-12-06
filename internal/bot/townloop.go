package bot

import (
	"fmt"

	"d2lod-bot/internal/d2"
)

// townLoop is the loop guard for repeated town chore sequences (card townloopguard; Kolbot-SoloPlay issues 86 and 66, a hero that
// leaves town and comes straight back for the same cause for ever). Each arrival in town is counted; a kill, an xp gain or a quest
// step since the previous arrival resets the count (area changes and purchases do not: a loop buys and walks every round). At
// bot.townLoopTrips arrivals in a row the guard logs the cause line once, drops the trip plan and restarts the trip cooldown so
// the same chore sequence is not planned again in this game, then starts counting again. The town stall watchdog (townstall.go)
// is the guard for a hero that never leaves town; this one is for a hero that does. Quiet while the goal is inactive or the knob is 0.
func (r *Runner) townLoop(s *d2.Snapshot, active bool) {
	n := r.e.Tune.Bot.TownLoopTrips
	l := &r.loop
	if s == nil || s.Player == nil || !active || n <= 0 {
		l.townLoopWas, l.townLoopTrips = false, 0
		return
	}
	in := s.Player.InTown()
	arrived := in && !l.townLoopWas
	l.townLoopWas = in
	if !arrived {
		return
	}
	r.obMu.Lock()
	k, q := r.ob.killXPAt, r.ob.questStepAt
	r.obMu.Unlock()
	if l.townLoopTrips == 0 || !k.Equal(l.townLoopSeenK) || !q.Equal(l.townLoopSeenQ) {
		l.townLoopTrips, l.townLoopSeenK, l.townLoopSeenQ = 1, k, q
		return
	}
	l.townLoopTrips++
	if l.townLoopTrips < n {
		return
	}
	tripStage := -1
	if l.trip != nil {
		tripStage = l.trip.stage
	}
	r.e.Log.Warn(fmt.Sprintf("town loop: %d arrivals in town with no kill, xp or quest step, skipping the trip cause for this game", l.townLoopTrips),
		"state", string(r.stateNow()), "step", r.activityNow(), "trip", l.trip != nil, "tripStage", tripStage, "gold", s.Player.Gold, "area", s.Player.Area)
	l.trip = nil
	r.setLastTrip(r.e.Clock.Now())
	l.townLoopTrips = 1
}
