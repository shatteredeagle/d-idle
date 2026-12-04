package scenario

import "testing"

// The tier's `debug clearinv` must run before the pack potions of the row, or the arena kit is wiped (V clips
// 2026-12-04: 8 hp1 and 6 mp1 gone, the hero started with 4 Minor Healing; card bossbehaviour). Both classes.
func TestPackPotionsComeAfterTierClear(t *testing.T) {
	for _, class := range gearClasses {
		s := gearScenario(class, func(p *Pre) {
			p.Items = []Item{{Code: "hp1", Count: 3}, {Code: "mp1", Count: 2}}
		})
		su, err := BuildSetup(s, class, 1)
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		clear, hp, mp := -1, 0, 0
		for i, sd := range su.Seeds {
			switch {
			case sd.Kind == SeedClear:
				clear = i
			case sd.Code == "hp1" && sd.Kind == SeedKit && clear >= 0 && i > clear:
				hp++
			case sd.Code == "mp1" && sd.Kind == SeedKit && clear >= 0 && i > clear:
				mp++
			}
		}
		if clear < 0 || hp < 3 || mp < 2 {
			t.Errorf("%s: clear at %d, potions after it hp1 %d mp1 %d, want at least 3 and 2", class, clear, hp, mp)
		}
		for _, v := range su.Verbs {
			if v.Line == "debug give hp1 pack" || v.Line == "debug give mp1 pack" {
				t.Errorf("%s: potion verb %q still runs before the tier clear", class, v.Line)
			}
		}
	}
}

// A naked hero invalidates a behaviour measurement (owner observation 2026-12-04, Sorceress clip): the T10 tier of both
// classes names torso, weapon, head, gloves, boots and belt (the Paladin also the shield), and the run-start check
// (CompareWorn on the live `items` read, BLOCKED before the run start) reports every one of them missing for an empty read.
func TestTierSlotsAndNakedRead(t *testing.T) {
	for class, want := range map[string][]string{
		"Paladin":   {"rhand", "lhand", "torso", "head", "gloves", "feet", "belt"},
		"Sorceress": {"rhand", "torso", "head", "gloves", "feet", "belt"},
	} {
		gt, _, err := ResolveGearTier(class+"/T10", class)
		if err != nil {
			t.Fatal(err)
		}
		have := map[string]bool{}
		for _, it := range gt.Items {
			have[it.Slot] = true
		}
		for _, s := range want {
			if !have[s] {
				t.Errorf("%s T10 has no %s", class, s)
			}
		}
		if d := gt.CompareWorn(nil); len(d) != len(gt.Items) {
			t.Errorf("%s: a naked read gives %d differences, want %d", class, len(d), len(gt.Items))
		}
	}
}
