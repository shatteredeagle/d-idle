package gearscore

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// The margin model of these tests is a fake MarginProvider built from hand-set heroes (U: every number below is a
// hand-set stand-in for internal/power, which this package does not import; the real provider is internal/leveler's
// gearmargin.go and is not wired here). The margin is the model's own shape: life the hero can spend (life plus the
// potions of the belt) divided by the life the reference pack takes while the hero kills it, the pack's damage being
// split over physical (cut by defence and block) and the four elements (cut by the capped resist).

type fakeHero struct {
	life, defence, block float64
	potion, baseCols     float64 // life one potion heals, belt columns worn at the base
	killSec, packDPS     float64 // seconds to kill the pack, its damage per second at no mitigation
	phys                 float64 // physical share of the pack damage; the rest is split by elem
	elem                 [4]float64
	monsterAR            float64
}

// fakeMargin is the provider; the heroes are keyed by class code.
type fakeMargin struct{ heroes map[string]fakeHero }

var casterHero = fakeHero{life: 250, defence: 150, block: 0, potion: 100, baseCols: 1, killSec: 8, packDPS: 60, phys: 0.2,
	elem: [4]float64{0.3, 0.2, 0.3, 0.2}, monsterAR: 1500}
var meleeHero = fakeHero{life: 450, defence: 600, block: 30, potion: 150, baseCols: 2, killSec: 5, packDPS: 90, phys: 0.5,
	elem: [4]float64{0.3, 0.2, 0.3, 0.2}, monsterAR: 1500}

func newFakeMargin() *fakeMargin {
	m := &fakeMargin{heroes: map[string]fakeHero{}}
	for _, c := range []string{"sor", "nec", "dru"} {
		m.heroes[c] = casterHero
	}
	for _, c := range []string{"pal", "bar", "ama", "ass"} {
		m.heroes[c] = meleeHero
	}
	return m
}

func (m *fakeMargin) margin(h Hero, base fakeHero, life, def, block int, res [4]int, cols int) float64 {
	hp := base.life + float64(life)
	spend := hp + base.potion*4*(base.baseCols+float64(cols))
	capRaw := d2.ResistTable.BaseCap + h.MaxResBonus - d2.Difficulty(h.Difficulty).ResistPenalty()
	pen := d2.Difficulty(h.Difficulty).ResistPenalty()
	d := base.defence + float64(def)
	hit := base.monsterAR / (base.monsterAR + d)
	b := math.Min(base.block+float64(block), 75) / 100
	taken := base.phys * hit * (1 - b)
	for i := range res {
		eff := math.Max(float64(min(res[i], capRaw)+pen), -100)
		taken += (1 - base.phys) * base.elem[i] * (1 - eff/100)
	}
	return spend / (taken * base.packDPS * base.killSec)
}

func (m *fakeMargin) ItemMargin(h Hero, it Item, worn *Item) (float64, error) {
	base, ok := m.heroes[ClassOf(h)]
	if !ok {
		return 0, fmt.Errorf("fake margin: no hand-set hero for class %q", h.Class)
	}
	// the hero wears the worn piece: its totals are in h.Resist; the base life, defence and block do not include it
	var w Item
	if worn != nil {
		w = *worn
	}
	rest := h.Resist
	for i := range rest {
		rest[i] -= w.Resist[i]
	}
	with := [4]int{}
	for i := range with {
		with[i] = rest[i] + it.Resist[i]
	}
	cols := 0
	if it.Slot == "belt" {
		cols = it.BeltColumns - w.BeltColumns
	}
	a := m.margin(h, base, it.Life-w.Life, it.Defense-w.Defense, it.Block-w.Block, with, cols)
	b := m.margin(h, base, 0, 0, 0, h.Resist, 0)
	return a - b, nil
}

// pass-through errors: a provider that cannot read names what it could not
type failMargin struct{}

func (failMargin) ItemMargin(Hero, Item, *Item) (float64, error) {
	return 0, errors.New("provider cannot read the hero")
}

func TestDerivedDefenseTwoClasses(t *testing.T) {
	w, m := load(t), newFakeMargin()
	sor, err := w.DerivedDefenseWeights(m, "sor", "sololeveling_sorceress_cold", DefenseUnit)
	if err != nil {
		t.Fatal(err)
	}
	pal, err := w.DerivedDefenseWeights(m, "pal", "sololeveling_paladin_smiter", DefenseUnit)
	if err != nil {
		t.Fatal(err)
	}
	hs := Hero{Class: "sor", Build: "sololeveling_sorceress_cold", Level: 30, Str: 60, Dex: 60}
	hp := Hero{Class: "pal", Build: "sololeveling_paladin_smiter", Level: 30, Str: 100, Dex: 60}
	v := func(dw DefenseWeights, h Hero, it Item) float64 {
		x, err := dw.Value(h, it, nil)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	for _, c := range []struct {
		name string
		dw   DefenseWeights
		h    Hero
	}{{"sorceress", sor, hs}, {"paladin", pal, hp}} {
		life, res := v(c.dw, c.h, Item{Slot: "ring", Life: 40}), v(c.dw, c.h, Item{Slot: "ring", Resist: [4]int{20, 0, 0, 0}})
		if !(life > 0 && res > 0) {
			t.Errorf("%s: +40 life %v, +20 fire %v, want both positive", c.name, life, res)
		}
		if v(c.dw, c.h, Item{Slot: "ring", Life: 80}) <= life {
			t.Errorf("%s: more life must be worth more", c.name)
		}
		if def := v(c.dw, c.h, Item{Slot: "body", Defense: 300}); def <= 0 {
			t.Errorf("%s: defence worth %v", c.name, def)
		}
		if bl := v(c.dw, c.h, Item{Slot: "shield", Block: 20}); bl <= 0 {
			t.Errorf("%s: block worth %v", c.name, bl)
		}
		if bc := v(c.dw, c.h, Item{Slot: "belt", BeltColumns: 3}); bc <= 0 {
			t.Errorf("%s: belt with a column more worth %v", c.name, bc)
		}
		t.Logf("%-10s +40 life %.2f  +20 fire %.2f  +300 def %.2f  +20 block %.2f  3-column belt %.2f", c.name, life, res,
			v(c.dw, c.h, Item{Slot: "body", Defense: 300}), v(c.dw, c.h, Item{Slot: "shield", Block: 20}), v(c.dw, c.h, Item{Slot: "belt", BeltColumns: 3}))
	}
	// the same stat is worth different amounts to different builds: block is nothing to the caster that has none and
	// capped for the melee hero already near the cap; defence matters more with a physical pack
	if a, b := v(sor, hs, Item{Slot: "body", Defense: 300}), v(pal, hp, Item{Slot: "body", Defense: 300}); a == b {
		t.Errorf("defence is worth the same %v to both classes", a)
	}
	// resist headroom (ours, difficulty aware): a hero already at the cap gains nothing, the Hell penalty moves the cap
	capped := hs
	capped.Resist = [4]int{75, 0, 0, 0}
	if got := v(sor, capped, Item{Slot: "ring", Resist: [4]int{20, 0, 0, 0}}); got != 0 {
		t.Errorf("fire resist above the cap is worth %v, want 0", got)
	}
	hell := hs
	hell.Difficulty, hell.Resist = 2, [4]int{75, 0, 0, 0}
	if got := v(sor, hell, Item{Slot: "ring", Resist: [4]int{20, 0, 0, 0}}); got <= 0 {
		t.Errorf("on Hell 75 raw fire resist is below the raw cap of 175: worth %v, want positive", got)
	}
	// a swap of equal defensive stats is worth 0, and the worn piece against itself too
	worn := Item{Slot: "ring", Life: 30}
	if x, _ := sor.Value(hs, worn, &worn); x != 0 {
		t.Errorf("worn against itself %v", x)
	}
}

func TestDerivedDefenseErrors(t *testing.T) {
	w, m := load(t), newFakeMargin()
	if _, err := w.DerivedDefenseWeights(nil, "sor", "sololeveling_sorceress_cold", DefenseUnit); !errors.Is(err, ErrNoMargin) {
		t.Errorf("no provider: want ErrNoMargin, got %v", err)
	}
	if _, err := (DefenseWeights{}).Value(Hero{}, Item{}, nil); !errors.Is(err, ErrNoMargin) {
		t.Errorf("zero DefenseWeights: want ErrNoMargin, got %v", err)
	}
	for _, c := range []struct{ class, build, want string }{
		{"gnome", "sololeveling_sorceress_cold", "gnome"},
		{"sor", "sololeveling_nope", "sololeveling_nope"},
		{"pal", "sololeveling_sorceress_cold", "sololeveling_sorceress_cold"},
	} {
		if _, err := w.DerivedDefenseWeights(m, c.class, c.build, DefenseUnit); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s/%s: want an error naming %q, got %v", c.class, c.build, c.want, err)
		}
	}
	if _, err := w.DerivedDefenseWeights(m, "sor", "sololeveling_sorceress_cold", 0); err == nil {
		t.Error("unit 0 must error")
	}
	dw, _ := w.DerivedDefenseWeights(failMargin{}, "sor", "sololeveling_sorceress_cold", DefenseUnit)
	if _, err := dw.Value(Hero{Class: "sor"}, Item{Slot: "ring", Life: 5}, nil); err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("provider error must pass through, got %v", err)
	}
	// a class the model has no hero for is an error, never a default
	dw, _ = w.DerivedDefenseWeights(&fakeMargin{heroes: map[string]fakeHero{}}, "sor", "sololeveling_sorceress_cold", DefenseUnit)
	if _, err := w.ScoreWithDefense(Item{Slot: "ring", Life: 5}, Hero{Class: "sor", Build: "sololeveling_sorceress_cold"}, nil, dw); err == nil || !strings.Contains(err.Error(), "sor") {
		t.Errorf("unknown hero in the model: got %v", err)
	}
	// weights of another build used for a hero
	dw, _ = w.DerivedDefenseWeights(m, "sor", "sololeveling_sorceress_cold", DefenseUnit)
	if _, err := w.ScoreWithDefense(Item{Slot: "ring"}, Hero{Class: "sor", Build: "sololeveling_sorceress_fire"}, nil, dw); err == nil {
		t.Error("weights of another build must error")
	}
}

// TestScoreWithDefenseLeavesDefaultAlone: the default path is untouched and the derived path replaces only the five terms.
func TestScoreWithDefenseLeavesDefaultAlone(t *testing.T) {
	w, m := load(t), newFakeMargin()
	dw, err := w.DerivedDefenseWeights(m, "sor", "sololeveling_sorceress_cold", DefenseUnit)
	if err != nil {
		t.Fatal(err)
	}
	h := Hero{Class: "sor", Build: "sololeveling_sorceress_cold", Level: 30, Str: 60, Dex: 60}
	it := Item{Slot: "ring", Life: 20, Defense: 10, Block: 5, Resist: [4]int{10, 0, 0, 0}, Mana: 30, FCR: 10}
	before, _ := w.Score(it, h, nil)
	if want := 0.5*20 + 0.05*10 + 2*5 + 3*10 + 0.5*30 + 5*10; math.Abs(before.Score-want) > 1e-9 {
		t.Fatalf("default Score changed: %v want %v", before.Score, want)
	}
	got, err := w.ScoreWithDefense(it, h, nil, dw)
	if err != nil {
		t.Fatal(err)
	}
	rest := Item{Slot: "ring", Mana: 30, FCR: 10}
	r, _ := w.Score(rest, h, nil)
	d, _ := dw.Value(h, it, nil)
	if math.Abs(got.Score-(r.Score+d)) > 1e-9 {
		t.Errorf("derived ring %v, want the other terms %v plus the defensive worth %v", got.Score, r.Score, d)
	}
	if _, err := w.ScoreWithDefense(Item{Slot: "nope"}, h, nil, dw); err == nil {
		t.Error("unknown slot must still error")
	}
}

// TestDefenseUnitAnchor: DefenseUnit keeps the middle of the worth of +40 life of the two test classes (Sorceress, Paladin) at
// SoloLeveling's 0.5 per point (20), within 5 percent.
func TestDefenseUnitAnchor(t *testing.T) {
	w, m := load(t), newFakeMargin()
	var v []float64
	for _, id := range []string{"sololeveling_sorceress_cold", "sololeveling_paladin_smiter"} {
		bl := w.Builds[id]
		dw, err := w.DerivedDefenseWeights(m, bl.Class, id, DefenseUnit)
		if err != nil {
			t.Fatal(err)
		}
		x, err := dw.Value(Hero{Class: bl.Class, Build: id, Level: 30}, Item{Slot: "ring", Life: 40}, nil)
		if err != nil {
			t.Fatal(err)
		}
		v = append(v, x)
	}
	sort.Float64s(v)
	med := (v[0] + v[1]) / 2 // the middle of the two classes
	t.Logf("middle %.2f: %v", med, v)
	if med < 19 || med > 21 {
		t.Errorf("worth of +40 life %.2f, want 20 +-5%%: recompute DefenseUnit = %.1f", med, DefenseUnit*20/med)
	}
}

// Disagreements with SoloLeveling under this fake model, by cause (V: scores read from the report; the causes are the
// score terms of the pairs, U where it is only the fake's hand-set numbers):
//   - resist or block against a flat SoloLeveling term (ring/boots-mf-vs-res, boots-res-vs-fhr, body-res-vs-sock,
//     shield-block-vs-res, body-res-vs-fcr): SoloLeveling weighs resist 3 per point and MF, FHR and sockets flat; the margin
//     weighs a point of resist by the pack's elemental share, so the ratio between them differs (ours may be right, U
//     until an earned run).
//   - res-fire-near-cap-normal, res-negative: the documented departure (our cap 75 and negative resist counted, SoloLeveling
//     cap 175 and negative clamped to 0); V by the pair notes, ours is the intended behaviour.
//   - shield-class-vs-block, body-dr-vs-life, belt-regen-vs-def: a point of block or defence is worth more under the fake
//     hero than SoloLeveling's 2 and 0.05 (U: hand-set block and defence of the fake heroes).
//
// TestDerivedDefenseAgreement is the corpus report of the derived defensive terms against the SoloLeveling labels,
// per shipped sololeveling_* build, with the disagreeing pairs listed.
func TestDerivedDefenseAgreement(t *testing.T) {
	w, c, m := load(t), corpus(t), newFakeMargin()
	dws := map[string]DefenseWeights{}
	for id, bl := range w.Builds {
		if !strings.HasPrefix(id, "sololeveling_") {
			continue
		}
		dw, err := w.DerivedDefenseWeights(m, bl.Class, id, DefenseUnit)
		if err != nil {
			t.Fatal(err)
		}
		dws[id] = dw
	}
	rs, err := c.Agreement(w, func(p Pair) (float64, float64, error) {
		dw := dws[p.Hero.Build]
		ra, err := w.ScoreWithDefense(p.RawA, p.Hero, p.Replaced, dw)
		if err != nil {
			return 0, 0, err
		}
		rb, err := w.ScoreWithDefense(p.RawB, p.Hero, p.Replaced, dw)
		return ra.Score, rb.Score, err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + formatReport(rs))
	seen := map[string]bool{}
	for _, r := range rs {
		for _, x := range r.Disagreements {
			if !seen[x] {
				seen[x] = true
				t.Logf("disagree [%s ...] %s", r.Build, x)
			}
		}
	}
}
