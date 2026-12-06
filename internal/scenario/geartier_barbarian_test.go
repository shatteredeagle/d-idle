package scenario

import "testing"

// The Barbarian table loads, every tier is a whole kit and wears only items the default table's strength allows
// (30 base, 45 from clvl 14, 60 from clvl 24). reqstr values are U (memory of the 1.14d base tables); Paladin and
// Necromancer are the regression (their own tests) and an unknown class stays an error.
func TestBarbarianTiersLoad(t *testing.T) {
	str := map[string]int{"T10": 30, "T18": 45, "T24": 60, "T30": 60}
	req := map[string]int{"hax": 0, "2ax": 43, "mpi": 49, "buc": 12, "lrg": 34, "kit": 50, "hla": 20, "brs": 30, "skp": 15, "hlm": 26,
		"fhl": 41, "vgl": 0, "mgl": 25, "tgl": 45, "lbt": 0, "mbt": 30, "vbl": 0, "mbl": 25, "tbl": 45}
	f, err := LoadGearTierFile("Barbarian")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Tiers) != 4 {
		t.Fatalf("tiers %d", len(f.Tiers))
	}
	for name, s := range str {
		tr, _, err := ResolveGearTier("Barbarian/"+name, "Barbarian")
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range tr.Items {
			if r, ok := req[it.Code]; !ok || r > s {
				t.Errorf("%s: %s needs strength %d (known %v), the table gives %d", name, it.Code, r, ok, s)
			}
		}
		if tr.Entry == nil || tr.Entry.Clvl < tr.Clvl {
			t.Errorf("%s entry %+v", name, tr.Entry)
		}
	}
	if _, _, err := ResolveGearTier("Paladin/T18", "Barbarian"); err == nil {
		t.Error("a Paladin tier resolved for a Barbarian")
	}
	if _, err := LoadGearTierFile("Druid"); err == nil {
		t.Error("Druid has no table and must be an error naming it")
	}
}
