package scenario

import (
	"strings"
	"testing"
)

// The Necromancer table loads, every tier is a whole kit, wears only items its strength allows in BOTH candidate tables
// (15 base, 35 at clvl 18, 47 from clvl 21), and carries the Andariel kit. Paladin and Sorceress are the regression.
func TestNecromancerTiersLoad(t *testing.T) {
	str := map[string]int{"T10": 15, "T18": 35, "T24": 47, "T30": 47}
	// reqstr of the codes used, from armor.tsv of the install (V); wands need none.
	req := map[string]int{"wnd": 0, "ywn": 0, "bwn": 0, "gwn": 0, "ne1": 12, "ne3": 18, "ne5": 25, "lea": 15, "brs": 30, "skp": 15, "hlm": 26,
		"bhm": 25, "vgl": 0, "mgl": 25, "tgl": 45, "lbt": 0, "mbt": 30, "vbl": 0, "mbl": 25, "tbl": 45}
	f, err := LoadGearTierFile("Necromancer")
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range str {
		tr, _, err := ResolveGearTier("Necromancer/"+name, "Necromancer")
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range tr.Items {
			r, ok := req[it.Code]
			if !ok || r > s {
				t.Errorf("%s: %s needs strength %d (known %v), the tables give %d", name, it.Code, r, ok, s)
			}
		}
		if e := tr.Entry; e == nil || !strings.HasPrefix(e.Source, "U:") || e.Clvl != tr.Clvl {
			t.Errorf("%s: entry must be a tagged U placeholder at the tier's level: %+v", name, e)
		}
		if f.Tiers[name].Clvl != tr.Clvl {
			t.Errorf("%s clvl", name)
		}
	}
	if len(f.Tiers) != 4 {
		t.Errorf("tiers %d", len(f.Tiers))
	}
}

func TestGearTierRefusesMissingSlot(t *testing.T) {
	const tier = `{"clvl":10,"items":[%s]}`
	all := map[string]string{"rhand": "wnd", "torso": "lea", "head": "skp", "gloves": "vgl", "feet": "lbt", "belt": "vbl"}
	build := func(skip string) []byte {
		var items []string
		for _, s := range requiredGearSlots {
			if s != skip {
				items = append(items, `{"slot":"`+s+`","code":"`+all[s]+`"}`)
			}
		}
		return []byte(`{"version":"didle.geartiers/1","class":"Necromancer","tiers":{"T10":` + strings.Replace(tier, "%s", strings.Join(items, ","), 1) + `}}`)
	}
	if _, err := parseGearTierFile(build(""), "Necromancer"); err != nil {
		t.Fatalf("a whole kit: %v", err)
	}
	for _, skip := range requiredGearSlots {
		if _, err := parseGearTierFile(build(skip), "Necromancer"); err == nil || !strings.Contains(err.Error(), skip) {
			t.Errorf("without %s: %v", skip, err)
		}
	}
}

func TestNecromancerKitHasAntidotes(t *testing.T) {
	f, err := LoadGearTierFile("Necromancer")
	if err != nil {
		t.Fatal(err)
	}
	for name, tier := range f.Tiers {
		n := 0
		for _, k := range tier.Kit {
			if k.Code == "yps" {
				n += k.Count
			}
		}
		if n < 2 {
			t.Errorf("%s: %d antidotes", name, n)
		}
	}
}
