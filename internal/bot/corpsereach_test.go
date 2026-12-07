package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Card corpseretrieve (live 2026-12-06, seed 2601): the corpse decision is by reach (monster level within clvl plus
// bot.corpseReachLvl), a death spot gets at most bot.corpseSpotTries corpse runs, and with bot.corpseSpiralRun a spiral
// with the weapon or body armour on the body becomes a gear-first run that may cross the area's ban. Two builds each.
var corpseClasses = []d2.Class{d2.Paladin, d2.Sorceress}

func TestCorpseDecisionByReach(t *testing.T) {
	for _, class := range corpseClasses {
		g, _, _ := repeatRig(t)
		ml := 4
		g.r.mlvlFn = func(int, d2.Difficulty) int { return ml }
		g.w.set(func(w *world) { w.level, w.area, w.class = 7, 1, class })
		s, _ := g.w.snapshot()
		mk := func() *recovery {
			return &recovery{rec: DeathRecord{Time: g.clock.Now(), Area: 4, AreaName: "Stony Field", CorpseValue: 700, Pos: input.Point{X: 227, Y: 55}}, area: 4, pos: input.Point{X: 227, Y: 55}}
		}
		if ok, why := g.r.retrievalDecision(mk(), s); !ok {
			t.Errorf("%v: clvl 7 in a monster level 4 area did not retrieve: %q", class, why)
		}
		ml = 9 // clvl 7 + reach 2
		if ok, why := g.r.retrievalDecision(mk(), s); !ok {
			t.Errorf("%v: monster level at the reach edge refused: %q", class, why)
		}
		ml = 10
		if ok, why := g.r.retrievalDecision(mk(), s); ok || !strings.Contains(why, "out of reach") {
			t.Errorf("%v: monster level 10 at clvl 7: ok=%v %q", class, ok, why)
		}
		// unknown monster level: the plan's enter level with the same slack
		ml = 0
		enter := 0
		for _, st := range g.r.d.Plan.Steps["normal"] {
			if st.Area == 4 {
				enter = st.EnterLvl
			}
		}
		if enter < 4 {
			continue // the rig's plan has no usable Stony Field row
		}
		g.w.set(func(w *world) { w.level = enter - 2 })
		s, _ = g.w.snapshot()
		if ok, why := g.r.retrievalDecision(mk(), s); !ok {
			t.Errorf("%v: clvl %d with enter level %d refused: %q", class, enter-2, enter, why)
		}
		g.w.set(func(w *world) { w.level = enter - 3 })
		s, _ = g.w.snapshot()
		if ok, why := g.r.retrievalDecision(mk(), s); ok || !strings.Contains(why, "area needs level") {
			t.Errorf("%v: clvl %d with enter level %d: ok=%v %q", class, enter-3, enter, ok, why)
		}
	}
}

func TestCorpseSpotTriesGiveUp(t *testing.T) {
	for _, class := range corpseClasses {
		g, _, _ := repeatRig(t)
		g.r.mlvlFn = func(int, d2.Difficulty) int { return 8 }
		g.w.set(func(w *world) { w.level, w.area, w.class = 14, 1, class })
		s, _ := g.w.snapshot()
		now := g.clock.Now()
		spot := input.Point{X: 158, Y: 86}
		g.r.obMu.Lock()
		g.r.dlog.add(DeathRecord{Time: now.Add(-20 * time.Minute), Area: 26, Pos: input.Point{X: 160, Y: 85}, CorpseRuns: 3})
		g.r.obMu.Unlock()
		rec := &recovery{rec: DeathRecord{Time: now, Area: 26, CorpseValue: 2000, Pos: spot}, area: 26, pos: spot}
		if ok, why := g.r.retrievalDecision(rec, s); ok || !strings.Contains(why, "gave up on this death spot after 3") {
			t.Errorf("%v: third run limit: ok=%v %q", class, ok, why)
		}
		far := input.Point{X: 40, Y: 200}
		rec = &recovery{rec: DeathRecord{Time: now, Area: 26, CorpseValue: 2000, Pos: far}, area: 26, pos: far}
		if ok, why := g.r.retrievalDecision(rec, s); !ok {
			t.Errorf("%v: another spot of the area refused: %q", class, why)
		}
		g.r.e.Tune.Bot.CorpseSpotTries = 0
		rec = &recovery{rec: DeathRecord{Time: now, Area: 26, CorpseValue: 2000, Pos: spot}, area: 26, pos: spot}
		if ok, why := g.r.retrievalDecision(rec, s); !ok {
			t.Errorf("%v: limit 0 still refused: %q", class, why)
		}
	}
}

func TestCorpseSpiralGearFirstRun(t *testing.T) {
	for _, class := range corpseClasses {
		g, _, _ := repeatRig(t)
		g.r.mlvlFn = func(int, d2.Difficulty) int { return 8 }
		g.w.set(func(w *world) { w.level, w.area, w.class, w.items = 14, 1, class, nil }) // respawned naked
		s, _ := g.w.snapshot()
		now := g.clock.Now()
		g.r.skipArea(26, time.Hour, whyDeath)
		mk := func() *recovery {
			return &recovery{rec: DeathRecord{Time: now, Area: 26, CorpseValue: 2000, Pos: input.Point{X: 158, Y: 86}}, area: 26, pos: input.Point{X: 158, Y: 86}, equipBefore: 7}
		}
		g.r.e.Tune.Bot.CorpseSpiralRun = 0
		if ok, why := g.r.retrievalDecision(mk(), s); ok || !strings.Contains(why, "death spiral") {
			t.Errorf("%v: knob off must abandon: ok=%v %q", class, ok, why)
		}
		g.r.e.Tune.Bot.CorpseSpiralRun = 1
		rec := mk()
		ok, why := g.r.retrievalDecision(rec, s)
		if !ok || !rec.gearFirst || !rec.liftBan || !strings.Contains(rec.lostCore, "body armour") || !strings.Contains(why, "gear-first") {
			t.Errorf("%v: spiral with the gear on the body: ok=%v %q rec=%+v", class, ok, why, rec)
		}
		// nothing core lost (same worn count): still the abandon
		rec = mk()
		rec.equipBefore = 0
		if ok, _ := g.r.retrievalDecision(rec, s); ok {
			t.Errorf("%v: spiral without core gear on the body ran", class)
		}
		// the ban is crossed only by that corpse run
		if why := g.r.areaAllowed(s, 26); why == "" {
			t.Errorf("%v: ban open without a corpse run", class)
		}
		g.r.corpseLift.Store(26)
		if why := g.r.areaAllowed(s, 26); why == "" {
			t.Errorf("%v: ban open with the lift but no run under way", class)
		}
		g.r.corpseRun.Store(true)
		if g.r.routeBanned(26, 26) {
			t.Errorf("%v: the corpse run could not route into its own area", class)
		}
		if g.r.corpseLiftsBan(27) {
			t.Errorf("%v: the lift opened another area", class)
		}
		g.r.corpseRun.Store(false)
		g.r.corpseLift.Store(0)
	}
}

func TestCorpseSpotRunsCountsNearbyRecent(t *testing.T) {
	g, _, _ := repeatRig(t)
	now := g.clock.Now()
	g.r.obMu.Lock()
	g.r.dlog.add(DeathRecord{Time: now.Add(-10 * time.Minute), Area: 26, Pos: input.Point{X: 150, Y: 80}, CorpseRuns: 1})
	g.r.dlog.add(DeathRecord{Time: now.Add(-13 * time.Hour), Area: 26, Pos: input.Point{X: 150, Y: 80}, CorpseRuns: 5}) // too old
	g.r.dlog.add(DeathRecord{Time: now.Add(-5 * time.Minute), Area: 28, Pos: input.Point{X: 150, Y: 80}, CorpseRuns: 5})  // other area
	at := now.Add(-time.Minute)
	g.r.dlog.add(DeathRecord{Time: at, Area: 26, Pos: input.Point{X: 155, Y: 85}})
	g.r.obMu.Unlock()
	g.r.noteCorpseRun(at)
	if n := g.r.corpseSpotRuns(26, input.Point{X: 158, Y: 86}, now); n != 2 {
		t.Fatalf("spot runs %d, want 2", n)
	}
}
