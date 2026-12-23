package leveler

import (
	"strings"
	"testing"

	"d2lod-bot/internal/gearscore"
	"d2lod-bot/internal/plandata"
)

// sldecision 2026-12-22 (card slbuildsdata): the shipped class default is the SoloLeveling start build for every class
// but the Paladin (decision D4 of 2026-12-21 waits for one earned replication). The table loads as a leveler build of
// its class and the gear scorer rates by it: caster Sorceress and melee Barbarian get different rows.
func TestShippedDefaultIsSoloLeveling(t *testing.T) {
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	w, err := gearscore.Default()
	if err != nil {
		t.Fatal(err)
	}
	item := gearscore.Item{Slot: "ring", FCR: 10, LifeLeech: 6}
	var scores [2]float64
	for i, class := range []string{"sorceress", "barbarian"} {
		b, err := cat.DefaultForClass(class)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(b.DefaultVariant, "sololeveling_"+class+"_") {
			t.Errorf("%s: default table %q is not a sololeveling build", class, b.DefaultVariant)
		}
		lb, err := LoadBuild(b.DefaultVariant, "")
		if err != nil || lb.Class != class || len(lb.Rows) == 0 {
			t.Fatalf("%s: %q does not parse as a leveler build: %v", class, b.DefaultVariant, err)
		}
		r, err := w.Score(item, gearscore.Hero{Class: class, Build: b.DefaultVariant, Level: 30}, nil)
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		scores[i] = r.Score
	}
	if scores[0] == scores[1] {
		t.Errorf("caster and melee default builds score the ring alike: %v", scores)
	}
	if p, err := cat.DefaultForClass("paladin"); err != nil || p.ID != "paladin_hammerdin" {
		t.Errorf("paladin default must stay the Hammerdin until D4 is read: %v %v", p, err)
	}
}
