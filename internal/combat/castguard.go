package combat

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

// eliteDmgMult scales the damage of a unique, champion or minion: extra strong and the other damage affixes are not
// read per monster, so the base row is tripled (U, deliberately high: it can only make the guard block more).
const eliteDmgMult = 3

// MonsterDps is the damage per second one monster deals when every swing lands (hit chance 1, no block, no
// resistance: an upper bound, U), from the monstats columns of the character's difficulty: the strongest of attack 1,
// attack 2, special 1 and the elemental slots, divided by the attack interval hitSec. ok is false when the row is
// unknown or carries no damage column, so the caller falls back to the count rule instead of reading zero as safe.
func MonsterDps(m *data.Monster, d d2.Difficulty, hitSec float64, elite bool) (dps float64, ok bool) {
	if m == nil || d < 0 || int(d) > 2 || hitSec <= 0 {
		return 0, false
	}
	hit := max(m.A1Max[d], m.A2Max[d], m.S1Max[d])
	for _, e := range m.Elem {
		hit = max(hit, e.Max)
	}
	if hit <= 0 {
		return 0, false
	}
	dps = float64(hit) / hitSec
	if elite {
		dps *= eliteDmgMult
	}
	return dps, true
}

// MonsterDpsPct is MonsterDps with the damage columns read as the game reads them: percentages of the monlvl DM row
// (data.MonsterHit) at the row's own level of the difficulty (U for Nightmare and Hell, where the area level applies
// to a ratio row, docs/research/monster-stats-trace.md D1). ok is false for an unknown row, difficulty or table, so the
// caller falls back to the count rule; there is no flat fallback.
func MonsterDpsPct(db *data.DB, m *data.Monster, d d2.Difficulty, hitSec float64, elite bool) (dps float64, ok bool) {
	if m == nil || d < 0 || int(d) > 2 || hitSec <= 0 {
		return 0, false
	}
	h, err := db.MonsterHit(m, data.Difficulty(d), m.Level[d])
	if err != nil || h.Peak() <= 0 {
		return 0, false
	}
	dps = float64(h.Peak()) / hitSec
	if elite {
		dps *= eliteDmgMult
	}
	return dps, true
}

// castGuard builds the portal exposure test of the current hostiles: the knobs and the summed damage of those in
// melee reach. A cast is a scroll or tome read: its time is the bot.portalCastMs knob (the Skills.txt frames of the
// scroll/tome row are not parsed by internal/data; R3 measures it), plus the walk into the portal.
func castGuard(db *data.DB, bt env.BotTuning, ct env.CombatTuning, p *d2.Player, hs []Target) resource.CastGuard {
	switch bt.CastGuardMode {
	case 1:
		return resource.CastGuard{} // the count rule only (Mode 0)
	case 2:
		return resource.CastGuard{Never: true}
	}
	if guardOneOn(bt, ct) {
		return castGuardOne(bt, ct, p, hs)
	}
	g := resource.CastGuard{
		Mode:        1, // expected damage (bot.portalGuard graduated); a missing term falls back to the count rule
		ExposureSec: float64(bt.PortalCastMs+bt.PortalWalkMs) / 1000,
		LifeFrac:    float64(bt.PortalLifePct) / 100,
		DmgKnown:    true,
	}
	if p == nil {
		return g
	}
	for _, h := range hs {
		if h.Dist > float64(ct.CrowdAdjacent) {
			continue
		}
		var dps float64
		var ok bool
		if bt.MonDmgPct == 1 {
			dps, ok = MonsterDpsPct(db, h.Mon, p.Difficulty, float64(bt.PortalHitMs)/1000, h.Elite || h.Boss)
		} else {
			dps, ok = MonsterDps(h.Mon, p.Difficulty, float64(bt.PortalHitMs)/1000, h.Elite || h.Boss)
		}
		if !ok {
			g.DmgKnown = false
			return g
		}
		g.Incoming += dps
	}
	return g
}

// guardOneExposureSec is the exposure the guardone guard tests against: the measured decision-to-zone time of 716 completed
// portal trips, p75 3.52 s (median 2.60 s; V, offline replay of the night logs, docs/probes/safereplay-2026-12-18.md Table 2).
// The old guard used bot.portalCastMs + bot.portalWalkMs, 6 s (U, never measured). p75 keeps the test on the careful side.
// It is a measurement of the cast and the walk, not of a build; a Teleport build that walks differently gets its own row
// when the profile safety block carries the field (card leavetime).
const guardOneExposureSec = 3.5

// guardOneOn is the seam of card guardone (TASK-75087): whether the one-estimator guard replaces the old one. It is OFF
// here because turning it on needs a knob row (combat.guardOne, default 1, a kill switch) and an update of the tests that
// pin the old guard (castguard_test.go, evidence_test.go, fixcrowd_test.go), none of them in the card's owns; the patch is
// in the card report. The case for ON: the replay showed the old guard predicting a median 5426 points over 6 s against
// 2.3 observed (ratio about 600), so it refuses by construction and is not a safety (docs/probes/safereplay-2026-12-18.md).
// The knob replaces this function with a read of its value; the tests set it.
var guardOneOn = func(bt env.BotTuning, ct env.CombatTuning) bool { return false }

// castGuardOne is the guard of card guardone: ONE estimator and ONE reach for every portal path.
//   - Estimator: DangerScore (HitDamage: the monstats columns as percent of the monlvl DM row, the mean hit, elementals
//     through the hero's resists, the area monster level, a hit chance, a walk-in time), with the danger knobs, over the
//     measured exposure (cast plus walk, guardOneExposureSec) in place of the danger horizon and with no chicken-line headroom. The old MonsterDps
//     read peak points and every swing landing.
//   - Reach: the danger parameters' own (combat.dangerMeleeReach, combat.dangerRangedReach for a shooter). The old
//     "adjacent" was combat.crowdAdjacent, the radius of the crowd itself, so a crowd always had its whole self adjacent.
//
// A missing damage term (no table, an unknown row) leaves DmgKnown false: the count rule on Reached decides, never zero.
func castGuardOne(bt env.BotTuning, ct env.CombatTuning, p *d2.Player, hs []Target) resource.CastGuard {
	g := resource.CastGuard{
		Mode:        1,
		ExposureSec: guardOneExposureSec,
		LifeFrac:    float64(bt.PortalLifePct) / 100,
		DmgKnown:    true,
		One:         true,
		ReachSet:    true,
	}
	if p == nil {
		return g
	}
	pr := DangerParamsOf(ct)
	for _, h := range hs {
		reach := pr.MeleeReach
		if h.Mon != nil && h.Mon.Shooter() {
			reach = pr.RangedReach
		}
		if h.Dist <= reach {
			g.Reached++
		}
	}
	pr.HorizonSec = g.ExposureSec
	d := DangerScore(p, hs, 0, dangerTables, pr)
	g.DmgKnown = d.Known
	if d.Known && g.ExposureSec > 0 {
		g.Incoming = d.Damage / g.ExposureSec
	}
	return g
}

// castWaived is the ONE waiver of the guard, for every portal path: a softcore hero at or below its chicken line casts
// anyway (owner 2026-12-14, death is inevitable: nothing is left that would save it, and a refused cast there only
// returns the fight to the chicken loop). Above the line, and for a hardcore hero at any life, an exposed cast is refused.
func castWaived(softcore bool, life, max, chickenPct int) bool {
	return softcore && pct(life, max) <= chickenPct
}

// exposedCast reports that the guardone guard refuses the cast now and the waiver does not apply (false whenever the
// guard is the old one, so a caller that asks it changes nothing with the knob off).
func (in SafetyInput) exposedCast() bool {
	b, _ := in.castBlocked()
	return in.CastGuard.One && b && !castWaived(in.Softcore, in.Life, in.Max, in.chickenLine())
}

// CastExposed is exposedCast for a caller outside the fight loop (the potion burst rule of internal/bot): the guard of
// the fighter's own tuning against the hostiles of snap, with the reason. False with the knob off.
func (f *Fighter) CastExposed(snap *d2.Snapshot) (bool, string) {
	if snap == nil || snap.Player == nil || !guardOneOn(f.e.Tune.Bot, f.tune()) {
		return false, ""
	}
	p, t := snap.Player, f.tune()
	g := castGuard(f.e.Data, f.e.Tune.Bot, t, p, Hostiles(snap, f.hostileCtx(p)))
	b, why := g.Blocked(0, p.Life)
	if !b {
		return false, ""
	}
	line := t.ChickenPct
	if p.Difficulty == d2.Hell {
		line = t.ChickenHellPct
	}
	if castWaived(!f.hardcore.Load(), p.Life, p.MaxLife, line) {
		return false, ""
	}
	return true, why
}
