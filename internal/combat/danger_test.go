package combat

import (
	"math"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// monlvl DM percentages of the Normal column for the levels the tests use (V ~/.cache/d2lod-cheat-data/monlvl.tsv, the
// extracted 1.14d table: level 5 = 4, level 12 = 8).
func testDangerTables() DangerTables {
	dm := map[int]int{1: 2, 2: 2, 5: 4, 8: 6, 12: 8}
	return DangerTables{
		DmgPct: func(d d2.Difficulty, mlvl int) (int, bool) { v, ok := dm[mlvl]; return v, ok && d == d2.Normal },
		AreaMLvl: func(area int, d d2.Difficulty) (int, bool) {
			if area == 2 {
				return 5, true // Blood Moor
			}
			return 0, false
		},
	}
}

// Real Normal rows of the extracted monstats (V): percentages of the monlvl DM row, not points.
func rowFallen() *data.Monster {
	m := &data.Monster{Key: "fallen1", Name: "Fallen", Killable: true, Enabled: true, Melee: true, Velocity: 5, AI: "fallen"}
	m.Level[0] = 1
	m.A1Min[0], m.A1Max[0], m.A2Min[0], m.A2Max[0] = 51, 101, 51, 101
	return m
}
func rowZombie() *data.Monster {
	m := &data.Monster{Key: "zombie1", Name: "Zombie", Killable: true, Enabled: true, Melee: true, Velocity: 1, Run: 3, AI: "zombie"}
	m.Level[0] = 1
	m.A1Min[0], m.A1Max[0], m.A2Min[0], m.A2Max[0] = 51, 151, 101, 151
	return m
}
func rowAndariel() *data.Monster {
	m := &data.Monster{Key: "andariel", Name: "Andariel", Killable: true, Enabled: true, Melee: true, Boss: true, Velocity: 8}
	m.Level[0] = 12
	m.A1Min[0], m.A1Max[0] = 76, 238
	m.Elem[0] = data.MonElem{Mode: "A1", Type: "pois", Pct: 100, Min: 33, Max: 33}
	return m
}

// A shooter with a cold bolt (Returned Mage row of the extracted monstats).
func rowMage() *data.Monster {
	m := &data.Monster{Key: "skmage_cold1", Name: "Returned Mage", Killable: true, Enabled: true, Ranged: true, Velocity: 4}
	m.Level[0] = 8
	m.Elem[0] = data.MonElem{Mode: "A1", Type: "cold", Pct: 100, Min: 60, Max: 110}
	return m
}

func heroOf(class d2.Class, life, max int, res d2.Resists) *d2.Player {
	return &d2.Player{Class: class, Area: 2, Level: 12, Life: life, MaxLife: max, Resist: res}
}

func dtgt(m *data.Monster, dist float64, boss bool) Target {
	return Target{Mon: m, Dist: dist, Boss: boss, Name: m.Key, LifePct: 100}
}

func defaultParams() DangerParams {
	return DangerParams{HorizonSec: 2, HitSec: 1.5, HitChance: 0.8, EliteMult: 1.5, MeleeReach: 3, RangedReach: 12}
}

// Card dangerscore AC 1: the first step. The damage columns are percentages of the monlvl DM row; Andariel's landed hit
// is 6 to 19 physical plus her poison slot, against the 17 to 23 per hit measured in the clips (V
// docs/research/andariel-fight-anatomy-2026-12-04.md section 4). The physical part alone is 37 percent under the
// measured mean: only with the elemental slot does the model sit within 30 percent. Two heroes: no poison resist and a
// Paladin-like 25 (the resist term is the part that differs between builds).
func TestDangerAndarielHitMatchesTheMeasuredHit(t *testing.T) {
	tb := testDangerTables()
	and := rowAndariel()
	for _, c := range []struct {
		name  string
		class d2.Class
		pois  int
	}{{"Sorceress no resist", d2.Sorceress, 0}, {"Paladin 25 poison", d2.Paladin, 25}} {
		p := heroOf(c.class, 150, 150, d2.Resists{Poison: c.pois})
		hit, ok := HitDamage(and, d2.Normal, 12, p, tb)
		if !ok {
			t.Fatalf("%s: no hit", c.name)
		}
		if math.Abs(hit-20)/20 > 0.30 {
			t.Errorf("%s: hit %.1f is not within 30 percent of the measured 17 to 23 (mean 20)", c.name, hit)
		}
		phys := 157.0 * 8 / 100
		if c.pois == 0 && math.Abs(phys-20)/20 < 0.30 {
			t.Errorf("physical alone %.1f unexpectedly fits: the note in the probe doc is wrong", phys)
		}
	}
	none, _ := HitDamage(and, d2.Normal, 12, heroOf(d2.Sorceress, 150, 150, d2.Resists{Poison: 0}), tb)
	res, _ := HitDamage(and, d2.Normal, 12, heroOf(d2.Paladin, 150, 150, d2.Resists{Poison: 50}), tb)
	if !(res < none) {
		t.Errorf("a poison resist did not lower the hit: %.2f vs %.2f", res, none)
	}
}

func TestDangerUnknownIsNotHarmless(t *testing.T) {
	tb := testDangerTables()
	p := heroOf(d2.Paladin, 100, 100, d2.Resists{})
	if _, ok := HitDamage(&data.Monster{Key: "x"}, d2.Normal, 5, p, tb); ok {
		t.Error("a row with no damage columns read as a number")
	}
	if _, ok := HitDamage(rowFallen(), d2.Normal, 99, p, tb); ok {
		t.Error("an unknown monster level read as a number")
	}
	if d := DangerScore(p, []Target{{Dist: 2}}, 25, tb, defaultParams()); d.Known {
		t.Error("a hostile of an unknown class near the hero gave a verdict")
	}
	if d := DangerScore(p, []Target{dtgt(rowFallen(), 40, false)}, 25, tb, defaultParams()); !d.Known || d.Damage != 0 {
		t.Errorf("a far stander should count nothing: %+v", d)
	}
	if d := DangerScore(p, []Target{dtgt(rowFallen(), 1, false)}, 100, tb, defaultParams()); d.Known {
		t.Error("no headroom (life at the chicken line) must leave the decision to the old rules")
	}
}

// Table test: Fallen pack, Andariel, a ranged pack, two classes (cold resist differs the ranged pack; the life differs all).
func TestDangerScoreTable(t *testing.T) {
	tb := testDangerTables()
	fallen6 := func() []Target {
		var hs []Target
		for i := 0; i < 6; i++ {
			hs = append(hs, dtgt(rowFallen(), 1.5, false))
		}
		return hs
	}
	mages4 := func() []Target {
		var hs []Target
		for i := 0; i < 4; i++ {
			hs = append(hs, dtgt(rowMage(), 10, false))
		}
		return hs
	}
	for _, c := range []struct {
		name     string
		class    d2.Class
		life, mx int
		res      d2.Resists
		hs       []Target
		lo, hi   float64
	}{
		// 6 x (2 s / 1.5) x 0.8 x (76 x 4 percent = 3.04) = 19.5 damage over 46 - 33 = 13 life
		{"Paladin 35 percent, 6 Fallen adjacent", d2.Paladin, 46, 132, d2.Resists{}, fallen6(), 1.2, 1.8},
		{"Sorceress 35 percent, 6 Fallen adjacent", d2.Sorceress, 33, 94, d2.Resists{}, fallen6(), 1.5, 99},
		{"Paladin full life, 6 Fallen adjacent", d2.Paladin, 132, 132, d2.Resists{}, fallen6(), 0.1, 0.3},
		// Andariel: 2 s / 1.5 x 0.8 x 15.2 x 1.5 (boss) = 24.4 over 150 - 37 = 113 life
		{"Paladin Andariel adjacent", d2.Paladin, 150, 150, d2.Resists{}, []Target{dtgt(rowAndariel(), 2, true)}, 0.15, 0.30},
		// 4 mages x 2/1.5 x 0.8 x (85 x 4 percent = 3.4, area level 5) x (1 - cold res)
		{"Paladin 4 mages, no cold resist", d2.Paladin, 100, 100, d2.Resists{}, mages4(), 0.15, 0.25},
		{"Sorceress 4 mages, cold 50", d2.Sorceress, 100, 100, d2.Resists{Cold: 50}, mages4(), 0.08, 0.12},
	} {
		p := heroOf(c.class, c.life, c.mx, c.res)
		d := DangerScore(p, c.hs, c.mx*25/100, tb, defaultParams())
		if !d.Known || d.Score < c.lo || d.Score > c.hi {
			t.Errorf("%s: %+v, want a score in [%.2f, %.2f]", c.name, d, c.lo, c.hi)
		}
	}
	// A far monster loses its walking time: a Fallen 12 subtiles away needs about 1.5 s to arrive (Velocity 5 = 5.9 subtiles/s).
	p := heroOf(d2.Paladin, 132, 132, d2.Resists{})
	near := DangerScore(p, []Target{dtgt(rowFallen(), 3, false)}, 33, tb, defaultParams()).Damage
	far := DangerScore(p, []Target{dtgt(rowFallen(), 8, false)}, 33, tb, defaultParams()).Damage
	if !(far > 0 && far < near) {
		t.Errorf("walking time not charged: near %.2f far %.2f", near, far)
	}
}
