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
