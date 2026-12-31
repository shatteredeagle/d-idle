package town_test

import (
	"context"
	"slices"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// slchoreorder (M25): the audit wants "a shopped item is worn in the same visit". The gear shop (chore "gearshop")
// puts on what it buys inside its own step, after the potion shop and before the visit ends, so one Chores call
// leaves the upgrade on the body. The found-gear chore ("equip") stays before "sell" on purpose: moving it behind
// the shop would let the sale see an item the naked hero is about to wear (G1 attempt 6). Two classes, same rule.
func TestChoresWearTheShoppedItemInTheSameVisit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cls   d2.Class
		worn  map[string]int
		stock []string
		body  int
		want  string
	}{
		{"paladin armor", d2.Paladin, map[string]int{"qui": d2.BodyTorso}, []string{"stu"}, d2.BodyTorso, "stu"},
		{"amazon bow", d2.Amazon, map[string]int{"sbw": d2.BodyRHand}, []string{"hbw"}, d2.BodyRHand, "hbw"},
	} {
		r := shopRig(t, tc.cls, 10000+6000, tc.worn, tc.stock...)
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Sell: true})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if w := wornBody(r, tc.body); w == nil || w.Class != codeClass(r, tc.want) {
			t.Errorf("%s: worn %+v, want %s on after one visit", tc.name, w, tc.want)
		}
		var names []string
		for _, st := range rep.Steps {
			if st.Ran {
				names = append(names, st.Name)
			}
		}
		g := slices.Index(names, "gearshop")
		if g < 0 {
			t.Fatalf("%s: gearshop did not run: %v", tc.name, names)
		}
		// no equip step runs after the gear shop: the shop wore its own purchase
		if i := slices.Index(names, "equip"); i > g {
			t.Errorf("%s: equip after gearshop: %v", tc.name, names)
		}
		// the fixed order keeps equip ahead of sell and the gear shop behind the sale
		var all []string
		for _, st := range rep.Steps {
			all = append(all, st.Name)
		}
		e, s := slices.Index(all, "equip"), slices.Index(all, "sell")
		if e < 0 || s < 0 || e > s || s > slices.Index(all, "gearshop") {
			t.Errorf("%s: order %v, want equip < sell < gearshop", tc.name, all)
		}
	}
}
