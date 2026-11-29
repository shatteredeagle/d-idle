package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/supply"
)

// V lab 2026-11-29 (docs/probes/sorceress-proof-2026-11-29.md section 7, seeds 11 to 13): a caster that drank one of its two mana potions between
// the town and Black Marsh was refused the next guarded hop ("1 mana potions < 2"), 11 times, and never entered the Catacombs
// (clvl 15 to 16 for 700 virtual minutes). A hero already out in a field walks on with a kit that merely thinned (the mid-route
// verdict); in town the hop keeps the strict kit; a hero with none left is still turned round. Two casters.
func TestHopGuardUsesTheLeaveVerdictInTheField(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Necromancer} {
		for _, mana := range []int{0, 1, 2} {
			g := newRig(t)
			g.r.d.Catalog = manaCatalog{}
			g.r.e.Tune.Town.Plan = 2
			var items []d2.Unit
			for i := 0; i < mana; i++ {
				items = append(items, d2.Unit{ID: uint32(10 + i), Type: d2.TypeItem, Class: 6, Item: &d2.Item{Where: d2.ContInventory}})
			}
			g.w.set(func(w *world) { w.class, w.level, w.items = class, 15, items })
			// healing and portals are not what this test is about: the plan asks none, the mana line asks the shipped 2
			g.r.d.Town = fixedPlanner{Townsman: g.r.d.Town, pl: supply.Plan{Lines: []supply.PlanLine{{Line: supply.Mana, Min: 2}}}}
			g.r.poll()
			s := g.r.latest()
			const tamoe, blackMarsh, town = 7, 6, 1
			strict := g.r.hopGuardWhy(s, tamoe, town)
			field := g.r.hopGuardWhy(s, tamoe, blackMarsh)
			// the rig carries no portal or healing potion, so the hop is closed for those too: read the mana part only
			if mana < 2 && strict == "" {
				t.Errorf("%v mana %d: from town the hop must stay closed on the kit", class, mana)
			}
			if mana == 2 && strings.Contains(strict, "mana potions") {
				t.Errorf("%v mana %d: complete kit refused: %q", class, mana, strict)
			}
			if mana >= 1 && strings.Contains(field, "mana potions") {
				t.Errorf("%v mana %d: a hero in the field was refused on a thinned kit: %q", class, mana, field)
			}
			if mana == 0 && field == "" {
				t.Errorf("%v mana 0: a hero with nothing left must still turn round", class)
			}
		}
	}
}
