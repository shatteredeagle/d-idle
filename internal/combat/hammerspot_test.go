package combat

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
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

// hammerTick (card wiring): a Blessed Hammer build steps to its standing spot against a lone target within reach; a
// build without a spot row, a hostile in contact, no recent cast and the driver knob off all leave the hero where it stands.
func TestHammerTickStepsToSpot(t *testing.T) {
	ctx := context.Background()
	h, w := hammerWorld(t, d2.Paladin, "hammerdin")
	w.snap.Monsters = append(w.snap.Monsters, mon(300, 1, 106, 100)) // a still target 6 subtiles east, none in contact
	tg := Target{Unit: w.snap.Monsters[0], Name: "fallen", Dist: 6}
	acted, err := h.f.hammerTick(ctx, w.snap, &tg, castJustNow(h))
	if err != nil {
		t.Fatal(err)
	}
	if !acted || len(w.walkedTo) != 1 || h.f.HammerSteps() != 1 {
		t.Fatalf("acted %v walked %v steps %d", acted, w.walkedTo, h.f.HammerSteps())
	}
	if d := pdist(w.walkedTo[0], input.Point{X: 106, Y: 100}); d < 2 || d > 4 {
		t.Fatalf("spot %v is %v from the target", w.walkedTo[0], d)
	}
	// the gap between two steps
	if acted, _ := h.f.hammerTick(ctx, w.snap, &tg, castJustNow(h)); acted {
		t.Fatal("second step inside hammerStepGap")
	}
	cases := []struct {
		name string
		mut  func(h *harness, w *nworld, st *fightState)
	}{
		{"knob off", func(h *harness, w *nworld, st *fightState) { h.f.e.Tune.Combat.DeliveryUpkeep = 1 }},
		{"hostile in contact", func(h *harness, w *nworld, st *fightState) {
			w.snap.Monsters = append(w.snap.Monsters, mon(301, 1, 101, 100))
		}},
		{"target out of reach", func(h *harness, w *nworld, st *fightState) { tg.Dist = 20 }},
	}
	for _, c := range cases {
		h, w := hammerWorld(t, d2.Paladin, "hammerdin")
		w.snap.Monsters = append(w.snap.Monsters, mon(300, 1, 106, 100))
		tg = Target{Unit: w.snap.Monsters[0], Name: "fallen", Dist: 6}
		st := castJustNow(h)
		c.mut(h, w, st)
		if acted, _ := h.f.hammerTick(ctx, w.snap, &tg, st); acted || len(w.walkedTo) > 0 {
			t.Fatalf("%s: stepped to %v", c.name, w.walkedTo)
		}
	}
	// no recent cast: the step may not replace a cast
	h, w = hammerWorld(t, d2.Paladin, "hammerdin")
	w.snap.Monsters = append(w.snap.Monsters, mon(300, 1, 106, 100))
	tg = Target{Unit: w.snap.Monsters[0], Name: "fallen", Dist: 6}
	if acted, _ := h.f.hammerTick(ctx, w.snap, &tg, newFightState()); acted {
		t.Fatal("step replaced a cast")
	}
	// the Sorceress has no spot row: no silent default
	h, w = hammerWorld(t, d2.Sorceress, "fire")
	w.snap.Monsters = append(w.snap.Monsters, mon(300, 1, 106, 100))
	tg = Target{Unit: w.snap.Monsters[0], Name: "fallen", Dist: 6}
	if acted, _ := h.f.hammerTick(ctx, w.snap, &tg, castJustNow(h)); acted || len(w.walkedTo) > 0 {
		t.Fatalf("sorceress stepped to %v", w.walkedTo)
	}
}

// hammerWorld is a character that knows Blessed Hammer (skill 112) with an empty field and the driver knob on.
func hammerWorld(t *testing.T, class d2.Class, build string) (*harness, *nworld) {
	h, w := newClassWorld(t, class, map[int]int{112: 10}, map[int]string{112: "f5"}, nil)
	cat := classCat()
	cat.Skills[112] = &data.Skill{ID: 112, Key: "Blessed Hammer", Name: "Blessed Hammer", Mana: 4, ManaShift: 8, MinMana: 4, EType: "mag", LeftSkill: true, Range: "h2h"}
	h.f.SetCatalog(cat)
	h.f.Build = Build(build)
	h.f.e.Tune.Combat.DeliveryUpkeep = 2
	w.snap.Player.X, w.snap.Player.Y = 100, 100
	w.snap.Player.LeftSkill = 112
	return h, w
}
