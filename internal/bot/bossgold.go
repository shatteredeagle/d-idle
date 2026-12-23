package bot

import (
	"fmt"

	"d2lod-bot/internal/d2"
)

// bossRestartHold (card bossgold, probe belthp-rootcause-2026-12-22): a boss run that follows an unfinished one (a retreat,
// a death, a cancel: bossStart still holds the name) does not start while the belt has no healing potion and the purse
// (gold plus stash) cannot buy one healing potion and one portal scroll. Arm 2863: 11 of 12 zero-potion boss decisions had
// gold 0 to 45, and every retreat loop spent the coins on scrolls. The hold is the existing needs_gold_farm refusal (the
// arbiter's farm_gold objective and the broke-hero earn path run on it); a first start is never held, so the board gate
// (owner decision D1, no kit gate on the board) is unchanged. Prices are resource.kitPotionGold and resource.kitTPGold.
func (r *Runner) bossRestartHold(name string, s *d2.Snapshot) *Refused {
	if _, again := r.bossStart[name]; !again || s == nil || s.Player == nil {
		return nil
	}
	k, known := r.kitRead(s)
	if !known || k.noHP || k.HP >= 1 {
		return nil
	}
	rt := r.e.Tune.Resource
	need := rt.KitPotionGold + rt.KitTPGold
	if purse := s.Player.Gold + s.Player.StashGold; purse >= need {
		return nil
	} else {
		return holdNeed("needs_gold_farm", fmt.Sprintf("boss %s restart held back: no healing potion and %d gold (one potion and one portal scroll cost %d)", name, purse, need))
	}
}

// bossKitReserve (card bosskitbudget, probe amazonboss2-cause-2026-12-23 finding 3: 618 portal scrolls were 38 percent of
// 150717 shop gold and the stash went 52k to 0 in 17 minutes): the gold a town visit keeps back from OPTIONAL buys (the
// tome, spare portal scrolls, mana; healing potions and the first scroll are survival and ignore it, town.aboveReserve)
// while the Andariel kit is shopped. It is the price of one boss kit, resource.kitPotionGold for each healing potion of the
// boss supply profile plus resource.kitTPGold for each portal, so a purse that cannot pay the kit buys nothing else. Once
// the scrolls bought since the last boss kill reach the tome target (town.tpTomeTarget, one full tome per boss attempt)
// the reserve is the whole purse and spare scrolls stop. D1 (no kit gate on the board) is unchanged: this only steers the
// shop. 0 outside the boss kit and while a quest spend cap is live (the boss purse is not drawn then either).
func (r *Runner) bossKitReserve(s *d2.Snapshot) int {
	if s == nil || s.Player == nil || !r.andarielKitOn(s) || r.SpendCapped() {
		return 0
	}
	if cap := r.e.Tune.Town.TPTomeTarget; cap > 0 && int(r.tpBossBought.Load()) >= cap {
		return s.Player.Gold + 1
	}
	k := r.kitPlanFor(s, true)
	if k == nil {
		return 0
	}
	rt := r.e.Tune.Resource
	return k.Healing*rt.KitPotionGold + k.Portals*rt.KitTPGold
}
