package combat

import (
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// The cast expectation recorder (card dlv-expect, combat plan section 3.4; reduced to diagnostics by card breakerdrop,
// user decision 2026-11-29): every paid cast records what should be observable (the mana pool drops by the cost) and
// by when; later ticks settle it from fresh snapshots. It never changes a decision: there is no demotion and no skill
// is skipped because of failed casts. A skill is proven per class and build (proven.json) or blocked in the
// capability table instead (docs/loadout.md, "Blocked skills").
//
// A cast is met when the pool drops by the cost, or by any amount at all by the end of the window: regeneration runs
// at the same time (about 2 mana per window on a pool of 300, V: the castnoeffect run, docs/probes/cast-noeffect-2026-12-01.md),
// so a cheap skill on a big pool never shows its full cost (Frenzy costs 2, Shout 6). A failure is classified so the
// log is readable: a cast sent short of mana, during the skill's own delay, without a clear line, cut by a hit or
// hidden by a pool refill says nothing about the skill (not a defect); only no_effect (none of these, the pool did
// not drop at all) may point at a broken skill.
const (
	expectNoMana   = "no_mana"
	expectCooldown = "cooldown"
	expectLOS      = "los"
	expectCut      = "cut"
	expectNoEffect = "no_effect"
	expectRefill   = "refill" // the pool jumped up (potion, setup refill): a drop cannot be told apart, not a defect

	// expectRefillJump is the rise in the pool, in mana, that regeneration alone does not make in one cast window.
	expectRefillJump = 20

	// expectLogEvery limits the failure line to one per (skill, reason) in this window; the line carries the count.
	expectLogEvery = 30 * time.Second
)

type expectKey struct{ skill, reason string }

// expectation is one pending cast. cause is the non-defect reason known when it was sent ("" when none).
type expectation struct {
	skill    string
	cause    string
	mana     int
	cost     int
	low      int // lowest mana pool seen since the cast
	high     int // highest mana pool seen since the cast
	deadline time.Time
}

// ExpectCounters are the telemetry counters of one skill.
type ExpectCounters struct{ OK, NoMana, Cooldown, LOS, Cut, NoEffect, Refill int }

type expectLedger struct {
	pending  []expectation
	counters map[string]*ExpectCounters
	logged   map[expectKey]time.Time // last failure line per (skill, reason)
	quiet    map[expectKey]int       // failures not logged since
}

func (l *expectLedger) counter(skill string) *ExpectCounters {
	if l.counters == nil {
		l.counters = map[string]*ExpectCounters{}
	}
	c := l.counters[skill]
	if c == nil {
		c = &ExpectCounters{}
		l.counters[skill] = c
	}
	return c
}

// ExpectCounters returns a copy of the per-skill counters (telemetry, tests).
func (f *Fighter) ExpectCounters() map[string]ExpectCounters {
	out := make(map[string]ExpectCounters, len(f.expect.counters))
	for n, c := range f.expect.counters {
		out[n] = *c
	}
	return out
}

// expectCause is what is already known before a cast is sent that would make it fail for a reason other than the
// skill: short of mana, inside the skill's own delay, or no clear line to a ranged target.
func (f *Fighter) expectCause(p *d2.Player, sp SkillSpec, at input.Point) string {
	switch {
	case sp.Cost <= 0:
		return "" // nothing is recorded for it
	case p.Mana < sp.Cost:
		return expectNoMana
	case !f.skillReady(sp):
		return expectCooldown
	case (sp.Kind == KindBolt || sp.Kind == KindGround) && !f.los(input.Point{X: p.X, Y: p.Y}, at):
		return expectLOS
	}
	return ""
}

// expectRecord notes the expectation of a cast just sent. A skill that costs nothing has nothing to observe by mana.
func (f *Fighter) expectRecord(p *d2.Player, sp SkillSpec, cause string) {
	if f == nil || f.e == nil || sp.Cost <= 0 {
		return
	}
	f.expect.pending = append(f.expect.pending, expectation{
		skill: sp.Name, cause: cause, mana: p.Mana, cost: sp.Cost, low: p.Mana, high: p.Mana, deadline: f.now().Add(f.castWindow(sp.Name)),
	})
}

// expectTick settles the pending expectations against the fresh player; the fight loop calls it once per tick.
func (f *Fighter) expectTick(p *d2.Player) {
	if len(f.expect.pending) == 0 {
		return
	}
	now := f.now()
	keep := f.expect.pending[:0]
	for _, e := range f.expect.pending {
		e.low, e.high = min(e.low, p.Mana), max(e.high, p.Mana)
		switch {
		case e.mana-p.Mana >= e.cost:
			f.expectSettle(e, "", p)
		case p.Mode == modeGetHit:
			f.expectSettle(e, expectCut, p)
		case now.Before(e.deadline):
			keep = append(keep, e)
		case e.cause != "":
			f.expectSettle(e, e.cause, p)
		case e.mana > e.low:
			f.expectSettle(e, "", p) // charged, but regeneration ate part of it
		case e.high-e.mana >= expectRefillJump:
			f.expectSettle(e, expectRefill, p)
		default:
			f.expectSettle(e, expectNoEffect, p)
		}
	}
	f.expect.pending = keep
}

// expectSettle counts one settled cast; reason "" is met. A failure logs at most once per (skill, reason) per
// expectLogEvery, with the failures folded since.
func (f *Fighter) expectSettle(e expectation, reason string, p *d2.Player) {
	skill, l := e.skill, &f.expect
	c := l.counter(skill)
	switch reason {
	case "":
		c.OK++
		return
	case expectNoMana:
		c.NoMana++
	case expectCooldown:
		c.Cooldown++
	case expectLOS:
		c.LOS++
	case expectCut:
		c.Cut++
	case expectRefill:
		c.Refill++
	default:
		c.NoEffect++
	}
	if l.logged == nil {
		l.logged, l.quiet = map[expectKey]time.Time{}, map[expectKey]int{}
	}
	k, now := expectKey{skill, reason}, f.now()
	if last, ok := l.logged[k]; ok && now.Sub(last) < expectLogEvery {
		l.quiet[k]++
		return
	}
	l.logged[k] = now
	f.log().Info("cast expect failed", "skill", skill, "reason", reason, "defect", reason == expectNoEffect,
		"folded", l.quiet[k], "ok", c.OK,
		"cost", e.cost, "mana_cast", e.mana, "mana_low", e.low, "mana_now", p.Mana, "mode", p.Mode)
	l.quiet[k] = 0
}
