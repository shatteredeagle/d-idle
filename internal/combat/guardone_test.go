package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

// withGuardOne turns the guardone seam on (and the danger tables) for one test.
func withGuardOne(t *testing.T) (restore func()) {
	t.Helper()
	oldOn, oldTb := guardOneOn, dangerTables
	guardOneOn = func(env.BotTuning, env.CombatTuning) bool { return true }
	dangerTables = testDangerTables()
	restore = func() { guardOneOn, dangerTables = oldOn, oldTb }
	t.Cleanup(restore)
	return restore
}

// withGuardOff pins the old guard (the zero-diff arm).
func withGuardOff(t *testing.T) {
	t.Helper()
	old := guardOneOn
	guardOneOn = func(env.BotTuning, env.CombatTuning) bool { return false }
	t.Cleanup(func() { guardOneOn = old })
}

// A crowd of eight Fallen: two within melee reach, six more spread out to 7 subtiles.
func crowdOfEight() []Target {
	hs := make([]Target, 0, 8)
	for _, d := range []float64{1.5, 2.5, 5, 5, 6, 6, 7, 7} {
		hs = append(hs, Target{Mon: rowFallen(), Dist: d})
	}
	return hs
}

// guardBuilds are two builds with different life pools; the estimator reads no class, so a unit or reach change moves
// both. life is 66 percent, under combat.crowdPortalPct (70).
var guardBuilds = []struct {
	name       string
	cls        d2.Class
	life, maxL int
}{
	{"Sorceress", d2.Sorceress, 112, 170},
	{"Paladin", d2.Paladin, 160, 244},
}

func guardInput(p *d2.Player, hs []Target) SafetyInput {
	bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
	var belt Belt
	belt.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	in := SafetyInput{Life: p.Life, Max: p.MaxLife, Belt: belt, InFight: true, HasPortal: true, HealReady: true,
		Tune: ct, CanRetreat: true, Softcore: true}
	in.Crowd, in.Adjacent = Crowd(p, hs, float64(ct.CrowdAdjacent))
	in.CastGuard = castGuard(nil, bt, ct, p, hs)
	return in
}

// AC: with 8 in the crowd and 2 in reach the crowd portal is reachable, for two builds; the old guard keeps it shut
// (the crowd is its own adjacent set at combat.crowdAdjacent 8).
func TestGuardOneCrowdPortalReachable(t *testing.T) {
	for _, b := range guardBuilds {
		// Area 0 has no levels row in the test table: the Fallen keep their own level 1 (DM 2 percent), a Rogue Encampment pack.
		p := &d2.Player{Class: b.cls, Life: b.life, MaxLife: b.maxL, Difficulty: d2.Normal}
		hs := crowdOfEight()
		if c, adj := Crowd(p, hs, 8); c != 8 || adj != 8 {
			t.Fatalf("%s: setup crowd %d adjacent %d", b.name, c, adj)
		}
		withGuardOff(t)
		old := guardInput(p, hs)
		if old.CastGuard.One {
			t.Fatalf("%s: the seam is off, the old guard builds", b.name)
		}
		if blocked, _ := old.castBlocked(); !blocked {
			t.Fatalf("%s: old guard let a crowd cast through (premise of the card)", b.name)
		}
		if a := Decide(old); a == TownPortal {
			t.Errorf("%s: old guard, crowd portal fired", b.name)
		}
		func() {
			defer withGuardOne(t)()
			in := guardInput(p, hs)
			if !in.CastGuard.One || in.CastGuard.Reached != 2 {
				t.Fatalf("%s: guard %+v, want 2 in reach", b.name, in.CastGuard)
			}
			if blocked, why := in.castBlocked(); blocked {
				t.Fatalf("%s: crowd of 8 with 2 in reach blocked: %s", b.name, why)
			}
			if a := Decide(in); a != TownPortal {
				t.Errorf("%s: crowd portal %v, want TownPortal", b.name, a)
			}
		}()
	}
}

// The same estimator still refuses a cast that is exposed: three Andariels in reach against a small life pool, and a
// shooter pack inside the ranged reach. An unknown damage row falls back to the count rule on the reach.
func TestGuardOneStillBlocks(t *testing.T) {
	withGuardOne(t)
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.life, MaxLife: b.maxL, Difficulty: d2.Normal, Area: 2}
		boss := []Target{{Mon: rowAndariel(), Dist: 1, Boss: true}, {Mon: rowAndariel(), Dist: 2, Boss: true}}
		if blocked, _ := guardInput(p, boss).castBlocked(); !blocked {
			t.Errorf("%s: two bosses in reach not blocked", b.name)
		}
		unknown := []Target{{Mon: guardMon(0), Dist: 1}, {Mon: guardMon(0), Dist: 1}, {Mon: guardMon(0), Dist: 2}}
		g := guardInput(p, unknown).CastGuard
		if g.DmgKnown {
			t.Errorf("%s: a row with no damage reads as known", b.name)
		}
		if blocked, _ := g.Blocked(0, p.Life); !blocked {
			t.Errorf("%s: three in reach with no term not blocked by the count rule", b.name)
		}
		far := []Target{{Mon: guardMon(0), Dist: 6}, {Mon: guardMon(0), Dist: 6}, {Mon: guardMon(0), Dist: 7}}
		if blocked, _ := guardInput(p, far).castBlocked(); blocked {
			t.Errorf("%s: monsters outside the reach counted by the count rule", b.name)
		}
	}
}

// The one waiver: softcore at or below the chicken line casts anyway; above it, or hardcore at any life, the guard holds.
func TestGuardOneWaiver(t *testing.T) {
	withGuardOne(t)
	boss := []Target{{Mon: rowAndariel(), Dist: 1, Boss: true}, {Mon: rowAndariel(), Dist: 2, Boss: true}}
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.maxL * 60 / 100, MaxLife: b.maxL, Difficulty: d2.Normal, Area: 2}
		in := guardInput(p, boss)
		if !in.exposedCast() {
			t.Fatalf("%s: premise, exposed above the line", b.name)
		}
		in.Softcore = false
		in.Life = in.Max * 10 / 100
		if !in.exposedCast() {
			t.Errorf("%s: hardcore waived", b.name)
		}
		in.Softcore = true
		if in.exposedCast() {
			t.Errorf("%s: softcore at 10 percent not waived", b.name)
		}
	}
}

// Crowd abandon asks the guard when there is no step to take.
func TestGuardOneAbandon(t *testing.T) {
	withGuardOne(t)
	boss := []Target{{Mon: rowAndariel(), Dist: 1, Boss: true}, {Mon: rowAndariel(), Dist: 2, Boss: true}}
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.maxL * 69 / 100, MaxLife: b.maxL, Difficulty: d2.Normal, Area: 2}
		in := guardInput(p, boss)
		in.Crowd, in.Walking = 15, true
		in.CrowdFar = 15
		if a, ok := crowdDecide(in, pct(in.Life, in.Max), true, false); !ok || a != CrowdAbandon {
			t.Errorf("%s: abandon with a step: %v %v", b.name, a, ok)
		}
		in.CanRetreat = false
		if a, _ := crowdDecide(in, pct(in.Life, in.Max), true, false); a == CrowdAbandon {
			t.Errorf("%s: abandoned into an exposed cast with no step", b.name)
		}
	}
}

// Knob off = zero diff: the guard is the old one field for field, and the new fields stay zero.
func TestGuardOneOffIsIdentical(t *testing.T) {
	withGuardOff(t)
	bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.life, MaxLife: b.maxL, Difficulty: d2.Normal}
		for _, hs := range [][]Target{crowdOfEight(), guardTargets(2, guardMon(40), false), guardTargets(1, guardMon(40), true), nil} {
			g := castGuard(nil, bt, ct, p, hs)
			want := castGuardOld(nil, bt, ct, p, hs)
			if g != want || g.One || g.ReachSet || g.Reached != 0 {
				t.Errorf("%s: guard %+v, old %+v", b.name, g, want)
			}
		}
	}
}

// castGuardOld is the guard as it was before guardone, copied, so the identity test does not read castGuard against itself.
func castGuardOld(db interface{}, bt env.BotTuning, ct env.CombatTuning, p *d2.Player, hs []Target) (g resource.CastGuard) {
	g = resource.CastGuard{Mode: 1, ExposureSec: float64(bt.PortalCastMs+bt.PortalWalkMs) / 1000, LifeFrac: float64(bt.PortalLifePct) / 100, DmgKnown: true}
	if p == nil {
		return g
	}
	for _, h := range hs {
		if h.Dist > float64(ct.CrowdAdjacent) {
			continue
		}
		dps, ok := MonsterDps(h.Mon, p.Difficulty, float64(bt.PortalHitMs)/1000, h.Elite || h.Boss)
		if !ok {
			g.DmgKnown = false
			return g
		}
		g.Incoming += dps
	}
	return g
}

// bot.castGuardMode: 0 is today's guard (the identity test above), 1 the count rule only, 2 never blocks; two builds.
func TestCastGuardModes(t *testing.T) {
	withGuardOff(t)
	bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
	if bt.CastGuardMode != 0 {
		t.Fatal("default mode is not 0")
	}
	boss := []Target{{Mon: rowAndariel(), Dist: 1, Boss: true}, {Mon: rowAndariel(), Dist: 2, Boss: true}, {Mon: rowAndariel(), Dist: 2, Boss: true}}
	one := []Target{{Mon: rowAndariel(), Dist: 1, Boss: true}}
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.life, MaxLife: b.maxL, Difficulty: d2.Normal}
		blocked := func(mode int, hs []Target) bool {
			bt.CastGuardMode = mode
			_, adj := Crowd(p, hs, float64(ct.CrowdAdjacent))
			x, _ := castGuard(nil, bt, ct, p, hs).Blocked(adj, p.Life)
			return x
		}
		if !blocked(0, one) {
			t.Errorf("%s: mode 0, one boss not blocked by damage", b.name)
		}
		if blocked(1, one) || !blocked(1, boss) {
			t.Errorf("%s: mode 1 must be the count rule (one passes, three block)", b.name)
		}
		if blocked(2, boss) || blocked(2, one) {
			t.Errorf("%s: mode 2 blocked", b.name)
		}
	}
}

// Mode 3 of the knob selects the estimator (the seam reads it); modes 0 to 2 do not.
func TestCastGuardMode3SelectsOne(t *testing.T) {
	old := dangerTables
	dangerTables = testDangerTables()
	defer func() { dangerTables = old }()
	bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.life, MaxLife: b.maxL, Difficulty: d2.Normal}
		for mode := 0; mode <= 3; mode++ {
			bt.CastGuardMode = mode
			if got := castGuard(nil, bt, ct, p, crowdOfEight()).One; got != (mode == 3) {
				t.Errorf("%s: mode %d One=%v", b.name, mode, got)
			}
		}
	}
}
