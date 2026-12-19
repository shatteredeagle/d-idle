package combat

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// leaveBuilds are the two builds of the card; both read their trip time from the profile row, none from a class check.
var leaveBuilds = []struct {
	name string
	cls  d2.Class
	max  int
}{
	{"Sorceress", d2.Sorceress, 170},
	{"Paladin", d2.Paladin, 244},
}

func leaveInput(life, max int, loss float64, need float64) SafetyInput {
	var belt Belt
	belt.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	return SafetyInput{Life: life, Max: max, Belt: belt, HasPortal: true, HealReady: true, Softcore: true,
		Tune: env.DefaultCombatTuning(), LeaveNeedSec: need, LeaveLossPerSec: loss, Hostile: true}
}

func TestLifeTrailRate(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var tr []lifeSample
	var r float64
	tr, r = lifeTrailAdd(tr, t0, 100, leaveMinSpan)
	if r != 0 {
		t.Fatalf("first sample rate %v", r)
	}
	tr, r = lifeTrailAdd(tr, t0.Add(500*time.Millisecond), 80, leaveMinSpan)
	if r != 0 {
		t.Fatalf("span under 1 s is no rate: %v", r)
	}
	tr, r = lifeTrailAdd(tr, t0.Add(2*time.Second), 70, leaveMinSpan)
	if r < 14.9 || r > 15.1 {
		t.Fatalf("100 to 70 in 2 s: %v", r)
	}
	// every sample is older than 3 s by now and drops
	tr, r = lifeTrailAdd(tr, t0.Add(5500*time.Millisecond), 70, leaveMinSpan)
	if r != 0 || len(tr) != 1 {
		t.Fatalf("flat life, window moved: rate %v len %d", r, len(tr))
	}
	_, r = lifeTrailAdd(tr, t0.Add(6*time.Second), 90, leaveMinSpan) // a potion: life rose
	if r != 0 {
		t.Fatalf("rising life: %v", r)
	}
}

func TestLeaveTimeDecide(t *testing.T) {
	need := (2600 + 1000) / 1000.0
	for _, b := range leaveBuilds {
		t.Run(b.name, func(t *testing.T) {
			// 40 life at 20/s = 2 s left < 3.6: portal in place of a drink or nothing, in a fight or not
			for _, fight := range []bool{true, false} {
				for _, a := range []SafetyAction{SafetyNone, DrinkLife} {
					in := leaveInput(40, b.max, 20, need)
					in.InFight = fight
					if got := leaveTimeDecide(in, a); got != TownPortal {
						t.Errorf("fight=%v from %v: %v", fight, a, got)
					}
				}
			}
			cases := []struct {
				name string
				mod  func(*SafetyInput)
			}{
				{"time left above the line", func(in *SafetyInput) { in.Life = 100 }}, // 5 s
				{"life not falling", func(in *SafetyInput) { in.LeaveLossPerSec = 0 }},
				{"rule off (need 0)", func(in *SafetyInput) { in.LeaveNeedSec = 0 }},
				{"no hostile in view", func(in *SafetyInput) { in.Hostile = false }},
				{"no portal", func(in *SafetyInput) { in.HasPortal = false }},
				{"in town", func(in *SafetyInput) { in.InTown = true }},
				{"staged boss fight", func(in *SafetyInput) { in.Staged = true }},
			}
			for _, c := range cases {
				in := leaveInput(40, b.max, 20, need)
				c.mod(&in)
				if got := leaveTimeDecide(in, DrinkLife); got != DrinkLife {
					t.Errorf("%s: %v", c.name, got)
				}
			}
			for _, a := range []SafetyAction{Chicken, CrowdAbandon, DrinkMana + 100} {
				if got := leaveTimeDecide(leaveInput(40, b.max, 20, need), a); got != a && a != DrinkMana+100 {
					t.Errorf("action %v replaced by %v", a, got)
				}
			}
		})
	}
}

// The cast goes through the guard and its one waiver: exposed above the chicken line the answer stays the drink; at the
// chicken line a softcore hero casts anyway.
func TestLeaveTimeUsesTheOneWaiver(t *testing.T) {
	withGuardOne(t)
	boss := []Target{{Mon: rowAndariel(), Dist: 1, Boss: true}, {Mon: rowAndariel(), Dist: 2, Boss: true}}
	for _, b := range guardBuilds {
		p := &d2.Player{Class: b.cls, Life: b.maxL * 60 / 100, MaxLife: b.maxL, Difficulty: d2.Normal, Area: 2}
		in := guardInput(p, boss)
		in.LeaveNeedSec, in.LeaveLossPerSec, in.Hostile = 3.6, float64(p.Life)/2, true // 2 s left
		if got := leaveTimeDecide(in, DrinkLife); got != DrinkLife {
			t.Errorf("%s: exposed cast above the line: %v", b.name, got)
		}
		in.Life = in.Max * 10 / 100
		in.LeaveLossPerSec = float64(in.Life) / 2
		if got := leaveTimeDecide(in, DrinkLife); got != TownPortal {
			t.Errorf("%s: waived at the chicken line: %v", b.name, got)
		}
	}
}

func TestSafetyRuleLeaveFields(t *testing.T) {
	for name, r := range map[string]*SafetyRule{"sorceress/cold": ProfileFor(d2.Sorceress, "cold").Safety, "paladin/hammerdin": ProfileFor(d2.Paladin, "hammerdin").Safety} {
		if r.leaveNeedSec() != 3.6 {
			t.Errorf("%s: need %v", name, r.leaveNeedSec())
		}
	}
	if (*SafetyRule)(nil).leaveNeedSec() != 0 || (&SafetyRule{CrowdN: 4, Source: "U x"}).leaveNeedSec() != 0 {
		t.Error("a rule without a cast time must be off")
	}
	if err := (&SafetyRule{LeaveCastMs: 2600}).check(); err == nil {
		t.Error("leave fields without a source tag must be an error")
	}
	if err := (&SafetyRule{LeaveCastMs: -1, Source: "U x"}).check(); err == nil {
		t.Error("negative cast time must be an error")
	}
}

// walkLeg drives Safety over a quiet walking leg: a hostile 30 subtiles out (outside the fight radius), life falling from
// 120 to 75 of 200 over 1.5 s (30 per s, 2.5 s left), a healing potion in the belt.
func walkLeg(t *testing.T, cls d2.Class, on int) SafetyAction {
	t.Helper()
	h := newHarness(t, func(tu *env.Tuning) { tu.Combat.LeaveTime = on })
	h.s.class = cls
	h.s.stock(itHP1, 0, 4) // above combat.townPotionMin: today's answer at 37 percent is a drink
	h.s.addMon(10, clsFallen, h.s.px+30, h.s.py, 30, 0, 0)
	h.s.maxL, h.s.life = 200, 120
	snap, _ := h.s.snapshot()
	h.f.Safety(snap)
	h.s.mu.Lock()
	h.s.t = h.s.t.Add(1500 * time.Millisecond)
	h.s.life = 75
	h.s.mu.Unlock()
	snap, _ = h.s.snapshot()
	return h.f.Safety(snap)
}

func TestLeaveTimeWalkingLeg(t *testing.T) {
	for _, b := range leaveBuilds {
		t.Run(b.name, func(t *testing.T) {
			if got := walkLeg(t, b.cls, 1); got != TownPortal {
				t.Errorf("knob on: %v", got)
			}
			// identity: the knob off is exactly today's answer
			if got := walkLeg(t, b.cls, 0); got != DrinkLife {
				t.Errorf("knob off: want today's drink, got %v", got)
			}
		})
	}
}

// Knob off = zero diff: the same snapshots give the same actions with the knob at its default and with the rule fields
// stripped from the profile (the rule reads nothing while off, and keeps no trail).
func TestLeaveTimeOffIsIdentical(t *testing.T) {
	if env.DefaultCombatTuning().LeaveTime != 0 {
		t.Fatal("combat.leaveTime must default to 0")
	}
	for _, b := range leaveBuilds {
		h := newHarness(t)
		h.s.class = b.cls
		h.s.stock(itHP1, 0, 2)
		h.s.addMon(10, clsFallen, h.s.px+2, h.s.py, 30, 0, 0)
		h.s.maxL = float64(b.max)
		for _, life := range []float64{170, 150, 100, 60, 40} {
			h.s.mu.Lock()
			h.s.t = h.s.t.Add(time.Second)
			h.s.life = life * float64(b.max) / 170
			h.s.mu.Unlock()
			snap, _ := h.s.snapshot()
			p := snap.Player
			in := SafetyInput{Life: p.Life, Max: p.MaxLife, HasPortal: true, Softcore: true, InFight: true, Tune: env.DefaultCombatTuning()}
			if got, want := leaveTimeDecide(in, DrinkLife), DrinkLife; got != want {
				t.Fatalf("%s life %v: %v", b.name, life, got)
			}
			if len(h.f.leaveTrail) != 0 {
				t.Fatalf("%s: a trail was kept with the knob off", b.name)
			}
			h.f.Safety(snap)
			if len(h.f.leaveTrail) != 0 {
				t.Fatalf("%s: Safety kept a trail with the knob off", b.name)
			}
		}
	}
}

// The curse retreat with no potion in the belt, end to end through Fighter.Safety. Guard quiet: the old answer, TownPortal.
// Guard exposing the cast (guardone on, a pack of adjacent hostiles): knob 1 opens no portal; knob 0 keeps TownPortal
// whatever the guard says. (A pack potion is drunk before this branch is reached, once life is under combat.packDrinkPct.)
func TestCurseRetreatPortalAsksTheGuard(t *testing.T) {
	withGuardOne(t)
	for _, b := range leaveBuilds {
		for _, c := range []struct {
			name     string
			crowd    int
			on, want int
		}{
			{"quiet, knob 0", 1, 0, int(TownPortal)},
			{"quiet, knob 1", 1, 1, int(TownPortal)},
			{"exposed, knob 0 untouched", 4, 0, int(TownPortal)},
			{"exposed, knob 1: no portal", 4, 1, int(SafetyNone)},
		} {
			h := newHarness(t, func(tu *env.Tuning) { tu.Combat.LeaveTime = c.on; tu.Bot.CastGuardMode = 3 })
			h.s.class = b.cls
			for i := 0; i < c.crowd; i++ {
				h.s.addMon(uint32(10+i), clsFallen, h.s.px+1, h.s.py, 110, 0, 0)
			}
			snap, _ := h.s.snapshot()
			p := snap.Player
			p.MaxLife, p.Life = 100, 55
			id := curseIDs.Amplify
			p.States[id>>5] |= 1 << (uint(id) & 31)
			if exp, _ := h.f.CastExposed(snap); exp != (c.crowd > 1) {
				t.Fatalf("%s %s: premise, CastExposed %v", b.name, c.name, exp)
			}
			if a := h.f.Safety(snap); int(a) != c.want {
				t.Errorf("%s %s: %v, want %v", b.name, c.name, a, SafetyAction(c.want))
			}
		}
	}
}

// A 600 ms span reads no rate at the default 1000 ms and a rate at the profile's 500 ms, for both builds' rows.
func TestLeaveMinSpanFromTheRule(t *testing.T) {
	t0 := time.Unix(1000, 0)
	for name, r := range map[string]*SafetyRule{"sorceress/cold": ProfileFor(d2.Sorceress, "cold").Safety, "paladin/hammerdin": ProfileFor(d2.Paladin, "hammerdin").Safety} {
		if got := r.leaveMinSpanOf(); got != 500*time.Millisecond {
			t.Fatalf("%s: span %v", name, got)
		}
		tr, _ := lifeTrailAdd(nil, t0, 100, r.leaveMinSpanOf())
		if _, rate := lifeTrailAdd(tr, t0.Add(600*time.Millisecond), 70, leaveMinSpan); rate != 0 {
			t.Errorf("%s: default span read a rate %v", name, rate)
		}
		if _, rate := lifeTrailAdd(tr, t0.Add(600*time.Millisecond), 70, r.leaveMinSpanOf()); rate < 49 || rate > 51 {
			t.Errorf("%s: 500 ms span rate %v", name, rate)
		}
	}
	if (&SafetyRule{LeaveCastMs: 2600, Source: "U x"}).leaveMinSpanOf() != leaveMinSpan {
		t.Error("an unset span must be leaveMinSpan")
	}
	for _, bad := range []int{-1, 3001} {
		ps := []Profile{{Class: "sorceress", Safety: &SafetyRule{LeaveCastMs: 2600, LeaveMinSpanMs: bad, Source: "U x"}}}
		if err := validateSafety(ps); err == nil || !strings.Contains(err.Error(), "sorceress") {
			t.Errorf("span %d: error %v", bad, err)
		}
	}
}
