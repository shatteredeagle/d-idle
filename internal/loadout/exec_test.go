package loadout

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"d2lod-bot/internal/delivery"
)

func TestActivePredicatesHaveEvaluators(t *testing.T) {
	for _, p := range activePredicates {
		if _, ok := evals[p]; !ok || !slices.Contains(predicates, p) {
			t.Errorf("active predicate %q has no evaluator or is not a known predicate", p)
		}
	}
}

// cond resolves a word of the shipped table as Compile does (n 0: the word's default or param).
func cond(t *testing.T, word string, n int) delivery.Cond {
	t.Helper()
	cs, why, ok := conds([]Word{{Word: word, N: n}}, 0)
	if !ok {
		t.Fatalf("%s: %s", word, why)
	}
	return cs[0]
}

// Each word against a fake combat state, for a Paladin in melee (target adjacent) and a Sorceress casting from range.
func TestWordPredicates(t *testing.T) {
	fight := func(mod func(*Situation)) Situation {
		s := Situation{LifePct: 80, ManaPct: 60, Fight: true, Target: true, TargetDist: 3, Crowd: 1, Nearest: 3, NearestKnown: true}
		mod(&s)
		return s
	}
	paladin := func(s *Situation) {} // melee: the target stands next to the hero
	sorc := func(s *Situation) { s.TargetDist, s.Nearest = 25, 25 }
	for _, tc := range []struct {
		name string
		c    delivery.Cond
		s    Situation
		want bool
	}{
		{"tough champion", cond(t, "tough", 0), fight(func(s *Situation) { paladin(s); s.TargetChampion = true }), true},
		{"tough boss", cond(t, "tough", 0), fight(func(s *Situation) { sorc(s); s.TargetBoss = true }), true},
		{"tough minion", cond(t, "tough", 0), fight(func(s *Situation) { s.TargetElite = true }), false},
		{"tough no fight", cond(t, "tough", 0), Situation{TargetChampion: true, Target: true, LifePct: -1, ManaPct: -1}, false},
		{"groups 5 of 6", cond(t, "groups", 0), fight(func(s *Situation) { paladin(s); s.Crowd = 6 }), true},
		{"groups 5 of 4", cond(t, "groups", 0), fight(func(s *Situation) { s.Crowd = 4 }), false},
		{"groups 3 of 3", cond(t, "groups", 3), fight(func(s *Situation) { sorc(s); s.Crowd = 3 }), true},
		{"hurt 50 at 40", cond(t, "hurt", 0), fight(func(s *Situation) { s.LifePct = 40 }), true},
		{"hurt 25 at 40", cond(t, "hurt", 25), fight(func(s *Situation) { s.LifePct = 40 }), false},
		{"hurt unknown", cond(t, "hurt", 75), Unknown(), false},
		{"hurt out of a fight", cond(t, "hurt", 50), Situation{LifePct: 10, ManaPct: -1}, true},
		{"opening first cast", cond(t, "opening", 0), fight(func(s *Situation) { sorc(s); s.CastsOnTarget = 0 }), true},
		{"opening third cast", cond(t, "opening", 0), fight(func(s *Situation) { s.CastsOnTarget = 2 }), false},
		{"mana 50 at 60", cond(t, "mana", 0), fight(sorc), true},
		{"mana 75 at 60", cond(t, "mana", 75), fight(sorc), false},
		{"close melee", cond(t, "close", 0), fight(paladin), true},
		{"close at range", cond(t, "close", 0), fight(sorc), false},
		{"far at range", cond(t, "far", 0), fight(sorc), true},
		{"far melee", cond(t, "far", 0), fight(paladin), false},
		{"far no target", cond(t, "far", 0), fight(func(s *Situation) { sorc(s); s.Target = false }), false},
	} {
		if got := Holds(tc.c, tc.s); got != tc.want {
			t.Errorf("%s: %+v in %+v = %v, want %v", tc.name, tc.c, tc.s, got, tc.want)
		}
	}
	if Holds(delivery.Cond{Pred: "resting", N: 50}, Situation{LifePct: 1}) {
		t.Error("a predicate without engine code must never hold")
	}
}

// The conditional slot is skipped while its word does not hold, the next applies; first applicable still fires; the
// plain slot stays as the fallback. Two builds.
func TestEligibleSkipsAndFallback(t *testing.T) {
	all := func(string) bool { return true }
	for _, tc := range []struct {
		class, word     string
		cond, plain     string
		on, off         Situation
	}{
		{"paladin", "tough", "Zeal", "Sacrifice",
			Situation{Fight: true, Target: true, TargetBoss: true, LifePct: 90, ManaPct: 90},
			Situation{Fight: true, Target: true, LifePct: 90, ManaPct: 90}},
		{"sorceress", "far", "Ice Bolt", "Fire Bolt",
			Situation{Fight: true, Target: true, TargetDist: 30, LifePct: 90, ManaPct: 90},
			Situation{Fight: true, Target: true, TargetDist: 4, LifePct: 90, ManaPct: 90}},
	} {
		f := own(tc.class, tc.cond, tc.plain)
		f.Slots[0].When = []Word{{Word: tc.word}}
		if err := Validate(f, tc.class, caps(t), lib(tc.class)); err != nil {
			t.Fatalf("%s: %v", tc.class, err)
		}
		c, err := Compile(f, tc.class, caps(t), lib(tc.class), 30, all)
		if err != nil {
			t.Fatal(err)
		}
		if got := Narrow(c.Rotation, tc.on).Names(delivery.RoleAttack); !slices.Equal(got, []string{tc.cond, tc.plain}) {
			t.Errorf("%s word holds: %v", tc.class, got)
		}
		if got := Narrow(c.Rotation, tc.off).Names(delivery.RoleAttack); !slices.Equal(got, []string{tc.plain}) {
			t.Errorf("%s word does not hold: %v, want the fallback %s", tc.class, got, tc.plain)
		}
		if got := Narrow(c.Rotation, Unknown()).Names(delivery.RoleAttack); !slices.Equal(got, []string{tc.plain}) {
			t.Errorf("%s nothing read: %v", tc.class, got)
		}
	}
	plain := delivery.Rotation{Slots: []delivery.Slot{{Skill: "Attack", Role: delivery.RoleAttack}}}
	if got := Narrow(plain, Unknown()); !reflect.DeepEqual(got, plain) {
		t.Errorf("a rotation without words must pass unchanged: %+v", got)
	}
}

// no_fallback: every attack slot with a word is refused, one plain attack is enough; upkeep slots do not count.
func TestValidateNoFallback(t *testing.T) {
	c := caps(t)
	file := func(class string, s ...Slot) *File { return &File{Schema: Schema, Class: class, Slots: s} }
	w := func(id string) []Word { return []Word{{Word: id}} }
	for _, tc := range []struct {
		f    *File
		want bool
	}{
		{file("paladin", Slot{Skill: "Zeal", When: w("tough")}, Slot{Skill: "Holy Shield"}), true},
		{file("paladin", Slot{Skill: "Zeal", When: w("tough")}, Slot{Skill: "Attack"}), false},
		{file("sorceress", Slot{Skill: "Ice Bolt", When: w("far")}, Slot{Skill: "Fire Bolt", When: w("close")}), true},
		{file("sorceress", Slot{Skill: "Ice Bolt", When: w("far")}, Slot{Skill: "Fire Bolt"}), false},
		{file("sorceress", Slot{Skill: "Frozen Armor", When: w("hurt")}), false},
	} {
		err := Validate(tc.f, tc.f.Class, c, lib(tc.f.Class))
		if got := slices.Contains(codes(err), CodeNoFallback); got != tc.want {
			t.Errorf("%s %+v: no_fallback %v, want %v (%v)", tc.f.Class, tc.f.Slots, got, tc.want, err)
		}
		var le *Error
		if tc.want && !errors.As(err, &le) {
			t.Errorf("want a typed *Error, got %T", err)
		}
	}
}

// A word whose predicate is not active never lets its slot play without the condition; an unknown word neither.
func TestCompileInactiveWordKeepsSlotOut(t *testing.T) {
	saved := activePredicates
	defer func() { activePredicates = saved }()
	activePredicates = slices.DeleteFunc(slices.Clone(saved), func(p string) bool { return p == "targetDistAbove" })
	all := func(string) bool { return true }
	f := own("sorceress", "Ice Bolt", "Fire Bolt")
	f.Slots[0].When = []Word{{Word: "far"}}
	got, err := Compile(f, "sorceress", caps(t), lib("sorceress"), 30, all)
	if err != nil {
		t.Fatal(err)
	}
	if n := got.Rotation.Names(delivery.RoleAttack); !slices.Equal(n, []string{"Fire Bolt"}) || got.Notes[0].Code != NoteWordInactive {
		t.Errorf("inactive: attacks %v notes %+v", n, got.Notes)
	}
	f = own("paladin", "Zeal", "Attack")
	f.Slots[0].When = []Word{{Word: "sometimes"}}
	got, _ = Compile(f, "paladin", caps(t), lib("paladin"), 30, all)
	if n := got.Rotation.Names(delivery.RoleAttack); !slices.Equal(n, []string{"Attack"}) || got.Notes[0].Code != CodeWordUnknown {
		t.Errorf("unknown: attacks %v notes %+v", n, got.Notes)
	}
}

// The compiled slot carries its condition: the slot's number, else the word's default or param, for two builds.
func TestCompileWordsCarryConds(t *testing.T) {
	all := func(string) bool { return true }
	for _, tc := range []struct {
		class string
		skill string
		word  Word
		want  delivery.Cond
	}{
		{"paladin", "Zeal", Word{Word: "tough"}, delivery.Cond{Word: "tough", Pred: "targetIs", Kinds: []string{"champion", "boss"}, Slot: 1}},
		{"paladin", "Zeal", Word{Word: "hurt", N: 25}, delivery.Cond{Word: "hurt", Pred: "heroLifeBelowPct", N: 25, Slot: 1}},
		{"sorceress", "Ice Bolt", Word{Word: "groups"}, delivery.Cond{Word: "groups", Pred: "crowdAtLeast", N: 5, Slot: 1}},
		{"sorceress", "Ice Bolt", Word{Word: "far"}, delivery.Cond{Word: "far", Pred: "targetDistAbove", N: 20, Slot: 1}},
	} {
		f := own(tc.class, tc.skill, "Attack")
		f.Slots[0].When = []Word{tc.word}
		got, err := Compile(f, tc.class, caps(t), lib(tc.class), 30, all)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Notes) != 0 || len(got.Rotation.Slots) != 2 || !reflect.DeepEqual(got.Rotation.Slots[0].Conds, []delivery.Cond{tc.want}) {
			t.Errorf("%s %+v: %+v notes %+v", tc.class, tc.word, got.Rotation.Slots, got.Notes)
		}
	}
}
