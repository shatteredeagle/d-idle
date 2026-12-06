package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

func TestHammerSpotData(t *testing.T) {
	n := 0
	for _, p := range Profiles() {
		if len(p.HammerSpots) > 0 {
			n++
			if p.Class != "paladin" {
				t.Errorf("%s carries hammer spots", p.ProfileID())
			}
		}
	}
	if n == 0 {
		t.Fatal("no profile has hammer spots")
	}
	// two classes: the Paladin hammer profile has a row, the Sorceress has none and gets no silent default
	if r := ProfileFor(d2.Sorceress, "").HammerSpots; len(r) != 0 {
		t.Fatalf("sorceress rows %v", r)
	}
}

func TestHammerSpotChoice(t *testing.T) {
	var row *SpotRule
	for _, p := range Profiles() {
		if len(p.HammerSpots) > 0 {
			row = &p.HammerSpots[0]
			break
		}
	}
	target := input.Point{X: 100, Y: 100}
	hero := input.Point{X: 104, Y: 100}
	all := func(input.Point) bool { return true }
	got, ok := hammerSpot(row, hero, target, false, false, all)
	if !ok || pdist(got, target) < 2.5 || pdist(got, target) > 3.5 {
		t.Fatalf("still spot %v ok=%v", got, ok)
	}
	// the nearest free one to the hero when the first is blocked
	blocked := func(p input.Point) bool { return p != got }
	again, ok := hammerSpot(row, hero, target, false, false, blocked)
	if !ok || again == got {
		t.Fatalf("blocked spot returned again: %v", again)
	}
	// a walking target stands the hero farther, a big one farther still
	w, _ := hammerSpot(row, hero, target, true, false, all)
	b, _ := hammerSpot(row, hero, target, true, true, all)
	if !(pdist(w, target) > pdist(got, target)) || !(pdist(b, target) > pdist(w, target)) {
		t.Fatalf("distances still %.1f walking %.1f big %.1f", pdist(got, target), pdist(w, target), pdist(b, target))
	}
	// nothing free: no spot, the caller casts where it stands
	if _, ok := hammerSpot(row, hero, target, false, false, func(input.Point) bool { return false }); ok {
		t.Fatal("a spot was returned with every cell blocked")
	}
}

func TestValidateSpots(t *testing.T) {
	ok := SpotRule{Name: "x", Still: []SpotOffset{{3, 0}}, Walking: []SpotOffset{{5, 0}}, Source: "U"}
	if err := validateSpots([]Profile{{Class: "x", HammerSpots: []SpotRule{ok}}}); err != nil {
		t.Fatal(err)
	}
	bad := []SpotRule{{Name: "", Still: ok.Still, Walking: ok.Walking, Source: "U"}, {Name: "x", Walking: ok.Walking, Source: "U"},
		{Name: "x", Still: []SpotOffset{{0, 0}}, Walking: ok.Walking, Source: "U"}, {Name: "x", Still: ok.Still, Walking: ok.Walking}}
	for _, r := range bad {
		if validateSpots([]Profile{{Class: "x", HammerSpots: []SpotRule{r}}}) == nil {
			t.Errorf("%+v accepted", r)
		}
	}
}

// standSpot (card palskills): the fight's call of the chooser. Off by default (row.Stand), two classes through the same
// row type: a Paladin hammer ring and a synthetic Sorceress row for a self-centred area skill.
func TestStandSpotWiring(t *testing.T) {
	h := newHarness(t)
	row := func(name string, stand bool) SpotRule {
		return SpotRule{Name: name, Still: []SpotOffset{{Dist: 3, Deg: 0}}, Walking: []SpotOffset{{Dist: 5, Deg: 180}}, BigExtra: 1, Stand: stand, Source: "U test"}
	}
	tgt := Target{Unit: d2.Unit{X: 100, Y: 100, Mode: d2.MonModeStand}}
	far := input.Point{X: 110, Y: 100}
	for _, class := range []string{"paladin", "sorceress"} {
		skill := map[string]string{"paladin": "Blessed Hammer", "sorceress": "Nova"}[class]
		off := &Profile{Class: class, HammerSpots: []SpotRule{row(skill, false)}}
		on := &Profile{Class: class, HammerSpots: []SpotRule{row(skill, true)}}
		if _, ok := h.f.standSpot(off, skill, far, tgt); ok {
			t.Errorf("%s: a row without Stand must not walk", class)
		}
		if _, ok := h.f.standSpot(on, "Other", far, tgt); ok {
			t.Errorf("%s: another skill has no row", class)
		}
		pt, ok := h.f.standSpot(on, skill, far, tgt)
		if !ok || pt != (input.Point{X: 103, Y: 100}) {
			t.Errorf("%s: spot %v ok=%v, want 3 east of the target", class, pt, ok)
		}
		if _, ok := h.f.standSpot(on, skill, input.Point{X: 103, Y: 101}, tgt); ok {
			t.Errorf("%s: already on the ring, no walk", class)
		}
		walker := tgt
		walker.Unit.Mode = monModeWalk
		if pt, _ := h.f.standSpot(on, skill, far, walker); pt != (input.Point{X: 95, Y: 100}) {
			t.Errorf("%s: walking target spot %v", class, pt)
		}
	}
	if _, ok := h.f.standSpot(nil, "x", far, tgt); ok {
		t.Error("nil profile")
	}
}

func TestShippedSpotRowsStandOff(t *testing.T) {
	n := 0
	for _, p := range Profiles() {
		for _, r := range p.HammerSpots {
			n++
			if r.Stand {
				t.Errorf("%s: %s ships with Stand on before the arena pair", p.ProfileID(), r.Name)
			}
		}
	}
	if n == 0 {
		t.Fatal("no shipped spot rows")
	}
}
