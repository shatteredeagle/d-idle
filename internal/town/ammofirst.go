package town

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/gear"
)

// Ammo before the kit (card ammofirst, knob town.ammoFirst, dark). Amazon arm SXA26685 sat at 0 arrows and 3 gold for
// 5800 vmin: the poverty kit (portal scroll plus potions) never held ammo, so the hero could not shoot, earned nothing and
// could not pay the arrows (V, bot logs).

// AmmoFirstQty is the class's ammo reserve: at or under this many rounds the hero buys ammo before potions and scrolls.
// 0 = no priority (town.ammoFirst 0, no class row, or no field).
func AmmoFirstQty(tn *env.TownTuning, c d2.Class) int {
	if tn.AmmoFirst == 0 {
		return 0
	}
	if v := supplyRows[c.String()].AmmoFirstQty; v != nil {
		return *v
	}
	return 0
}

// AmmoNeed is the ammo restock a hero must pay before anything else.
type AmmoNeed struct {
	Gold  int  // price of the restock lines (0 = nothing needed first)
	Empty bool // no round left: the hero cannot attack
}

// ammoRounds is the count of rounds the worn gear can shoot or throw.
func ammoRounds(e gear.Equipped) int {
	switch {
	case e.Launcher():
		if b, _, ok := gear.AmmoFor(e.Weapon); ok && e.Offhand != "" && gear.IsA(gear.TypeOf(e.Offhand), b.Type) {
			return e.OffhandQty
		}
	case e.Thrower():
		return e.WeaponQty
	}
	return 0
}

// AmmoFirst reports what the ammo costs in act (the vendor's price) when town.ammoFirst is on and the hero's rounds are
// at or under the class reserve; the zero value otherwise, so the callers (the bot's kit and poverty gates, the visit
// below) behave as before. It follows the gear policy of ammoPlan: nothing is planned for a weapon the player owns.
func (t *Town) AmmoFirst(s *d2.Snapshot, act int) AmmoNeed {
	if s == nil || s.Player == nil || s.Inventory == nil {
		return AmmoNeed{}
	}
	reserve := AmmoFirstQty(t.tune(), s.Player.Class)
	if reserve == 0 {
		return AmmoNeed{}
	}
	e, ok := t.gearOf(s)
	if !ok {
		return AmmoNeed{}
	}
	rounds := ammoRounds(e)
	if rounds > reserve {
		return AmmoNeed{}
	}
	codes := map[string]bool{}
	for c := range t.packCodes(s) {
		codes[c] = true
	}
	plan := t.ammoPlan(s.Player.Class.String(), e, codes)
	v, ok := gear.VendorForAct(act)
	if len(plan) == 0 || !ok {
		return AmmoNeed{}
	}
	n := AmmoNeed{Empty: rounds == 0}
	for _, p := range plan {
		n.Gold += purchaseCost(v.NPC, p)
	}
	return n
}
