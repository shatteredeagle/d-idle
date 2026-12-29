package town

import (
	_ "embed"
	"encoding/json"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// SupplyRow is one class's supply override (supplypolicy.json). A nil field keeps the global knob.
type SupplyRow struct {
	BeltTrigger      *int `json:"beltTrigger"`
	TripMinHPPotions *int `json:"tripMinHPPotions"`
	// PotionsFirstGold: under this much gold buyScrolls tops portal scrolls up to one only (the rest of the gold stays for
	// potions, which the visit buys first). Nil or 0 = today's scroll target.
	PotionsFirstGold *int `json:"potionsFirstGold"`
	// AmmoFirstQty (knob town.ammoFirst): a launcher or thrower hero at or under this many rounds in the quiver or stack
	// puts ammo before potions and scrolls. Nil or 0 = no ammo priority for the class.
	AmmoFirstQty *int `json:"ammoFirstQty"`
	// MeleeExit (knob town.ammoMeleeExit): a bow-path hero of this class whose quiver is empty and whose gold is under the
	// arrow price takes the launcher off and fights bare-handed until the arrows are affordable. Nil or false = never.
	MeleeExit bool `json:"meleeExit"`
}

//go:embed supplypolicy.json
var supplyJSON []byte

var supplyRows = func() map[string]SupplyRow {
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(supplyJSON, &raw); err != nil {
		panic("town: supplypolicy.json: " + err.Error())
	}
	m := map[string]SupplyRow{}
	for k, v := range raw {
		if k == "_why" {
			continue
		}
		if _, err := d2.TraitsByName(k); err != nil { // an unknown class is an error, never a silent row
			panic("town: supplypolicy.json: " + err.Error())
		}
		var r SupplyRow
		if err := json.Unmarshal(v, &r); err != nil {
			panic("town: supplypolicy.json " + k + ": " + err.Error())
		}
		m[k] = r
	}
	return m
}()

// SupplyPolicy returns the effective belt trigger and minimum healing potions for a class. With town.classSupply 0 (the
// default) it is the global knobs, byte for byte; with 1 the class row of supplypolicy.json overrides them.
func SupplyPolicy(tn *env.TownTuning, c d2.Class) (beltTrigger bool, minHP int) {
	beltTrigger, minHP = tn.BeltTrigger > 0, tn.TripMinHPPotions
	if tn.ClassSupply == 0 {
		return
	}
	row := supplyRows[c.String()]
	if row.BeltTrigger != nil {
		beltTrigger = *row.BeltTrigger > 0
	}
	if row.TripMinHPPotions != nil {
		minHP = *row.TripMinHPPotions
	}
	return
}

// PotionsFirstGold is the class's gold floor under which the shop keeps a single portal scroll and leaves the rest of the
// purse for potions. 0 (no row, no field, or both town.classSupply and town.potionsFirst 0) = today's scroll target.
func PotionsFirstGold(tn *env.TownTuning, c d2.Class) int {
	if tn.ClassSupply == 0 && tn.PotionsFirst == 0 {
		return 0
	}
	if v := supplyRows[c.String()].PotionsFirstGold; v != nil {
		return *v
	}
	return 0
}
