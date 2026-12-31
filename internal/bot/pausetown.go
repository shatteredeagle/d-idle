package bot

import "context"

// townBeforePause is the last move of the failsafe ladder before the visible pause: a paused hero stands where it is, and
// with hostiles near it lost life while Paused (SXA26685, Blood Moor, life 92 -> 63). It makes ONE trip to town through the
// same call the low-life heal trip uses (Town.ToTown: portal when a scroll or tome exists, else the town's own walk
// fallback). It is a no-op in town, with nothing hostile near, or when the trip fails: the pause follows either way, so
// the ladder never loops on it.
func (r *Runner) townBeforePause(ctx context.Context, c control) {
	s := r.latest()
	if s == nil || s.Player == nil || r.safeToPause(s) {
		return
	}
	r.e.Log.Warn("failsafe: hostiles near the pause, going to town first", "area", s.Player.Area, "name", r.areaName(s.Player.Area), "hostile", r.hostileNear(s, r.e.Tune.Bot.ClearRadius))
	r.do(ctx, c, StateRecovering, "Failsafe: going to town before pausing", sec(r.cfg.TownTimeoutSec), "pause town trip", r.d.Town.ToTown)
}
