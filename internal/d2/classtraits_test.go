package d2

import (
	"strings"
	"testing"
)

// manaFromClvl is data: Barbarian 6, every other class no gate (two classes: Sorceress unchanged at every level).
func TestManaNeedAt(t *testing.T) {
	for _, c := range []struct {
		class Class
		clvl  int
		want  int
	}{
		{Sorceress, 1, 2}, {Sorceress, 5, 2}, {Sorceress, 30, 2},
		{Barbarian, 1, 0}, {Barbarian, 5, 0}, {Barbarian, 6, 1}, {Barbarian, 40, 1},
		{Paladin, 1, 1},
	} {
		if got, err := ManaNeedAt(c.class, c.clvl); err != nil || got != c.want {
			t.Errorf("%s clvl %d: %d %v, want %d", c.class, c.clvl, got, err, c.want)
		}
	}
	if _, err := ManaNeedAt(Class(42), 10); err == nil {
		t.Error("an unknown class must be an error")
	}
}

func TestClassTraitsTable(t *testing.T) {
	casters := map[Class]bool{Sorceress: true, Necromancer: true, Druid: true}
	for c := Amazon; c <= Assassin; c++ {
		if c.Caster() != casters[c] {
			t.Errorf("%s caster %v", c, c.Caster())
		}
		want := 1
		switch {
		case casters[c]:
			want = 2
		case c == Barbarian:
			want = 1
		}
		if c.ManaNeed() != want {
			t.Errorf("%s manaNeed %d want %d", c, c.ManaNeed(), want)
		}
	}
	if _, err := TraitsOf(Class(9)); err == nil {
		t.Error("an unknown class must be an error")
	}
	if _, err := TraitsByName("Warlock"); err == nil {
		t.Error("an unknown class name must be an error")
	}
}

func TestMercAuraFor(t *testing.T) {
	if a, ok, err := MercAuraFor(Necromancer, "Nightmare"); err != nil || !ok || a != "Might" {
		t.Fatalf("necro nightmare: %q %v %v", a, ok, err)
	}
	if _, ok, err := MercAuraFor(Sorceress, "normal"); err != nil || ok {
		t.Fatalf("sorceress has no row: %v %v", ok, err)
	}
	if _, _, err := MercAuraFor(Class(42), "normal"); err == nil {
		t.Fatal("unknown class must error")
	}
}

// Review 8 A1/A3: the merc aura defaults are data (the "default" row), for every difficulty and the Act 1 Rogue.
func TestDefaultMercAura(t *testing.T) {
	for _, k := range []string{"normal", "nightmare", "hell", "rogue"} {
		if a, err := DefaultMercAura(k); err != nil || a == "" {
			t.Errorf("%s: %q %v", k, a, err)
		}
	}
	if _, err := DefaultMercAura("inferno"); err == nil {
		t.Error("an unknown key must be an error")
	}
	// two classes: the Necromancer has its own row, the Paladin has none and gets no silent class value
	if a, ok, _ := MercAuraFor(Necromancer, "nightmare"); !ok || a == "" {
		t.Errorf("necromancer nightmare %q %v", a, ok)
	}
	if _, ok, err := MercAuraFor(Paladin, "nightmare"); ok || err != nil {
		t.Errorf("paladin has no class row: %v %v", ok, err)
	}
}

// Card cls2: the Amazon and the Assassin carry their own Act 2 aura per difficulty, and each is an aura the Desert
// mercenary offers in that difficulty in LoD 1.14d (docs/sme/merc-auras.md section 1, V there: Might, Holy Freeze and
// Thorns are Nightmare-only). Source of the picks (S): docs/sme/class-amazon.md and class-assassin.md section 5.
func TestMercAuraHireableInItsDifficulty(t *testing.T) {
	offered := map[string]map[string]bool{
		"normal":    {"Prayer": true, "Defiance": true, "Blessed Aim": true},
		"nightmare": {"Thorns": true, "Holy Freeze": true, "Might": true},
		"hell":      {"Prayer": true, "Defiance": true, "Blessed Aim": true},
	}
	for name, tr := range classTraits {
		for diff, aura := range tr.MercAura {
			if o, ok := offered[diff]; ok && !o[aura] {
				t.Errorf("%s: %s is not hireable in %s", name, aura, diff)
			}
		}
	}
	want := map[Class]string{Amazon: "Might", Assassin: "Holy Freeze"}
	for c, w := range want {
		for _, diff := range []string{"normal", "nightmare", "hell"} {
			a, ok, err := MercAuraFor(c, diff)
			if err != nil || !ok {
				t.Fatalf("%s %s: no aura row (ok=%v err=%v)", c, diff, ok, err)
			}
			if diff == "nightmare" && a != w {
				t.Errorf("%s nightmare aura = %s, want %s", c, a, w)
			}
		}
	}
}

// TestPackBufferFor: the buffer is data per class and level; an unknown class is an error. The casters carry spare MANA
// only (card manasupply, docs/probes/mana-supply-2026-12-22.md; the 2026-12-05 healing-and-mana buffer was withdrawn).
func TestPackBufferFor(t *testing.T) {
	cases := []struct {
		name         string
		c            Class
		clvl, mana   int
		wantHP, want int
	}{
		{"sorceress clvl 4 has none yet", Sorceress, 4, 35, 0, 0},
		{"sorceress carries spare mana, no healing", Sorceress, 16, 101, 0, 6},
		{"sorceress small pool", Sorceress, 8, 35, 0, 4},
		{"necromancer carries spare mana", Necromancer, 20, 80, 0, 4},
		{"druid carries spare mana", Druid, 20, 80, 0, 4},
		{"paladin clvl 4 has none yet", Paladin, 4, 60, 0, 0},
		{"paladin clvl 10", Paladin, 10, 60, 2, 0},
		{"paladin clvl 20 has more healing, no spare mana", Paladin, 20, 200, 4, 0},
		{"barbarian clvl 20", Barbarian, 20, 0, 5, 0},
	}
	for _, tc := range cases {
		hp, mp, err := PackBufferFor(tc.c, tc.clvl, tc.mana, 30)
		if err != nil || hp != tc.wantHP || mp != tc.want {
			t.Errorf("%s: got hp %d mp %d err %v, want %d and %d", tc.name, hp, mp, err, tc.wantHP, tc.want)
		}
	}
	if _, _, err := PackBufferFor(Class(9), 10, 50, 30); err == nil {
		t.Error("an unknown class must be an error")
	}
}

// The mana part scales to the pool (a synthetic mana row: no class ships one now).
func TestPackBufferManaScales(t *testing.T) {
	rows := []PackBufferRow{{FromClvl: 1, HP: 1, MPBarPct: 200, MPMin: 2, MPMax: 8}}
	for _, tc := range []struct{ mana, want int }{{35, 3}, {65, 5}, {400, 8}, {0, 2}} {
		if _, mp := packBufferOf(rows, 16, tc.mana, 30); mp != tc.want {
			t.Errorf("max mana %d: %d spare mana potions, want %d", tc.mana, mp, tc.want)
		}
	}
}

// Golden: the Strength floors before the data move (a Go map: only the Sorceress had one, Str 12).
func TestStrFloorForGolden(t *testing.T) {
	want := map[Class]int{Amazon: 0, Sorceress: 12, Necromancer: 0, Paladin: 0, Barbarian: 0, Druid: 0, Assassin: 0}
	for c, w := range want {
		got, err := StrFloorFor(c)
		if err != nil || got != w {
			t.Errorf("%v: floor %d err %v, want %d", c, got, err, w)
		}
	}
	if _, err := StrFloorFor(Class(42)); err == nil || !strings.Contains(err.Error(), "Class(42)") {
		t.Errorf("unknown class error %v", err)
	}
}

// Card nocurse: NoCurse is Sorceress, Necromancer and Assassin only (V DynamicTiers.js:89), apart from Caster.
func TestNoCurseTrait(t *testing.T) {
	want := map[string]bool{"Sorceress": true, "Necromancer": true, "Assassin": true}
	for c := Amazon; c <= Assassin; c++ {
		got, err := NoCurseFor(c)
		if err != nil || got != want[c.String()] {
			t.Errorf("%s: noCurse %v, %v; want %v", c, got, err, want[c.String()])
		}
	}
	if !Druid.Caster() || Assassin.Caster() {
		t.Error("Caster must be unchanged: Druid true, Assassin false")
	}
	if _, err := NoCurseFor(Class(99)); err == nil || !strings.Contains(err.Error(), "99") {
		t.Errorf("unknown class must be an error that names it: %v", err)
	}
}
