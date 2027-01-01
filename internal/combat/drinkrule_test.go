package combat

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card sldrink: the Sorceress lightning profile (the SoloLeveling start build's combat profile) drinks at 75 / 65;
// a Paladin profile has no block and keeps the knobs. The mechanism is class-agnostic: any profile with the block gets it.
func TestDrinkRule(t *testing.T) {
	def := env.DefaultCombatTuning()
	sorc := ProfileFor(d2.Sorceress, "lightning").Drink
	if sorc == nil || sorc.LifePct != 75 || sorc.ManaPct != 65 {
		t.Fatalf("sorceress lightning drink rule %+v", sorc)
	}
	got := sorc.apply(def)
	if got.DrinkLifePct != 75 || got.DrinkManaPct != 65 || got.ChickenPct != 10 {
		t.Fatalf("sorceress tuning %d/%d chicken %d", got.DrinkLifePct, got.DrinkManaPct, got.ChickenPct)
	}
	// Card sldrink-rows: every profile carries the SoloLeveling softcore row (card slpaldrink: Paladin 75/55, Sorceress rejuvenation 50); chicken is the SoloLeveling 10 (card chickenpct).
	for _, c := range []struct {
		class             d2.Class
		id                Build
		life, rejuv, mana int
	}{{d2.Amazon, "multishot", 75, 40, 55}, {d2.Sorceress, "cold", 75, 50, 65}, {d2.Sorceress, "fire", 75, 50, 65}, {d2.Barbarian, "frenzy", 75, 40, 55}, {d2.Paladin, "hammerdin", 75, 40, 55}} {
		pr := ProfileFor(c.class, c.id)
		if pr.Drink == nil {
			t.Fatalf("%v/%s has no drink row", c.class, c.id)
		}
		g := pr.Drink.apply(def)
		if g.DrinkLifePct != c.life || g.DrinkManaPct != c.mana || g.DrinkRejuvPct != c.rejuv || g.ChickenPct != 10 {
			t.Errorf("%v/%s tuning %d/%d rejuv %d chicken %d", c.class, c.id, g.DrinkLifePct, g.DrinkManaPct, g.DrinkRejuvPct, g.ChickenPct)
		}
	}
	for _, p := range Profiles() {
		if p.Drink == nil {
			t.Errorf("%s has no drink row", p.ProfileID())
		}
	}
	other := &DrinkRule{LifePct: 70, Source: "U test"} // a second class with the same block
	if g := other.apply(def); g.DrinkLifePct != 70 || g.DrinkManaPct != def.DrinkManaPct {
		t.Fatalf("partial rule: %d/%d", g.DrinkLifePct, g.DrinkManaPct)
	}
	for _, c := range []struct {
		r    DrinkRule
		want string
	}{{DrinkRule{LifePct: 95, Source: "U"}, "out of range"}, {DrinkRule{ManaPct: 60}, "source tag"}} {
		if err := c.r.check(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: err %v, want %q", c.r, err, c.want)
		}
	}
}

const drinkGolden = "testdata/drinksource.golden.txt"

// drinkHeader names the call sites behind each purpose (V by grep, 2026-12-21). Consumers outside the hero lane are
// listed, never edited here.
const drinkHeader = `# Card linesgold: the drink lines every consumer reads today, per profile. A record, not a rule: no behaviour changed.
# Columns: profile, purpose, life%, rejuv%, mana% ("-" = the consumer does not read that line).
# Two read paths. Profile path: the profile's drink row over the knobs. Knob path: the knobs alone.
# Profile path (hero lane):
#   fighter           internal/combat/fighter.go:216 tune(), used at fighter.go:681-686
#   guard             internal/combat/safety.go:333-348 (Decide), Tune built at fighter.go:328-336, mana zeroed at :335
#   fighter-resource  internal/combat/fighter.go:331 rtune(), internal/combat/resource.go:41
# Knob path:
#   runner-safety     internal/bot/resource.go:68 (bot lane)
#   resource-need     internal/bot/goal.go:550,583,2270,2367 (bot lane), internal/resource/potion.go:79-86,295 reads the same Tuning
#   invariants        internal/bot/invariants.go:626 (bot lane), life only
#   autopsy           internal/bot/autopsy.go:246 (bot lane), life only
#   drill-retreat     internal/drill/retreat.go:18 (lab lane), life only
# Consumers outside the hero lane: internal/bot/resource.go:68, goal.go:550,583,2233,2270,2367, invariants.go:626, autopsy.go:246; internal/drill/retreat.go:18.
# Rejuvenation per class (S, E10-supply-sheet): SoloLeveling reads Sorceress 50, Paladin 40; every row below reads the knob 40 (combat.drinkRejuvPct), so the Sorceress is 10 under its reference.
# Knob defaults: env.DefaultCombatTuning (life 55, rejuv 40, mana 25). Regenerate only for a deliberate change: D2LOD_WRITE_GOLDEN=1 go test ./internal/combat -run DrinkSource
`

func drinkSourceTable(t *testing.T) string {
	t.Helper()
	def := env.DefaultCombatTuning()
	num := func(v int) string {
		if v == 0 {
			return "-"
		}
		return fmt.Sprint(v)
	}
	var b strings.Builder
	b.WriteString(drinkHeader)
	seen := 0
	vals := map[string]map[int]bool{} // purpose -> distinct life values across profiles
	for c := d2.Class(0); c < 7; c++ {
		for _, p := range Profiles() {
			if p.Class != classKey(c) {
				continue
			}
			seen++
			rows, err := DrinkReads(c, Build(p.Build), def)
			if err != nil {
				t.Fatalf("%s: %v", p.ProfileID(), err)
			}
			for _, r := range rows {
				fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", p.ProfileID(), r.Purpose, num(r.Life), num(r.Rejuv), num(r.Mana))
				if vals[r.Purpose] == nil {
					vals[r.Purpose] = map[int]bool{}
				}
				vals[r.Purpose][r.Life] = true
			}
		}
	}
	if seen != len(Profiles()) {
		t.Fatalf("covered %d of %d profiles", seen, len(Profiles()))
	}
	b.WriteString("# distinct life values per purpose across all profiles (the knob path is one value, the profile path two)\n")
	for _, pu := range []string{"fighter", "guard", "fighter-resource", "runner-safety", "resource-need", "invariants", "autopsy", "drill-retreat"} {
		var vs []int
		for v := range vals[pu] {
			vs = append(vs, v)
		}
		sort.Ints(vs)
		fmt.Fprintf(&b, "# %s\t%v\n", pu, vs)
	}
	return b.String()
}

func TestDrinkSourceGolden(t *testing.T) {
	got := drinkSourceTable(t)
	if os.Getenv("D2LOD_WRITE_GOLDEN") != "" {
		if err := os.WriteFile(drinkGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(drinkGolden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := 0; i < len(gl) && i < len(wl); i++ {
			if gl[i] != wl[i] {
				t.Fatalf("a drink line moved (golden %s; regenerate with D2LOD_WRITE_GOLDEN=1 only for a deliberate change):\n got  %s\n want %s", drinkGolden, gl[i], wl[i])
			}
		}
		t.Fatalf("drink table: %d lines, golden has %d", len(gl), len(wl))
	}
}

func TestDrinkReadsUnknown(t *testing.T) {
	def := env.DefaultCombatTuning()
	if _, err := DrinkReads(d2.Class(99), "", def); err == nil || !strings.Contains(err.Error(), "99") && !strings.Contains(err.Error(), "class") {
		t.Fatalf("unknown class: %v", err)
	}
	if _, err := DrinkReads(d2.Paladin, "nosuchbuild", def); err == nil || !strings.Contains(err.Error(), "nosuchbuild") {
		t.Fatalf("unknown build: %v", err)
	}
}

// ResolveDrink must give every profile exactly what the Fighter reads (rule over knobs) and the golden records.
func TestResolveDrinkMatchesFighter(t *testing.T) {
	def := env.DefaultCombatTuning()
	for c := d2.Class(0); c < 7; c++ {
		for _, p := range Profiles() {
			if p.Class != classKey(c) {
				continue
			}
			got, err := ResolveDrink(c, Build(p.Build), def)
			if err != nil {
				t.Fatalf("%s: %v", p.ProfileID(), err)
			}
			pr, _ := LookupProfile(c, Build(p.Build))
			want := pr.Drink.apply(def)
			if got != (DrinkLines{want.DrinkLifePct, want.DrinkRejuvPct, want.DrinkManaPct, want.ChickenPct, want.ChickenHellPct}) {
				t.Errorf("%s: resolver %+v, fighter %+v", p.ProfileID(), got, want)
			}
			rows, _ := DrinkReads(c, Build(p.Build), def)
			if rows[0].Life != got.Life || rows[0].Rejuv != got.Rejuv || rows[2].Mana != got.Mana {
				t.Errorf("%s: golden rows disagree with resolver", p.ProfileID())
			}
		}
	}
	if _, err := ResolveDrink(d2.Class(99), "", def); err == nil {
		t.Error("unknown class must be an error")
	}
	if _, err := ResolveDrink(d2.Paladin, "nosuchbuild", def); err == nil || !strings.Contains(err.Error(), "nosuchbuild") {
		t.Errorf("unknown build error = %v", err)
	}
}

// Paladin rows (card slpaldrink, audit 2.4 S1): every Paladin profile drinks at the SoloLeveling lines 75 life and 55
// mana; rejuvenation and chicken stay the knobs. A later change must edit this test too.
func TestPaladinDrinkLinesPinned(t *testing.T) {
	def := env.DefaultCombatTuning()
	n := 0
	for _, p := range Profiles() {
		if p.Class != classKey(d2.Paladin) {
			continue
		}
		n++
		dl, err := ResolveDrink(d2.Paladin, Build(p.Build), def)
		if err != nil {
			t.Fatal(err)
		}
		if p.Drink == nil || dl.Life != 75 || dl.Rejuv != 40 || dl.Mana != 55 {
			t.Errorf("%s: drink row %v lines %+v, want a row and 75/40/55", p.ProfileID(), p.Drink, dl)
		}
	}
	if n == 0 {
		t.Fatal("no Paladin profile found")
	}
}
