package town

import (
	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/town/belt"
)

// Read-only accessors for the pickup appetite band (internal/appetite). They only report numbers the town already
// computes for its own chores; none of them changes a decision.

// UpcomingCosts is what the next upkeep round costs now: the repair estimate of the worn gear, the planned shop spend
// and the revive price while the merc is dead.
func (t *Town) UpcomingCosts(s *d2.Snapshot) appetite.Costs {
	if s == nil || s.Player == nil || s.Inventory == nil {
		return appetite.Costs{}
	}
	return appetite.Costs{
		Repair: t.repairEstimate(s),
		Shop:   t.PlannedSpend(s),
		Revive: deadMercRevive(d2.FindMerc(s), s.Player.Level),
	}
}

// CycleCosts is the worst case of one upkeep round at the hero's level: every worn item repaired from zero durability,
// an empty belt and the scroll target refilled, one merc revive (the live merc's level, else the level a hire offers).
func (t *Town) CycleCosts(s *d2.Snapshot) appetite.Costs {
	if s == nil || s.Player == nil || s.Inventory == nil {
		return appetite.Costs{}
	}
	return appetite.Costs{
		Repair: t.fullRepairCost(s),
		Shop:   t.fullRefillCost(s),
		Revive: mercReviveAt(d2.FindMerc(s), s.Player.Level),
	}
}

// BotReserve is the gold the bot never spends on optional buys: the minimal kit and the reserve line (beltBuyReserve).
func (t *Town) BotReserve() int { return t.beltBuyReserve() }

// AppetiteWealth is the stash gold minus the upcoming costs minus the bot reserve (purse gold is ignored).
func (t *Town) AppetiteWealth(s *d2.Snapshot) int {
	if s == nil || s.Player == nil {
		return 0
	}
	return appetite.Wealth(s.Player.StashGold, t.UpcomingCosts(s), t.BotReserve())
}

// fullRepairCost prices every worn item with durability as if it had none left.
func (t *Town) fullRepairCost(s *d2.Snapshot) int {
	sum := 0
	for _, u := range s.Inventory.Container(d2.ContEquipment) {
		if u.Item == nil {
			continue
		}
		b := t.base(u)
		st, err := t.unitStats(u.Addr)
		if b == nil || err != nil || st.Get(statMaxDurability) <= 0 {
			continue
		}
		f := data.PriceFacts{Identified: u.Item.Identified(), Ethereal: u.Item.Ethereal(),
			Low: u.Item.Quality == d2.QualityLow, MaxDur: int(st.Get(statMaxDurability))}
		if st.Has(statDefence) {
			f.Defence = int(st.Get(statDefence))
		}
		sum += b.RepairPrice(f)
	}
	return sum
}

// fullRefillCost prices an empty belt at the build's plan plus the portal scroll target.
func (t *Town) fullRefillCost(s *d2.Snapshot) int {
	band := t.plan(s.Player)
	empty := belt.State{Slots: belt.Slots(t.e.Data, s.Inventory), Count: map[belt.Kind]int{}}
	want := band.Want(empty, 100)
	r := t.e.Tune.Resource
	return (want[belt.HP]+want[belt.RV])*r.KitPotionGold + want[belt.MP]*mpPriceEstimate + t.tune().TPScrollTarget*r.KitTPGold
}

// deadMercRevive is the revive price while the merc is listed dead, else 0.
func deadMercRevive(mc d2.Merc, clvl int) int {
	if !mc.Present || mc.Alive {
		return 0
	}
	return mercReviveAt(mc, clvl)
}

// mercReviveAt prices a revive at the merc's level, else at the level a hire offers at clvl (docs/sellskip.md 3: U when
// the level is unread).
func mercReviveAt(mc d2.Merc, clvl int) int {
	lvl := mc.Level
	if lvl <= 0 {
		lvl = merc.OfferedLevel(clvl, 0)
	}
	return merc.ReviveCost(lvl)
}
