package bot

import "d2lod-bot/internal/d2"

// NoteStagePortal records that the boss script's staging portal is open (cmd/d2bot bossstage.go) or gone. setBossRun(false)
// clears it, so a run that ends without a word leaves nothing behind.
func (r *Runner) NoteStagePortal(open bool) { r.bossPortal.Store(open) }

// stagePortalHeld says an emergency town trip (no healing potion left) must not cancel the boss run: the staging portal is
// open, so the script's own retreat line (boss row retreatPct, above combat.potionEmergencyPct) walks to it, heals and
// buys potions and returns to the same spot. Cancelling instead throws the open portal, the run's trip count and the
// boss's damage away: the next start is a fresh run (necrogate 2026-12-22, V: `trip 1/4` eleven times in one arm). Below
// combat.potionEmergencyPct the guard's trip stays the last resort. Needs a boss run: the flag is cleared when it ends.
func (r *Runner) stagePortalHeld(s *d2.Snapshot) bool {
	return r.bossRun.Load() && r.bossPortal.Load() && s.Player.LifePct() >= r.e.Tune.Combat.PotionEmergencyPct
}
