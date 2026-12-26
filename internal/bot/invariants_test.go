package bot

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// Two heroes with different numbers: the rows take their lines from the facts, so nothing names a class.
type invHero struct {
	name                       string
	maxLife, drinkPct, chicken int
	kitMissing                 []string
}

var invHeroes = []invHero{
	{"sorc", 176, 55, 25, []string{"town portal", "mana potions 0/4"}},
	{"pala", 520, 45, 30, []string{"healing potions 0/3"}},
}

func (h invHero) facts(now time.Time) invFacts {
	return invFacts{now: now, area: 3, life: h.maxLife, maxLife: h.maxLife, lifePct: 100, xp: 1000, kills: 10, gold: 5000,
		beltHP: 4, tp: 2, state: string(StateClearing), step: "clear", drinkPct: h.drinkPct, chickenPct: h.chicken}
}

// run feeds facts once a second for n seconds, mutating them with edit, and returns the names that fired.
func runInv(m *invMon, f invFacts, n int, edit func(*invFacts, int)) map[string]int {
	got := map[string]int{}
	for i := 0; i < n; i++ {
		f.now = f.now.Add(time.Second)
		if edit != nil {
			edit(&f, i)
		}
		for _, h := range m.tick(f) {
			got[h.Name]++
		}
	}
	return got
}

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

func TestInvariantTableComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range invRows {
		if seen[r.Name] || r.Why == "" {
			t.Fatalf("row %q duplicated or without a why", r.Name)
		}
		seen[r.Name] = true
	}
	if len(invRows) < 12 {
		t.Fatalf("%d rows", len(invRows))
	}
}

func TestInvariantHealthyHeroFiresNothing(t *testing.T) {
	for _, h := range invHeroes {
		m := &invMon{}
		if got := runInv(m, h.facts(t0), 3000, func(f *invFacts, i int) { f.xp += uint32(i); f.step = fmt.Sprint("clear ", i/100) }); len(got) != 0 {
			t.Errorf("%s: healthy hero fired %v", h.name, got)
		}
	}
}

func TestInvariantMustFail(t *testing.T) {
	cases := []struct {
		name string
		n    int
		edit func(h invHero) func(*invFacts, int)
		want string
	}{
		{"low life, potions, none drunk", 20, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.life, f.lifePct, f.hostiles = h.maxLife/5, 20, 2 }
		}, "potion-not-drunk"},
		{"chicken line, scrolls, hostiles", 20, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.lifePct, f.hostiles, f.life = h.chicken-1, 3, 1 }
		}, "portal-not-cast"},
		{"stuck in a pack at half life", 20, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.lifePct, f.life, f.hostiles = 50, h.maxLife/2, 7 }
		}, "stuck-in-pack"},
		{"resupplying in a field", 30, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.state, f.step = string(StateResupplying), "chores" }
		}, "resupply-in-field"},
		{"life zero while alive", 10, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.life, f.lifePct = 0, 0; f.inTown = true }
		}, "life-zero-alive"},
		{"xp frozen in the field", 2000, func(h invHero) func(*invFacts, int) { return nil }, "xp-frozen"},
		{"mode without exit", 1500, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.xp = 1000; f.inTown = true }
		}, "mode-no-exit"},
		{"corpse never resolved", 5, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, _ int) { f.corpsePending, f.corpseSince = true, t0.Add(-time.Hour) }
		}, "corpse-unresolved"},
		{"poor for two hours while killing", 7300, func(h invHero) func(*invFacts, int) {
			return func(f *invFacts, i int) { f.gold, f.kills = 3, 10+i; f.xp += 1 }
		}, "economy-stall"},
	}
	for _, h := range invHeroes {
		for _, c := range cases {
			m := &invMon{}
			if got := runInv(m, h.facts(t0), c.n, c.edit(h)); got[c.want] == 0 {
				t.Errorf("%s/%s: %s did not fire (%v)", h.name, c.name, c.want, got)
			}
		}
	}
}

func TestInvariantDrinkClearsIt(t *testing.T) {
	h := invHeroes[0]
	m := &invMon{}
	got := runInv(m, h.facts(t0), 60, func(f *invFacts, i int) { f.life, f.lifePct = 40, 20; f.drank = int64(i / 3) })
	if got["potion-not-drunk"] != 0 {
		t.Fatalf("a hero that drinks every 3 s fired: %v", got)
	}
}

func TestInvariantFieldEntry(t *testing.T) {
	for _, h := range invHeroes {
		m := &invMon{}
		f := h.facts(t0)
		f.inTown = true
		runInv(m, f, 3, nil)
		f.inTown, f.lifePct, f.life = false, 30, h.maxLife*3/10
		f.kitKnown, f.kitMissing = true, h.kitMissing
		var names []string
		for _, x := range m.tick(f) {
			names = append(names, x.Name)
		}
		if strings.Join(names, ",") != "field-entry-hurt,field-entry-no-kit" {
			t.Errorf("%s: %v", h.name, names)
		}
	}
}

func TestInvariantTownThrash(t *testing.T) {
	m := &invMon{}
	f := invHeroes[1].facts(t0)
	got := runInv(m, f, 40*60, func(f *invFacts, i int) { f.inTown = i%120 < 60 })
	if got["town-thrash"] == 0 {
		t.Fatalf("20 trips in 40 min did not fire: %v", got)
	}
}

func TestInvariantRefusals(t *testing.T) {
	m := &invMon{}
	f := invHeroes[0].facts(t0)
	runInv(m, f, 2, nil)
	for i := 0; i < 10; i++ {
		m.noteRefusal("step: not ready")
	}
	m.noteRefusalFailure("quest board step", errors.New("not ready: early road"))
	var names []string
	f.now = f.now.Add(time.Second)
	for _, x := range m.tick(f) {
		names = append(names, x.Name)
	}
	if strings.Join(names, ",") != "refusal-as-failure,refusal-storm" {
		t.Fatalf("%v", names)
	}
	if !isRefusal(fmt.Errorf("x: %w", errAreaGated)) || !isRefusal(errors.New("not ready: kit")) || isRefusal(errors.New("walk failed")) {
		t.Fatal("isRefusal")
	}
}

func TestInvariantRateLimitAndMinute(t *testing.T) {
	m := &invMon{}
	f := invHeroes[0].facts(t0)
	got := runInv(m, f, 300, func(f *invFacts, _ int) { f.life, f.lifePct, f.hostiles = 1, 1, 2 })
	if n := got["potion-not-drunk"]; n < 3 || n > 6 {
		t.Fatalf("a 5 minute episode logged %d lines, want one per minute or so", n)
	}
	kv := m.minuteKV()
	if len(kv) != 2 || !strings.Contains(kv[1].(string), "potion-not-drunk=") {
		t.Fatalf("minute kv %v", kv)
	}
	if m.minuteKV() != nil || m.Totals()["potion-not-drunk"] != got["potion-not-drunk"] {
		t.Fatal("minute counts are drained, totals are not")
	}
}

func TestInvariantDeadFiresNothing(t *testing.T) {
	m := &invMon{}
	f := invHeroes[0].facts(t0)
	f.dead = true
	if got := runInv(m, f, 50, func(f *invFacts, _ int) { f.life, f.lifePct = 0, 0 }); len(got) != 0 {
		t.Fatalf("%v", got)
	}
}

// The hook: invTick builds the facts from a snapshot, logs one `invariant` line and calls OnInvariant.
func TestInvTickLogsAndCallsOracle(t *testing.T) {
	g := newRig(t)
	buf := &lockedBuf{}
	g.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	var hits []string
	g.r.d.OnInvariant = func(n, _ string) { hits = append(hits, n) }
	snap := &d2.Snapshot{Player: &d2.Player{Area: 3, Life: 0, MaxLife: 100, Level: 5, Mode: 1}}
	for i := 0; i < 5; i++ {
		g.clock.Sleep(time.Second)
		g.r.invTick(snap, control{})
	}
	out := buf.String()
	if !strings.Contains(out, "invariant life-zero-alive") || len(hits) != 1 || g.r.InvariantHits()["life-zero-alive"] != 1 {
		t.Fatalf("hits %v log %q", hits, out)
	}
}

func TestInvariantCountersHardAndSince(t *testing.T) {
	var m invMon
	if len(m.Counters()) != 0 {
		t.Fatal("counters before the first tick")
	}
	for _, h := range invHeroes {
		var mm invMon
		f := h.facts(t0)
		f.life, f.lifePct, f.beltHP, f.hostiles = 1, 1, 4, 2
		runInv(&mm, f, 20, nil) // potion-not-drunk fires for every hero
		hard := map[string]bool{}
		var got *InvCounter
		cs := mm.Counters()
		for i := range cs {
			if cs[i].Hard {
				hard[cs[i].Name] = true
			}
			if cs[i].Name == "potion-not-drunk" {
				got = &cs[i]
			}
		}
		for _, n := range []string{"potion-not-drunk", "life-zero-alive", "refusal-storm", "xp-frozen", "mode-no-exit", "corpse-unresolved", "no-combat-profile", "build-drift", "call-stall"} {
			if !hard[n] {
				t.Errorf("%s: %s is not hard", h.name, n)
			}
		}
		if hard["town-thrash"] || len(hard) != 9 {
			t.Errorf("%s: hard set %v", h.name, hard)
		}
		if got == nil || got.Count == 0 || got.Since.IsZero() || got.First.IsZero() || got.Last.Before(got.First) {
			t.Errorf("%s: potion-not-drunk counter %+v", h.name, got)
		}
	}
}

// Questy 2026-11-26: 37 minutes of healthy levelling in one step ("Quest: fighting (Level up to 13)", xp +6300) fired mode-no-exit
// 19 times. A mode whose progress signals move never fires; one that is stuck does; a chore state has a ten minute cap.
func TestModeNoExitNeedsNoProgress(t *testing.T) {
	for _, h := range invHeroes {
		for _, c := range []struct {
			name  string
			n     int
			state string
			edit  func(f *invFacts, i int)
			fires bool
		}{
			{"levelling, xp rising", 2400, string(StateClearing), func(f *invFacts, i int) {
				f.xp += uint32(i / 7)
				f.kills += i / 30
				f.step = "Quest: fighting (Level up to 13)"
			}, false},
			{"levelling, only gold moving", 2400, string(StateClearing), func(f *invFacts, i int) { f.xp, f.gold = 1000, 5000+i/50; f.step = "farm" }, false},
			{"stuck, nothing moves", 1500, string(StateClearing), func(f *invFacts, i int) { f.xp = 1000; f.step = "Quest: fighting (Level up to 13)" }, true},
			{"chore state past ten minutes", 700, string(StateResupplying), func(f *invFacts, i int) { f.xp += uint32(i); f.step = "chores" }, true},
			{"chore state under ten minutes", 500, string(StateResupplying), func(f *invFacts, i int) { f.xp += uint32(i); f.step = "chores" }, false},
		} {
			m := &invMon{}
			f := h.facts(t0)
			f.state = c.state
			f.inTown = c.state == string(StateResupplying)
			got := runInv(m, f, c.n, c.edit)
			if (got["mode-no-exit"] > 0) != c.fires {
				t.Errorf("%s/%s: mode-no-exit fired %d, want fires=%v", h.name, c.name, got["mode-no-exit"], c.fires)
			}
		}
	}
}

// aura-off: a hero with an aura skill learned whose state reads 0 in the field for 10 s; an active aura, a hero without an
// aura skill and a hero in town fire nothing. Both heroes (the rows read facts, not classes).
func TestInvariantAuraOff(t *testing.T) {
	for _, h := range invHeroes {
		off := func(f *invFacts, _ int) { f.auraWatch, f.aura = true, 0 }
		if got := runInv(&invMon{}, h.facts(t0), 20, off); got["aura-off"] == 0 {
			t.Errorf("%s: aura-off did not fire: %v", h.name, got)
		}
		for name, edit := range map[string]func(*invFacts, int){
			"aura up":       func(f *invFacts, _ int) { f.auraWatch, f.aura = true, 98 },
			"no aura skill": func(f *invFacts, _ int) { f.auraWatch, f.aura = false, 0 },
			"in town":       func(f *invFacts, _ int) { f.auraWatch, f.aura, f.inTown = true, 0, true },
		} {
			if got := runInv(&invMon{}, h.facts(t0), 60, edit); got["aura-off"] != 0 {
				t.Errorf("%s/%s: fired %v", h.name, name, got)
			}
		}
	}
}

// summon-missing: a hero with a summon skill learned, mana for it and hostiles near whose minion count reads 0 for 10 s.
// A minion standing, no summon skill, no mana, no hostiles and town fire nothing. Both heroes (the rows read facts).
func TestInvariantSummonMissing(t *testing.T) {
	for _, h := range invHeroes {
		fight := func(f *invFacts, _ int) { f.summonWatch, f.minions, f.hostiles = true, 0, 3 }
		if got := runInv(&invMon{}, h.facts(t0), 20, fight); got["summon-missing"] == 0 {
			t.Errorf("%s: summon-missing did not fire: %v", h.name, got)
		}
		for name, edit := range map[string]func(*invFacts, int){
			"minion up":   func(f *invFacts, _ int) { f.summonWatch, f.minions, f.hostiles = true, 2, 3 },
			"no skill":    func(f *invFacts, _ int) { f.summonWatch, f.minions, f.hostiles = false, 0, 3 },
			"no hostiles": func(f *invFacts, _ int) { f.summonWatch, f.minions, f.hostiles = true, 0, 0 },
			"in town":     func(f *invFacts, _ int) { f.summonWatch, f.minions, f.hostiles, f.inTown = true, 0, 3, true },
		} {
			if got := runInv(&invMon{}, h.facts(t0), 60, edit); got["summon-missing"] != 0 {
				t.Errorf("%s/%s: fired %v", h.name, name, got)
			}
		}
	}
}

// summonWatch reads the learned skills through the data column, so a Necromancer (Raise Skeleton) and a Druid (Raven) qualify
// alike and a Sorceress does not; mana below the cost and an unknown count switch the watch off.
func TestSummonWatchIsData(t *testing.T) {
	skills := map[int]*data.Skill{
		70:  {ID: 70, Key: "Raise Skeleton", Summon: "skeleton", Mana: 6, ManaShift: 8},
		221: {ID: 221, Key: "Raven", Summon: "raven", Mana: 20, ManaShift: 8},
		36:  {ID: 36, Key: "Fire Bolt", Mana: 3},
		99:  {ID: 99, Key: "Bone Mastery", Summon: "x", Passive: true},
	}
	by := func(id int) *data.Skill { return skills[id] }
	for _, c := range []struct {
		name  string
		skill int
		mana  int
		known bool
		want  bool
	}{
		{"necromancer", 70, 30, true, true}, {"druid", 221, 30, true, true},
		{"sorceress", 36, 30, true, false}, {"passive", 99, 30, true, false},
		{"no mana", 70, 1, true, false}, {"count unknown", 70, 30, false, false},
	} {
		p := &d2.Player{Mana: c.mana, PetsKnown: c.known, Pets: 0, Skills: []d2.Skill{{ID: c.skill, Level: 1}}}
		if got, _ := summonWatch(p, by); got != c.want {
			t.Errorf("%s: watch=%v want %v", c.name, got, c.want)
		}
	}
}

// Questy 2026-11-26 (deploy 83): the hero walked between the camp and a dry Blood Moor for 28 minutes, xp, kills and gold frozen;
// the area changes reset mode-no-exit. no-earn (soft) fires after five minutes without a change of xp, kills or gold, whatever the
// area does; earning, a pause or a parked hero keep it quiet. Two heroes.
func TestNoEarnIgnoresAreaChanges(t *testing.T) {
	for _, h := range invHeroes {
		for _, c := range []struct {
			name  string
			n     int
			edit  func(f *invFacts, i int)
			fires bool
		}{
			{"walking between two areas, nothing earned", 400, func(f *invFacts, i int) { f.area = 1 + i%2; f.xp, f.kills, f.gold = 1000, 10, 19 }, true},
			{"earning gold", 400, func(f *invFacts, i int) { f.area = 1 + i%2; f.gold = 19 + i/30 }, false},
			{"parked on purpose", 400, func(f *invFacts, i int) { f.parked = true; f.xp, f.kills, f.gold = 1000, 10, 19 }, false},
			{"under the five minutes", 250, func(f *invFacts, i int) { f.xp, f.kills, f.gold = 1000, 10, 19 }, false},
		} {
			m := &invMon{}
			got := runInv(m, h.facts(t0), c.n, c.edit)
			if (got["no-earn"] > 0) != c.fires {
				t.Errorf("%s/%s: no-earn fired %d, want fires=%v", h.name, c.name, got["no-earn"], c.fires)
			}
		}
	}
}

// Review 8 B2: a fighter without a combat profile is a counted invariant.
func TestInvariantNoCombatProfile(t *testing.T) {
	if r := invRowOf("no-combat-profile"); !r.Hard || r.GapSec == 0 { // review C B1: hard, the deploy and flip watches count it
		t.Fatalf("no-combat-profile is a hard, rate limited row: %+v", r)
	}
	m := &invMon{lastLog: map[string]time.Time{}, total: map[string]int{}}
	m.noteNoProfile("no combat profile for class Paladin")
	m.mu.Lock()
	n := len(m.pending)
	m.mu.Unlock()
	if n != 1 || m.pending[0].Name != "no-combat-profile" {
		t.Fatalf("pending %v", m.pending)
	}
}

// TASK-1139: skills.txt marks Sword, Axe and Mace Mastery `aura` AND `passive`, so a Barbarian who learned one was
// watched for an active aura he can never have (314 aura-off lines in one lab levelling run). Only a toggled aura counts;
// the rows mirror the extracted table, the rule reads flags, never a class.
func TestAuraWatchOnlyToggledAuras(t *testing.T) {
	tbl := map[int]*data.Skill{
		1: {ID: 1, Key: "weapon mastery", Class: "bar", Aura: true, Passive: true},
		2: {ID: 2, Key: "plain attack", Class: "bar"},
		3: {ID: 3, Key: "warcry", Class: "bar"},
		4: {ID: 4, Key: "toggled aura", Class: "pal", Aura: true},
		5: {ID: 5, Key: "plain passive", Class: "ama", Passive: true},
	}
	byID := func(id int) *data.Skill { return tbl[id] }
	for _, c := range []struct {
		name   string
		skills []d2.Skill
		want   bool
	}{
		{"barbarian with a mastery, an attack and a warcry", []d2.Skill{{ID: 1, Level: 3}, {ID: 2, Level: 1}, {ID: 3, Level: 1}}, false},
		{"paladin with an aura", []d2.Skill{{ID: 4, Level: 1}}, true},
		{"paladin whose aura has no point yet", []d2.Skill{{ID: 4, Level: 0}}, false},
		{"amazon with a passive", []d2.Skill{{ID: 5, Level: 2}}, false},
		{"skill missing from the table", []d2.Skill{{ID: 99, Level: 1}}, false},
	} {
		if got := learnedToggledAura(c.skills, byID); got != c.want {
			t.Errorf("%s: watch=%v, want %v", c.name, got, c.want)
		}
	}
}

// The kit is judged at the departure edge: potions drunk after the hero left town must not fire field-entry-no-kit.
func TestInvariantFieldEntryKitAtDeparture(t *testing.T) {
	for _, h := range invHeroes {
		m := &invMon{}
		f := h.facts(t0)
		f.inTown, f.kitKnown, f.kitMissing = true, true, nil // full kit while in town
		runInv(m, f, 3, nil)
		f.inTown, f.kitKnown, f.kitMissing = false, true, h.kitMissing // late first field tick sees a drained belt
		f.now = f.now.Add(10 * time.Second)
		for _, x := range m.tick(f) {
			if x.Name == "field-entry-no-kit" {
				t.Errorf("%s: fired on a kit read after departure", h.name)
			}
		}
		// and a kit that was short in town still fires
		m = &invMon{}
		f.inTown, f.kitKnown, f.kitMissing = true, true, h.kitMissing
		runInv(m, f, 3, nil)
		f.inTown, f.kitKnown, f.kitMissing = false, true, nil
		fired := false
		for _, x := range m.tick(f) {
			fired = fired || x.Name == "field-entry-no-kit"
		}
		if !fired {
			t.Errorf("%s: short kit at departure did not fire", h.name)
		}
	}
}

func TestInvariantTownThrashGap(t *testing.T) {
	m := &invMon{}
	f := invHeroes[1].facts(t0)
	got := runInv(m, f, 120*60, func(f *invFacts, i int) { f.inTown = i%120 < 60 })
	if n := got["town-thrash"]; n < 1 || n > 13 { // 7200 s over a 600 s gap
		t.Fatalf("town-thrash lines = %d, want 1..13", n)
	}
}

// A hurt hero with nothing near (idle, walking, regenerating) is not a drink bug; a fight still is.
func TestInvariantPotionNotDrunkNeedsHostiles(t *testing.T) {
	for _, h := range invHeroes {
		low := h.drinkPct - 1
		idle := func(f *invFacts, _ int) { f.lifePct, f.life, f.hostiles = low, h.maxLife*low/100, 0 }
		if got := runInv(&invMon{}, h.facts(t0), 90, idle); got["potion-not-drunk"] != 0 {
			t.Errorf("%s: idle hurt hero with nothing near fired %v", h.name, got)
		}
		fight := func(f *invFacts, _ int) { f.lifePct, f.life, f.hostiles = low, h.maxLife*low/100, 3 }
		if got := runInv(&invMon{}, h.facts(t0), 20, fight); got["potion-not-drunk"] == 0 {
			t.Errorf("%s: fight with no drink did not fire", h.name)
		}
		gone := func(f *invFacts, i int) {
			fight(f, i)
			if i >= 3 {
				f.hostiles = 0
			}
		}
		if got := runInv(&invMon{}, h.facts(t0), 30, gone); got["potion-not-drunk"] != 0 {
			t.Errorf("%s: hostiles gone at 3 s still fired %v", h.name, got)
		}
	}
}

// BUILDDRIFT: the drift check runs once per level-up or spend (the key) and a divergence is a hard build-drift hit;
// a hero whose points match its table (held points included) gives none.
func TestInvariantBuildDrift(t *testing.T) {
	if r := invRowOf("build-drift"); !r.Hard || r.GapSec == 0 {
		t.Fatalf("build-drift is a hard, rate limited row: %+v", r)
	}
	m := &invMon{lastLog: map[string]time.Time{}, total: map[string]int{}}
	calls := 0
	drift := func(out string) func() string { return func() string { calls++; return out } }
	m.checkDrift("12/1/0", drift("")) // a held point: no drift
	m.checkDrift("12/1/0", drift("x"))
	if calls != 1 || len(m.pending) != 0 {
		t.Fatalf("same key checked again or a clean hero flagged: calls %d pending %v", calls, m.pending)
	}
	m.checkDrift("12/0/0", drift("table t: skills off the first 12 table points: Telekinesis 1 (table 0)"))
	if calls != 2 || len(m.pending) != 1 || m.pending[0].Name != "build-drift" {
		t.Fatalf("drift not recorded: calls %d pending %v", calls, m.pending)
	}
}

// Life 0 right after a death is the respawn in town; it is tolerated for lifeZeroRespawnGrace, a hero stuck at 0
// beyond that and a hero that never died are still flagged.
func TestInvariantLifeZeroRespawn(t *testing.T) {
	zero := func(f *invFacts) { f.life, f.lifePct, f.inTown = 0, 0, true }
	grace := int(lifeZeroRespawnGrace / time.Second)
	for _, h := range invHeroes {
		// died, then reads life 0 alive for less than the grace window
		m := &invMon{}
		f := h.facts(t0)
		f.dead, f.inTown = true, true
		runInv(m, f, 5, nil)
		f.dead = false
		zero(&f)
		f.now = f.now.Add(5 * time.Second)
		if got := runInv(m, f, grace-1, nil); got["life-zero-alive"] != 0 {
			t.Errorf("%s: respawn window flagged %v", h.name, got)
		}
		// stuck at 0 well past the window
		if got := runInv(m, f, grace+30, nil); got["life-zero-alive"] == 0 {
			t.Errorf("%s: stuck at 0 beyond the limit not flagged", h.name)
		}
		// never died
		f = h.facts(t0)
		zero(&f)
		if got := runInv(&invMon{}, f, 10, nil); got["life-zero-alive"] == 0 {
			t.Errorf("%s: never-died hero at life 0 not flagged", h.name)
		}
	}
}

// A game re-entry (a tick gap, then life 0 for a few seconds while the stats load) is not a stuck hero; the same
// reading mid-game with ticks every second still is.
func TestInvariantLifeZeroReentry(t *testing.T) {
	for _, h := range invHeroes {
		m := &invMon{}
		f := h.facts(t0)
		runInv(m, f, 10, nil)
		f.now = f.now.Add(20 * time.Second) // 10 s of ticks, then 10 s out of the game
		f.life, f.lifePct, f.inTown = 0, 0, true
		if got := runInv(m, f, 4, nil); got["life-zero-alive"] != 0 {
			t.Errorf("%s: re-entry flagged %v", h.name, got)
		}
		// still zero long after the re-entry grace: flagged
		if got := runInv(m, f, int(lifeZeroRespawnGrace/time.Second)+10, nil); got["life-zero-alive"] == 0 {
			t.Errorf("%s: stuck at 0 after a re-entry not flagged", h.name)
		}
		// mid-game, steady ticks, no death
		m = &invMon{}
		f = h.facts(t0)
		if got := runInv(m, f, 10, func(f *invFacts, i int) {
			if i >= 5 {
				f.life, f.lifePct, f.inTown = 0, 0, true
			}
		}); got["life-zero-alive"] == 0 {
			t.Errorf("%s: mid-game life 0 not flagged", h.name)
		}
	}
}

// Card stallinv: the three stall rows, on the virtual clock the facts carry.
func TestInvariantDeadNoRespawn(t *testing.T) {
	for _, h := range invHeroes {
		f := h.facts(t0)
		f.dead, f.life, f.lifePct = true, 0, 0
		if got := runInv(&invMon{}, f, 59, nil); got["dead-no-respawn"] != 0 {
			t.Fatalf("%s: fired before 60 s: %v", h.name, got)
		}
		if got := runInv(&invMon{}, f, 70, nil); got["dead-no-respawn"] != 1 {
			t.Fatalf("%s: dead 70 s with no Esc: %v", h.name, got)
		}
		// the overlay was continued after the death: the recovery is acting, nothing fires
		if got := runInv(&invMon{}, f, 120, func(f *invFacts, _ int) { f.respawnAt = f.now }); got["dead-no-respawn"] != 0 {
			t.Fatalf("%s: Esc pressed but fired: %v", h.name, got)
		}
		// an Esc of an older death does not count for this one
		f.respawnAt = t0.Add(-time.Hour)
		if got := runInv(&invMon{}, f, 70, nil); got["dead-no-respawn"] != 1 {
			t.Fatalf("%s: stale Esc: %v", h.name, got)
		}
	}
}

func TestInvariantVerdictNoAction(t *testing.T) {
	for _, h := range invHeroes {
		f := h.facts(t0)
		m := &invMon{}
		got := runInv(m, f, 10, func(f *invFacts, i int) { f.verdictAt = t0.Add(time.Duration(i/2+1) * time.Second) }) // a new verdict every 2 s, none sent
		if got["verdict-no-action"] != 1 {
			t.Fatalf("%s: 5 verdicts, nothing sent: %v", h.name, got)
		}
		// each verdict answered by a send: never three in a row
		m = &invMon{}
		got = runInv(m, f, 20, func(f *invFacts, i int) { f.verdictAt, f.sent = t0.Add(time.Duration(i+1)*time.Second), i/2 })
		if got["verdict-no-action"] != 0 {
			t.Fatalf("%s: verdicts with sends fired: %v", h.name, got)
		}
		// one long-open verdict is one verdict
		if got = runInv(&invMon{}, f, 60, func(f *invFacts, _ int) { f.verdictAt = t0 }); got["verdict-no-action"] != 0 {
			t.Fatalf("%s: one verdict: %v", h.name, got)
		}
	}
}

func TestInvariantNoStateRead(t *testing.T) {
	for _, h := range invHeroes {
		m := &invMon{}
		f := h.facts(t0)
		m.tick(f)
		f.now = f.now.Add(31 * time.Second)
		if hits := m.tick(f); len(hits) != 1 || hits[0].Name != "no-state-read" {
			t.Fatalf("%s: 31 s gap in the field: %v", h.name, hits)
		}
		// a gap that starts in town is a chore wait, not a stall
		m = &invMon{}
		f.inTown = true
		m.tick(f)
		f.now = f.now.Add(10 * time.Minute)
		f.xp++ // the earn rows stay out of this case
		if hits := m.tick(f); len(hits) != 0 {
			t.Fatalf("%s: town gap: %v", h.name, hits)
		}
		// 30 s exactly is allowed
		m = &invMon{}
		f.inTown = false
		m.tick(f)
		f.now = f.now.Add(30 * time.Second)
		if hits := m.tick(f); len(hits) != 0 {
			t.Fatalf("%s: 30 s gap: %v", h.name, hits)
		}
	}
}

// rn6181 is the recorded stall window of run RN6181 (2026-12-20, 16:10:28 to 16:12:00 wall, journal vtMs 116250880 to
// 124016760 = 129 virtual minutes): the hero stood in Black Marsh among 12 hostiles on "Going to town (crowd abandon)",
// no tick for 90 wall seconds, then the next tick found it dead. One row per tick: vtMs, life, hostiles, dead.
const rn6181 = `116250880 90 12 0
116251130 85 12 0
116251380 84 12 0
124016760 0 12 1`

func TestInvariantReplayRN6181(t *testing.T) {
	m := &invMon{}
	hits := map[string]int{}
	for _, ln := range strings.Split(rn6181, "\n") {
		var vt int64
		var life, host, dead int
		if _, err := fmt.Sscan(ln, &vt, &life, &host, &dead); err != nil {
			t.Fatal(err)
		}
		f := invHeroes[0].facts(time.UnixMilli(vt).UTC())
		f.area, f.life, f.maxLife, f.lifePct = 6, life, 127, life*100/127
		f.hostiles, f.dead, f.step = host, dead == 1, "Going to town (crowd abandon)"
		for _, h := range m.tick(f) {
			hits[h.Name]++
		}
	}
	if hits["no-state-read"] != 1 {
		t.Fatalf("the 129 minute gap did not fire no-state-read: %v", hits)
	}
	cs := map[string]int{}
	for _, c := range m.Counters() {
		cs[c.Name] = c.Count
	}
	if cs["no-state-read"] != 1 {
		t.Fatalf("the panel counter (Counters) misses the hit: %v", cs)
	}
}

// invTick writes the journal stall event with the step name and the virtual time.
func TestInvTickWritesStallEvent(t *testing.T) {
	g := newRig(t)
	buf := &lockedBuf{}
	g.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	g.r.mu.Lock()
	g.r.activity = "Going to town (crowd abandon)"
	g.r.mu.Unlock()
	snap := &d2.Snapshot{Player: &d2.Player{Area: 3, Life: 50, MaxLife: 100, Level: 5, Mode: 1}}
	g.r.invTick(snap, control{})
	g.clock.Sleep(40 * time.Second)
	g.r.invTick(snap, control{})
	out := buf.String()
	if !strings.Contains(out, "ev=stall") || !strings.Contains(out, "cause=no-state-read") || !strings.Contains(out, "step=\"Going to town (crowd abandon)\"") || !strings.Contains(out, "vtMs=") {
		t.Fatalf("no stall journal event: %q", out)
	}
	if g.r.InvariantHits()["no-state-read"] != 1 {
		t.Fatalf("%v", g.r.InvariantHits())
	}
}

// card invclock (SXPC6683, 2026-12-25): the virtual clock moved 33383 s while one input call blocked across a death and a
// fresh-game relaunch; the first tick afterwards fired mode-no-exit for=33383s. A clock step is no progress signal; real
// consecutive ticks still accumulate.
func TestInvariantClockStepIsNotAStall(t *testing.T) {
	if invStepGap != invRowOf("no-state-read").dur() {
		t.Fatalf("invStepGap %v differs from the no-state-read row %v", invStepGap, invRowOf("no-state-read").dur())
	}
	for _, h := range invHeroes {
		for _, c := range []struct {
			state, step string
			inTown      bool
		}{
			{string(StateResupplying), "Going to town (crowd abandon)", false},
			{string(StateClearing), "Quest: fighting (Level up to 13)", false},
		} {
			setup := func() (*invMon, invFacts) {
				m := &invMon{}
				f := h.facts(t0)
				f.state, f.step, f.inTown = c.state, c.step, c.inTown
				runInv(m, f, 20, nil)
				f.now = f.now.Add(20 * time.Second)
				return m, f
			}
			m, f := setup()
			f.now = f.now.Add(33383 * time.Second) // the jump, then a fresh game (area back to town, same state and step)
			f.area = 1
			got := map[string]int{}
			for _, x := range m.tick(f) {
				got[x.Name]++
			}
			for _, name := range []string{"mode-no-exit", "xp-frozen", "no-earn"} {
				if got[name] != 0 {
					t.Errorf("%s/%s: %s fired after a clock step: %v", h.name, c.state, name, got)
				}
			}
			if got["no-state-read"] != 1 {
				t.Errorf("%s/%s: no-state-read must still report the gap: %v", h.name, c.state, got)
			}
			// after the step the timers run again: 1300 s of ordinary ticks is a real stall
			real := runInv(m, f, 1300, nil)
			if real["mode-no-exit"] == 0 {
				t.Errorf("%s/%s: a real stall of 1300 ticks after the step did not hit: %v", h.name, c.state, real)
			}
		}
	}
	// without any step, 1200+ s of consecutive ticks hits in both states
	for _, st := range []string{string(StateResupplying), string(StateClearing)} {
		m := &invMon{}
		f := invHeroes[0].facts(t0)
		f.state, f.step = st, "stuck"
		if got := runInv(m, f, 1300, nil); got["mode-no-exit"] == 0 {
			t.Errorf("%s: real stall did not hit: %v", st, got)
		}
	}
}

// call-stall (card invwatch): a long virtual gap in the field is one Hard hit although the since-timers restart across it.
func TestInvariantCallStall(t *testing.T) {
	if !invRowOf("call-stall").Hard {
		t.Fatal("call-stall must be Hard")
	}
	for _, h := range invHeroes {
		for _, c := range []struct {
			name   string
			gap    time.Duration
			inTown bool
			want   int
		}{
			{"33383s field", 33383 * time.Second, false, 1},
			{"601s field", 601 * time.Second, false, 1},
			{"100s field", 100 * time.Second, false, 0},
			{"300s town", 300 * time.Second, true, 0},
			{"33383s town", 33383 * time.Second, true, 0},
		} {
			for _, state := range []string{string(StateResupplying), string(StateClearing)} {
				m := &invMon{}
				f := h.facts(t0)
				f.state, f.step, f.inTown = state, "stuck", c.inTown
				runInv(m, f, 20, nil)
				f.now = f.now.Add(20*time.Second + c.gap)
				got := map[string]int{}
				for _, x := range m.tick(f) {
					got[x.Name]++
				}
				if got["call-stall"] != c.want {
					t.Errorf("%s/%s/%s: call-stall=%d want %d: %v", h.name, state, c.name, got["call-stall"], c.want, got)
				}
				for _, name := range []string{"mode-no-exit", "xp-frozen", "no-earn"} {
					if got[name] != 0 {
						t.Errorf("%s/%s/%s: %s fired: %v", h.name, state, c.name, name, got)
					}
				}
				if c.want == 1 {
					if again := runInv(m, f, 5, nil); again["call-stall"] != 0 {
						t.Errorf("%s/%s/%s: fired again: %v", h.name, state, c.name, again)
					}
				}
			}
		}
	}
}
