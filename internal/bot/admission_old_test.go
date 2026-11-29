package bot

import (
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// The old judges' entry path and quest-walk kit rule, kept as the reference of the differential tests (card admissiongrad):
// production asks internal/admit alone. The row judges they call (earlyRouteWhy, povertyAreaWhy, kitFloorWhy, leanEntryWhy)
// are still used by the farm and road planners.

// rowsEnterWhy is the old path of the four row judges, in their old order.
func (r *Runner) rowsEnterWhy(s *d2.Snapshot, a int) string {
	if why := r.earlyRouteWhy(s, a); why != "" {
		return why
	}
	if why := r.povertyAreaWhy(s, a); why != "" {
		return why
	}
	if why := r.kitFloorWhy(s, a); why != "" {
		return why
	}
	return r.leanEntryWhy(s, a)
}

// questWalkCheck is the kit rule of every quest walk into a field (earlyroutes.json questWalk): from fromLevel to below belowLevel in
// Normal the hero needs the healing potions and a portal source before it leaves town for a quest. kitOnly says the purse can pay
// the missing potions (a chores trip fixes it); otherwise the hero farms gold first (a hold, nothing counted).
func (r *Runner) questWalkCheck(s *d2.Snapshot) (why string, kitOnly bool) {
	if s == nil || s.Player == nil || r.e.Tune.Route.EarlyRoute == 0 || s.Player.Difficulty != d2.Normal || task.TryActive() || r.corpseRun.Load() {
		return "", false
	}
	_, _ = loadEarlyRoutes()
	w := earlyWalk
	if w.BelowLevel == 0 || s.Player.Level < w.FromLevel || s.Player.Level >= w.BelowLevel {
		return "", false
	}
	in := r.resInput(s)
	n := healingOf(in)
	switch {
	case n < w.Healing:
		need := (w.Healing - n) * r.e.Tune.Resource.KitPotionGold
		if s.Player.Gold < need {
			return fmt.Sprintf("%d healing potions < %d for a quest walk, %d gold needed: farm gold first", n, w.Healing, need), false
		}
		return fmt.Sprintf("%d healing potions < %d for a quest walk", n, w.Healing), true
	case w.Portal > 0 && !in.HasTP:
		if s.Player.Gold < r.e.Tune.Resource.KitTPGold {
			return "no town portal for a quest walk, " + fmt.Sprint(r.e.Tune.Resource.KitTPGold) + " gold needed: farm gold first", false
		}
		return "no town portal for a quest walk", true
	}
	return "", false
}
