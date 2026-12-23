package boss

import "testing"

// Card amazonandyrow: the Amazon has its own Andariel row with an earlier retreat line; the unscoped row and the other
// classes keep theirs (data only, no class check in Go).
func TestAmazonAndarielRow(t *testing.T) {
	ama, ok, err := pickEncounter(NameAndariel, Hero{Class: "amazon"})
	if err != nil || !ok || ama.Class != "amazon" || !ama.Enabled || ama.OnByDefault {
		t.Fatalf("amazon row: %+v ok=%v err=%v", ama, ok, err)
	}
	if err := ama.Validate(); err != nil {
		t.Fatal(err)
	}
	if ama.RetreatPct != 60 || ama.NoPotionRetreatPct != 70 {
		t.Errorf("amazon lines: %d/%d", ama.RetreatPct, ama.NoPotionRetreatPct)
	}
	// the line must clear the potion emergency line (30) with room for the walk, with and without potions
	if ama.retreatLine(View{Potions: 0}) <= 30+20 || ama.retreatLine(View{Potions: 3}) <= 30+20 {
		t.Errorf("retreat line leaves no room above the emergency line")
	}
	// another class without a row still takes the unscoped row, a class with a row keeps its own
	for _, h := range []Hero{{Class: "assassin"}, {Class: "druid"}} {
		e, ok, err := pickEncounter(NameAndariel, h)
		if err != nil || !ok || e.Class != "" || e.RetreatPct != 45 || e.NoPotionRetreatPct != 60 {
			t.Errorf("%s: unscoped row changed: %+v", h.Class, e)
		}
	}
	sor, _, _ := pickEncounter(NameAndariel, Hero{Class: "sorceress"})
	pal, _, _ := pickEncounter(NameAndariel, Hero{Class: "paladin", Melee: true})
	if sor.RetreatPct != 40 || pal.RetreatPct != 45 {
		t.Errorf("neighbour rows changed: sor %d pal %d", sor.RetreatPct, pal.RetreatPct)
	}
}
