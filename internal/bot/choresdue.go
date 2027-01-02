package bot

import (
	"fmt"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// choresDue is the pure part of needChores (the guard calls it from its own goroutine).
func (r *Runner) choresDue(s *d2.Snapshot) (plan ChorePlan, emergency, ok bool) {
	p := s.Player
	t := r.e.Tune.Bot
	healing, full, known := r.beltAndInv(s)
	var why []string
	// hard marks a reason that is no potion/scroll restock (survival trip, sell, pack, merc, ...): the trip floor leaves it alone.
	hard := false
	trip := resource.Trip{}
	if known && !p.InTown() {
		trip = r.tripVerdict(s)
	}
	// BELTFIX5: banked gold counts when no healing potion is left; the town visit withdraws it (Town.withdraw)
	kitGold := p.Gold
	if healing == 0 {
		kitGold += p.StashGold
	}
	broke := r.recoveryActive() && kitGold < r.e.Tune.Resource.RecoveryKitGold
	if broke {
		trip = resource.Trip{} // recovery: a potion trip with an empty purse buys nothing (G1 attempt 9: 90 min of walking)
	}
	if known && !p.InTown() {
		// recovery: the purse reached one potion with none left; buy the minimal kit now, farm on for the rest of the target
		r.obMu.Lock()
		if healing > 0 {
			r.ob.recKitTrips = 0
		}
		capped := r.ob.recKitTrips >= r.e.Tune.Resource.KitTripCap // failing chores must not repeat the trip
		r.obMu.Unlock()
		if go2, why2 := resource.RecoveryKitTrip(resource.RecoveryKitInput{
			Recovering: r.recoveryActive(), InTown: false, Healing: healing, Gold: kitGold, Capped: capped,
			WayHome: r.resInput(s).HasTP || resource.ChainHomeArea(p.Area) || r.wpActive(s),
		}, r.snapTuning(s)); go2 {
			hard, emergency = true, true
			plan.Potions = true
			why = append(why, why2)
		}
	}
	if trip.Go {
		plan.Potions = true
		plan.Heal = true                                  // the policy's reasons include the free heal, which only runs when asked for
		hard = strings.Contains(trip.Reason, "free heal") // a potion-only resource trip is floorable
		why = append(why, "resource: "+trip.Reason)
		emergency = r.resInput(s).Belt.HP == 0
	}
	if why2, ok := r.kitTrip(s); ok && known {
		hard = true // not floorable: the kit is the survival need (KITGATELEVEL)
		plan.Potions = true
		why = append(why, why2)
		// no healing potion anywhere is the Gate 1 BELT window: the short emergency cooldown applies (tripDue)
		if k, kn := r.kitRead(s); kn && k.HP == 0 {
			emergency = true
		}
	}
	if why2, ok := r.objectiveKitTrip(s); ok && known {
		hard = true // the hold it answers has no other end
		plan.Potions = true
		why = append(why, why2)
	}
	if known {
		threshold := t.ResupplyPotions
		if p.InTown() {
			threshold = t.ResupplyPotions * 2
			// the doubled town floor is capped by what the belt can hold (never below the field floor): a floor the belt cannot
			// hold is never met, the shop buys nothing, and the next arrival asks again
			if c := resource.HealingCapacity(r.resInput(s), r.snapTuning(s)); c > 0 && threshold > c {
				threshold = max(c, t.ResupplyPotions)
			}
		}
		// Recovery suppresses potion trips from the field (an empty purse buys nothing), not the visit already under way:
		// in town with no healing potion and gold for one the shop opens (potionFloor caps it, the kit gold stays).
		// Gate 1 20261103: left Rogue Encampment with 185 gold and 0 potions, 3 virtual minutes outside town unhealed.
		if healing < threshold && kitGold >= r.e.Tune.Resource.KitPotionGold && !trip.Futile && (!broke || (p.InTown() && healing == 0)) {
			plan.Potions = true
			why = append(why, fmt.Sprintf("%d healing potions", healing))
			emergency = healing == 0
		}
		if full >= t.InvFullPct && !r.packFullQuiet() {
			hard = true
			plan.Sell, plan.Stash, plan.Identify = true, true, true
			why = append(why, fmt.Sprintf("inventory %d%% full", full))
		}
	}
	// valuables were left on the ground for lack of room: make room (sell, stash, identify) and come back for them.
	// Pack >= 80 percent only, so a lone 2x3 item that does not fit a nearly empty pack cannot loop trips; the trip
	// rides the same gates as every routine trip (boss run, no-portal step, cooldown) in tripDue.
	// Need-driven (card stalls, owner 2026-12-05, the Kolbot/SoloLeveling rule: ideas only): below that line the trip is
	// also raised when something in the pack can be sold, at most once per town.makeRoomMin minutes after any trip; with
	// nothing to sell it stays quiet (a pack of keepers does not loop trips). The 80 percent line stays the fallback.
	// V (Neo log 2026-12-05 10:14 to 10:21): five items left with the pack at 70 to 77 percent and no trip.
	if lb, ok := r.d.Loot.(leftBehinder); ok && known && !p.InTown() && !r.packFullQuiet() && (full >= r.e.Tune.Town.LeftBehindPackPct || r.makeRoomDue(s)) {
		if n := lb.LeftBehind(); n > 0 {
			hard = true
			plan.Sell, plan.Stash, plan.Identify = true, true, true
			why = append(why, fmt.Sprintf("loot: pack full, %d valuable item(s) left on the ground", n))
		}
	}
	// Without a town portal scroll the trip is a walk of about a minute each way: one junk item is not worth it (D2DLOOP r22,
	// V live: a trip every 6 virtual minutes, about 40 % of the farming time, for 1 to 2 items and 2 to 30 gold).
	sellMin := r.e.Tune.Resource.PovertySellMin // XPGAP knob, 0 = the built-in minimums
	if sell, left := r.sellableOnce(s), r.povertySellLeft(); r.inPoverty() && sell > left &&
		povertySellOK(sell, r.resInput(s).HasTP, sellMin, r.e.Tune.Town.PovertyWalkMinItems, r.e.Tune.Town.PovertyPortalMinItems) {
		// poor: junk is the quickest gold, sell it before anything else (one item is enough, the pack need not be full); also in town:
		// Questy 2026-11-26 stood in the camp with 7 sellable items and 19 gold, and every visit skipped the sell chore
		hard = true
		plan.Sell, plan.Potions = true, p.Gold >= r.e.Tune.Resource.KitPotionGold
		why = append(why, fmt.Sprintf("poverty: %d items to sell, %d gold", sell, p.Gold))
	} else if !p.InTown() && p.Gold < t.GearMinGold && lowGoldSellOK(r.sellableOnce(s), r.resInput(s).HasTP, t.SellMinItems, sellMin, r.e.Tune.Town.PovertyWalkMinItems, r.e.Tune.Town.PovertyPortalMinItems) {
		hard = true
		plan.Sell, plan.Potions = true, p.Gold >= r.e.Tune.Resource.KitPotionGold
		why = append(why, fmt.Sprintf("%d items to sell, %d gold", r.sellableOnce(s), p.Gold))
	}
	if p.InTown() && (p.LifePct() < 100 || p.ManaPct() < 100) {
		hard = true
		plan.Heal = true
		why = append(why, "heal")
	}
	if r.d.Town != nil && s.Inventory != nil && !r.cfg.IgnoreTownAdvice {
		if bad, reason := r.d.Town.NeedsTrip(s); bad {
			plan.Potions, plan.Sell, plan.Stash, plan.Identify = true, true, true, true
			why = append(why, reason)
			hard = hard || !restockReason(reason)
		}
	}
	if w := r.mercWanted(s); w != "" {
		hard = true
		why = append(why, "merc: "+w)
	}
	if len(why) == 0 {
		return plan, false, false
	}
	if !hard && !emergency && !p.InTown() && healing > 0 && !r.tripWorthIt(s) {
		return ChorePlan{}, false, false
	}
	plan.Repair = plan.Potions || plan.Sell
	plan.Reason = fmt.Sprint(why)
	return plan, emergency, true
}

// tripState is tripDue that also says whether the trip is an emergency one (engaged.go holds routine trips only).
func (r *Runner) tripState(s *d2.Snapshot) (due, emergency bool) {
	if !r.bossRun.Load() {
		r.bossHeldLogAt.Store(0) // the "boss trip held" throttle is per boss run
	}
	plan, emergency, ok := r.choresDue(s)
	if !ok {
		return false, false
	}
	if !emergency && r.holdForReward(s, plan) { // the same hold as needChores: no cancel for a trip that will not start
		return false, emergency
	}
	// A routine trip (full pack, worn gear) waits until the boss run is over: it cancels the fight and the boss heals while
	// the character shops (V live: Blood Raven went back to 100 percent three times). The boss script has its own escape.
	if r.bossRun.Load() && !emergency {
		return false, emergency
	}
	if r.bossRun.Load() && emergency {
		if rule := r.bossTripRule(s, plan); rule != "" {
			r.logBossTripHeld(s, plan, rule)
			return false, emergency
		}
	}
	if r.noTP.Load() { // Constraints.NoTownPortal (Ancients): the step must not be interrupted by a trip
		return false, emergency
	}
	gap := sec(r.cfg.ResupplyCooldownSec)
	if emergency {
		gap /= 4
	}
	now := r.e.Clock.Now()
	return now.Sub(r.getLastTrip()) >= gap, emergency
}
