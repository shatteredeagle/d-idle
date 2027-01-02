package bot

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/env"
	"d2lod-bot/internal/modevars"
	"d2lod-bot/internal/resource"
)

// priorArtLines is the opt-in treatment of card chickenprior (gates synthesis item 3): the softcore lines of
// SoloLeveling and Kolbot-SoloPlay (S, docs/research/gates-synthesis-2026-12-08.md C01 C04 C05 C10 C11). It lives in
// scenario rows only; no default moves.
var priorArtLines = map[string]float64{"combat.chickenPct": 10, "combat.drinkLifePct": 75, "combat.drinkManaPct": 55}

// TestChickenPriorDefaultsUnchanged: with no treatment main behaves as before (zero diff), in both modes and for two
// classes, and only the allowed range of the chicken knob widened. The softcore chicken default is 10 since card chickenpct
// (SoloLeveling LifeChicken softcore 10, hardcore 60: libs/config/<Class>.SoloLeveling.js:95-98, Tools/ToolsThread.js:698), so the
// prior-art treatment's chickenPct 10 now equals the default; the treatment still moves the drink lines.
func TestChickenPriorDefaultsUnchanged(t *testing.T) {
	regOnceModevars.Do(func() { env.RegisterKnobs(resource.Knobs) })
	ov, err := modevars.Load("../../data/modevars/hardcore.json", "hardcore", []string{"sorceress", "paladin"})
	if err != nil {
		t.Fatal(err)
	}
	soft, _, err := Config{}.BuildTuningFor(Softcore)
	if err != nil {
		t.Fatal(err)
	}
	if soft.Combat.ChickenPct != 10 || soft.Combat.DrinkLifePct != 55 || soft.Combat.DrinkManaPct != 25 {
		t.Errorf("softcore defaults moved: %+v", soft.Combat)
	}
	for _, class := range []string{"sorceress", "paladin"} {
		hc, _, err := Config{}.BuildTuningWith(Hardcore, ov, class)
		if err != nil {
			t.Fatal(err)
		}
		if hc.Combat.ChickenPct != 45 || hc.Combat.DrinkLifePct != soft.Combat.DrinkLifePct {
			t.Errorf("%s: hardcore overlay changed: %+v", class, hc.Combat)
		}
		// the treatment is an explicit override: it applies in both modes and an empty one changes nothing
		for _, m := range []Mode{Softcore, Hardcore} {
			var o *modevars.Overlay
			if m == Hardcore {
				o = ov
			}
			base, _, _ := Config{}.BuildTuningWith(m, o, class)
			same, _, _ := Config{Tuning: map[string]float64{}}.BuildTuningWith(m, o, class)
			if !reflect.DeepEqual(base, same) {
				t.Errorf("%s %s: empty override changed the tuning", class, m)
			}
			tr, warn, err := Config{Tuning: priorArtLines}.BuildTuningWith(m, o, class)
			if err != nil || len(warn) > 0 {
				t.Fatalf("%s %s: %v %v", class, m, err, warn)
			}
			if tr.Combat.ChickenPct != 10 || tr.Combat.DrinkLifePct != 75 || tr.Combat.DrinkManaPct != 55 {
				t.Errorf("%s %s: treatment not applied: %+v", class, m, tr.Combat)
			}
			if tr.Combat.DrinkLifePct <= tr.Combat.ChickenPct {
				t.Errorf("drink line must sit above the chicken line")
			}
		}
	}
}
