package combat

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/loadout"
)

type simRun struct {
	keys        []string
	moves, cast int
	end         time.Time
}

// Card breakerdrop (user 2026-11-29): a simulator that refuses every paid cast (the pool never drops) records the
// failures as no_effect, and the hero keeps its rotation: nothing is skipped because of failed casts.
func TestExpectRefusedCastsAreRecordedNeverSkipped(t *testing.T) {
	h := novaHarness(t)
	buf := logTo(h)
	h.s.castCost = 1e6
	for i := 0; i < 3; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 101+float64(i), 101, 60, 1, 0)
	}
	h.f.Clear(context.Background(), ClearOpts{Timeout: 8 * time.Second})
	keys := h.s.castKeys
	if len(keys) < 6 {
		t.Fatalf("too few casts to judge: %v", keys)
	}
	for i := 3; i < len(keys); i++ { // the nova rotation (nova, bolt, bolt) repeats unchanged to the end
		if keys[i] != keys[i-3] {
			t.Fatalf("the rotation changed after failed casts at cast %d: %v", i, keys)
		}
	}
	fails := 0
	for _, c := range h.f.ExpectCounters() {
		fails += c.NoEffect
	}
	if fails < 3 {
		t.Errorf("refused casts must be recorded as no_effect: %v", h.f.ExpectCounters())
	}
	if out := buf.String(); !strings.Contains(out, "cast expect failed") || !strings.Contains(out, "reason=no_effect") || strings.Contains(out, "demoted") {
		t.Errorf("failure line:\n%s", out)
	}
}

// Recording on by default changes no decision: the same fight with casts that land settles them as met.
func TestExpectMetCastsSettleOK(t *testing.T) {
	h := novaHarness(t)
	h.s.castCost = 20
	for i := 0; i < 3; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 101+float64(i), 101, 60, 1, 0)
	}
	h.f.Clear(context.Background(), ClearOpts{Timeout: 8 * time.Second})
	ok := 0
	for _, c := range h.f.ExpectCounters() {
		ok += c.OK
	}
	if ok == 0 {
		t.Errorf("paid casts that landed must settle as met: %v", h.f.ExpectCounters())
	}
}

// The canary case (Paladin Zeal short of mana, logged as a demotion before): the failures are no_mana (not a defect),
// logged once per window, and Zeal stays the first attack on the example and on an own list. The Sorceress check
// below is the second build.
func TestExpectZealShortOfManaNeverSkipped(t *testing.T) {
	ownPal := &loadout.File{Schema: loadout.Schema, Class: "paladin", Slots: []loadout.Slot{{Skill: "Zeal"}, {Skill: "Attack"}}}
	for _, own := range []bool{false, true} {
		h, g := newHandGame(t)
		h.f.e.In = &d2dClick{handGame: g}
		h.f.SetListRows(nil)
		h.f.SetHotkeys(nil)
		if own {
			h.f.Loadout = NewLoadout(fileOf(ownPal), testCaps(t), nil)
		}
		buf := logTo(h)
		a := h.f.attackSkills(g.p)
		if len(a) == 0 || a[0].Name != "Zeal" {
			t.Fatalf("own %v: before: %v", own, a)
		}
		zeal := a[0]
		short := *g.p
		short.Mana = zeal.Cost - 1
		for range 20 {
			h.f.expectRecord(&short, zeal, h.f.expectCause(&short, zeal, input.Point{X: 104, Y: 100}))
			h.s.t = h.s.t.Add(2 * time.Second)
			h.f.expectTick(&short)
		}
		if c := h.f.ExpectCounters()["Zeal"]; c.NoMana != 20 || c.NoEffect != 0 {
			t.Errorf("own %v: counters %+v, want 20 no_mana", own, c)
		}
		if out := buf.String(); strings.Count(out, "cast expect failed") != 2 || !strings.Contains(out, "reason=no_mana") || !strings.Contains(out, "defect=false") {
			t.Errorf("own %v: want two rate-limited no_mana lines in 40 s:\n%s", own, out)
		}
		if a := h.f.attackSkills(g.p); len(a) == 0 || a[0].Name != "Zeal" {
			t.Errorf("own %v: Zeal skipped after failed casts: %v", own, a)
		}
	}
}

func TestExpectSorceressAttackNeverSkipped(t *testing.T) {
	h := novaHarness(t)
	snap, _ := h.s.snapshot()
	before := h.f.attackSkills(snap.Player)
	if len(before) == 0 {
		t.Fatal("no attack")
	}
	for range 50 {
		h.f.expectSettle(expectation{skill: before[0].Name}, expectNoEffect, snap.Player)
	}
	after := h.f.attackSkills(snap.Player)
	if len(after) != len(before) || after[0].Name != before[0].Name {
		t.Errorf("failed casts changed the attack list: %v -> %v", before, after)
	}
}

// A cast inside the skill's own delay or without a clear line is classified before it is sent.
func TestExpectCauseClassifies(t *testing.T) {
	h := novaHarness(t)
	f := h.f
	p := &d2.Player{X: 100, Y: 100, Mana: 100}
	bolt := SkillSpec{ID: 999, Name: "Some Bolt", Kind: KindBolt, Cost: 5, Delay: time.Second}
	if got := f.expectCause(p, bolt, input.Point{X: 110, Y: 100}); got != "" {
		t.Errorf("clear: %q", got)
	}
	f.lastCastSkill[bolt.ID] = f.now()
	if got := f.expectCause(p, bolt, input.Point{X: 110, Y: 100}); got != expectCooldown {
		t.Errorf("cooldown: %q", got)
	}
	delete(f.lastCastSkill, bolt.ID)
	f.sight = func(a, b input.Point) bool { return false }
	if got := f.expectCause(p, bolt, input.Point{X: 110, Y: 100}); got != expectLOS {
		t.Errorf("los: %q", got)
	}
	melee := bolt
	melee.Kind = KindMelee
	if got := f.expectCause(p, melee, input.Point{X: 101, Y: 100}); got != "" {
		t.Errorf("melee needs no line: %q", got)
	}
	p.Mana = 1
	if got := f.expectCause(p, bolt, input.Point{X: 110, Y: 100}); got != expectNoMana {
		t.Errorf("mana: %q", got)
	}
}

// A cast on a big pool shows less than its cost because the pool regenerates meanwhile (V: the castnoeffect run, a
// clvl 30 Barbarian, pool 317: Frenzy cost 2 dropped 1, Shout cost 6 dropped 4). Any drop by the end of the window is
// met; no drop at all stays the defect; a pool that jumped up (potion, setup refill) is not a defect either. Run on
// the Paladin and the Sorceress harness.
func TestExpectRegenAndRefillAreNotDefects(t *testing.T) {
	cases := []struct {
		name  string
		pool  []int // the pool at each tick after the cast, cast at 300
		cost  int
		reset string
	}{
		{"partial drop", []int{299, 299, 300}, 6, ""},
		{"no drop", []int{300, 300, 300}, 6, expectNoEffect},
		{"regen only rises", []int{300, 301, 302}, 6, expectNoEffect},
		{"refill", []int{300, 330, 330}, 6, expectRefill},
		{"full drop", []int{294, 296, 296}, 6, ""},
	}
	run := func(t *testing.T, f *Fighter, step func(time.Duration), p *d2.Player, name string) {
		for _, c := range cases {
			sp := SkillSpec{Name: name, Cost: c.cost}
			f.expect = expectLedger{}
			p.Mana = 300
			f.expectRecord(p, sp, "")
			for _, m := range c.pool {
				p.Mana = m
				step(50 * time.Millisecond)
				f.expectTick(p)
			}
			step(5 * time.Second)
			f.expectTick(p)
			got := f.ExpectCounters()[name]
			want := ExpectCounters{}
			switch c.reset {
			case "":
				want.OK = 1
			case expectNoEffect:
				want.NoEffect = 1
			case expectRefill:
				want.Refill = 1
			}
			if got != want {
				t.Errorf("%s %s: counters %+v, want %+v", name, c.name, got, want)
			}
		}
	}
	h := novaHarness(t)
	snap, _ := h.s.snapshot()
	run(t, h.f, func(d time.Duration) { h.s.t = h.s.t.Add(d) }, snap.Player, "Frost Nova")
	ph, g := newHandGame(t)
	run(t, ph.f, func(d time.Duration) { ph.s.t = ph.s.t.Add(d) }, g.p, "Zeal")
}
