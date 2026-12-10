package combat

import (
	"math"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
)

func TestHitSecOfFamily(t *testing.T) {
	for key, want := range map[string]float64{
		"fallen1": 1.0, "fallenshaman3": 1.28, "zombie1": 1.24, "skeleton2": 1.36, "wraith1": 1.32, "rogue1": 1.24,
		"skmage_cold1": 0, "andariel": 0, "": 0,
	} {
		if got := HitSecOfFamily(&data.Monster{Key: key}); math.Abs(got-want) > 1e-9 {
			t.Errorf("%q: %v, want %v", key, got, want)
		}
	}
	if HitSecOfFamily(nil) != 0 {
		t.Error("nil monster")
	}
}

// Zero diff: the default tuning has the family table off, and the score is the flat one. With the knob on a Fallen swings
// every 1.0 s, so 1.5 times the damage over the same window; a monster with no row keeps the flat interval. Two classes.
func TestDangerHitClassKnob(t *testing.T) {
	if env.DefaultCombatTuning().DangerHitClass != 0 || env.DefaultCombatTuning().PackDangerNormal != 0 {
		t.Fatal("a default changed")
	}
	if DangerParamsOf(env.DefaultCombatTuning()).HitSecOf != nil {
		t.Fatal("default tuning enables the family table")
	}
	old := dangerTables
	dangerTables = testDangerTables()
	defer func() { dangerTables = old }()
	on := env.DefaultCombatTuning()
	on.DangerHitClass = 1
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		p := &d2.Player{Class: class, Life: 100, MaxLife: 100, Difficulty: d2.Normal, Area: 2}
		fallen := []Target{{Mon: rowFallen(), Dist: 1}}
		flat := DangerScore(p, fallen, 10, dangerTables, DangerParamsOf(env.DefaultCombatTuning()))
		fam := DangerScore(p, fallen, 10, dangerTables, DangerParamsOf(on))
		if !flat.Known || !fam.Known || math.Abs(fam.Damage/flat.Damage-1.5) > 1e-9 {
			t.Errorf("%v: flat %+v family %+v", class, flat, fam)
		}
		other := rowFallen()
		other.Key = "bighead1"
		a := DangerScore(p, []Target{{Mon: other, Dist: 1}}, 10, dangerTables, DangerParamsOf(env.DefaultCombatTuning()))
		b := DangerScore(p, []Target{{Mon: other, Dist: 1}}, 10, dangerTables, DangerParamsOf(on))
		if a != b {
			t.Errorf("%v: a row without a family changed: %+v vs %+v", class, a, b)
		}
	}
}

// Zero diff for the Normal affix rows, then the new rating, in both classes; Nightmare is not touched by the knob.
func TestPackDangerNormalKnob(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		p := &d2.Player{Class: class, Level: 10, Difficulty: d2.Normal}
		for _, c := range []struct {
			a       Affix
			off, on int
		}{
			{AffixLightningEnchanted, DangerNone, DangerElite},
			{AffixColdEnchanted, DangerNone, DangerShaman},
			{AffixCursed, DangerNone, DangerShaman},
			{AffixFireEnchanted, DangerShaman, DangerShaman},
			{AffixAura, DangerElite, DangerShaman},
		} {
			hs := []Target{{Affixes: c.a}}
			if got := packDanger(hs, d2.Normal, p.Level, false); got != c.off || got != PackDanger(hs, d2.Normal, p.Level) {
				t.Errorf("%v %v off: %d, want %d", class, c.a, got, c.off)
			}
			if got := packDanger(hs, d2.Normal, p.Level, true); got != c.on {
				t.Errorf("%v %v on: %d, want %d", class, c.a, got, c.on)
			}
			if packDanger(hs, d2.Nightmare, p.Level, true) != PackDanger(hs, d2.Nightmare, p.Level) {
				t.Errorf("%v %v: Nightmare changed by the Normal rows", class, c.a)
			}
		}
	}
}
