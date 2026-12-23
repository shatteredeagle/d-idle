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
	// card amazonrowline: back to the evidence line (the 60/70 raise fired about a hit early)
	if ama.RetreatPct != 45 || ama.NoPotionRetreatPct != 60 {
		t.Errorf("amazon lines: %d/%d", ama.RetreatPct, ama.NoPotionRetreatPct)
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
	if sor.RetreatPct != 40 || sor.NoPotionRetreatPct != 60 || pal.RetreatPct != 45 {
		t.Errorf("neighbour rows changed: sor %d pal %d", sor.RetreatPct, pal.RetreatPct)
	}
}
