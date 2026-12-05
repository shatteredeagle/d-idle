package bot

import (
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
)

// townStall is the town stall watchdog (card stalls, TASK-2242): a hero that stays in town with an active goal and makes
// no campaign progress (kill, xp, non-town area, purchase, quest step; observer.campaignAt) for bot.townStallMin virtual
// minutes gets a cheaper fallback than the campaign ladder's fresh game (bot.stallWarnMin, 30 min):
//
//	rung 1: one `town stall:` cause line (state, activity, trip stage, gold, minutes), drop the trip and the trip
//	        cooldown so the chores are planned again from the current state;
//	rung 2 (one window later): forget the per-game memory (forgetGame) so the area plan starts fresh.
//
// It changes nothing for a hero that leaves town or progresses (the stage returns to 0), and never runs while the bot is
// stopped, paused or has no goal. V (log read, docs/probes/townstall-2026-12-05.md): the Neo's 10 hour "Returning to
// town" was no stall, the owner stopped the bot; this watchdog answers real town wedges (NOWALL: 60 and 167 minutes)
// earlier than the campaign ladder does.
func (r *Runner) townStall(s *d2.Snapshot, active bool) {
	win := time.Duration(r.e.Tune.Bot.TownStallMin) * time.Minute
	l := &r.loop
	now := r.e.Clock.Now()
	if s == nil || !active || win <= 0 || !s.Player.InTown() {
		l.townStallStage, l.townStallAt = 0, time.Time{}
		return
	}
	r.obMu.Lock()
	last := r.ob.campaignAt
	r.obMu.Unlock()
	if l.townStallAt.IsZero() || !last.Equal(l.townStallSeen) {
		// first look in town, or progress since the window opened: the window starts here
		l.townStallStage, l.townStallAt, l.townStallSeen = 0, now, last
		return
	}
	if now.Sub(l.townStallAt) < win {
		return
	}
	l.townStallStage++
	l.townStallAt = now
	tripStage := -1
	if l.trip != nil {
		tripStage = l.trip.stage
	}
	r.e.Log.Warn(fmt.Sprintf("town stall: no progress for %d virtual min in town, rung %d", int(now.Sub(last)/time.Minute), l.townStallStage),
		"state", string(r.stateNow()), "step", r.activityNow(), "trip", l.trip != nil, "tripStage", tripStage,
		"gold", s.Player.Gold, "area", s.Player.Area, "lastProgress", last.Format(time.RFC3339))
	l.trip = nil
	r.setLastTrip(time.Time{})
	if l.townStallStage >= 2 {
		r.forgetGame()
	}
}
