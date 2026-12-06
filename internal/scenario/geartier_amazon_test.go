package scenario

import "testing"

// The Amazon table loads, every tier is a whole kit and wears only items the default bow table's attributes allow
// (str 27 and dex 28 from clvl 14: base 20/25 plus the rows of build-amazon_bow_normal30.json). Requirements are U
// (memory of the 1.14d base tables) except the Hunter's Bow dex 28 (V docs/gear.md). The quiver rides in the left hand.
// Barbarian is the regression (its own test) and an unknown class stays an error.
func TestAmazonTiersLoad(t *testing.T) {
	const str, dex = 27, 28
	reqStr := map[string]int{"hla": 20, "stu": 27, "skp": 15, "hlm": 26, "vgl": 0, "mgl": 25, "lbt": 0, "vbl": 0, "mbl": 25, "hbw": 0, "aqv": 0}
	reqDex := map[string]int{"hbw": 28}
	f, err := LoadGearTierFile("Amazon")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Tiers) != 3 {
		t.Fatalf("tiers %d", len(f.Tiers))
	}
	for _, name := range []string{"T14", "T18", "T22"} {
		tr, label, err := ResolveGearTier("Amazon/"+name, "Amazon")
		if err != nil || label != "Amazon/"+name {
			t.Fatal(label, err)
		}
		slots := map[string]string{}
		for _, it := range tr.Items {
			slots[it.Slot] = it.Code
			r, ok := reqStr[it.Code]
			if !ok || r > str || reqDex[it.Code] > dex {
				t.Errorf("%s: %s needs strength %d dex %d (known %v), the table gives %d/%d", name, it.Code, r, reqDex[it.Code], ok, str, dex)
			}
		}
		if tr.Items[0].Slot != "rhand" || tr.Items[1].Slot != "lhand" {
			t.Errorf("%s: the bow goes on first, then the quiver", name)
		}
		if slots["rhand"] != "hbw" || slots["lhand"] != "aqv" {
			t.Errorf("%s: bow path wants hbw in rhand and aqv in lhand, got %v", name, slots)
		}
		if tr.Entry == nil || tr.Entry.Clvl != tr.Clvl {
			t.Errorf("%s entry %+v", name, tr.Entry)
		}
	}
	if _, _, err := ResolveGearTier("Barbarian/T18", "Amazon"); err == nil {
		t.Error("a Barbarian tier resolved for an Amazon")
	}
	if _, err := LoadGearTierFile("Assassin"); err == nil {
		t.Error("Assassin has no table and must be an error naming it")
	}
}
