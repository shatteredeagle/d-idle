package combat

import (
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Danger score (card dangerscore, docs/research/danger-score-2026-12-05.md). The idea, paraphrased from a public bot's
// damage model (GPL: ideas only): the question "drink, leave or fight" is a question about damage, not about counts.
// danger2s is the damage the hostiles near the hero can be expected to deal in the next DangerHorizon seconds; the
// score is that damage over the life the hero has above the chicken line. 1 or more: the next two seconds can take the
// hero to the line, so a potion is drunk if one is ready, else the hero leaves (portal, else a step away).
//
// Data, not code: every number comes from monstats, monlvl, levels and the hero's own resists. V (docs/probes/
// dangerscore-2026-12.md): the monstats damage columns are PERCENTAGES of the monlvl DM row (Andariel Normal A1 76..238
// percent of the level 12 row 8 = 6 to 19), not points; the older MonsterDps and ShooterPeak read them as points.

// DangerTables is the data the score needs besides the monster row. A nil member means unknown: the score then reports
// Known false and the old rules decide.
type DangerTables struct {
	// DmgPct is the monlvl DM percentage for a monster level at a difficulty.
	DmgPct func(d d2.Difficulty, mlvl int) (int, bool)
	// AreaMLvl is the monster level of an area at a difficulty (levels.txt); 0 or false: use the monster's own level.
	AreaMLvl func(area int, d d2.Difficulty) (int, bool)
}

// DangerParams are the knobs of the score (env.CombatTuning Danger* fields).
type DangerParams struct {
	HorizonSec float64 // damage window
	HitSec     float64 // one monster's time between two attacks (U: monstats has no attack frames; Andariel V about 1.5 to 2 s)
	// HitSecOf, when set, gives one monster's own interval (0 = use HitSec); nil keeps the flat HitSec for all.
	HitSecOf    func(*data.Monster) float64
	HitChance   float64 // chance an attack lands (U: the hero's defence is not read)
	EliteMult   float64 // damage of a unique, champion or minion over the base row (U)
	MeleeReach  float64 // subtiles a melee monster hits from
	RangedReach float64 // subtiles a shooter hits from
	RunsByAI    bool    // combat.runsByAI: a monster runs only when its AI can (RunsBy)
}

// Danger is the result of one evaluation.
type Danger struct {
	Known    bool    // every hostile that could hit within the horizon had a damage term
	Damage   float64 // expected damage over the horizon
	Headroom float64 // life above the chicken line
	Score    float64 // Damage / Headroom; 0 when not Known
	Hostiles int     // hostiles that contributed
}

// resKey maps a monstats El*Type word to the player resist it meets; "" is no resist (physical).
func elemResist(typ string, p *d2.Player) int {
	eff := func(v, bonus int) int { return d2.ResistTable.Effective(v, bonus, p.Difficulty) }
	switch strings.ToLower(typ) {
	case "fire":
		return eff(p.Resist.Fire, p.MaxResist.Fire)
	case "cold":
		return eff(p.Resist.Cold, p.MaxResist.Cold)
	case "ltng":
		return eff(p.Resist.Lightning, p.MaxResist.Lightning)
	case "pois":
		return eff(p.Resist.Poison, p.MaxResist.Poison)
	case "mag":
		return eff(p.Resist.Magic, 0)
	}
	return 0
}

// HitDamage is the mean damage of one landed attack of m at difficulty d and monster level mlvl against p: the strongest
// of attack 1, attack 2 and special 1 (mean of its range) scaled by the monlvl DM percentage, plus every elemental slot
// (chance x mean x the same scale) through the hero's resist. ok is false when a table is missing or the row carries
// no damage, so the caller never reads "unknown" as "harmless".
func HitDamage(m *data.Monster, d d2.Difficulty, mlvl int, p *d2.Player, tb DangerTables) (float64, bool) {
	if m == nil || p == nil || tb.DmgPct == nil || d < 0 || int(d) > 2 {
		return 0, false
	}
	dm, ok := tb.DmgPct(d, mlvl)
	if !ok || dm <= 0 {
		return 0, false
	}
	phys := 0.0
	for _, r := range [][2]int{{m.A1Min[d], m.A1Max[d]}, {m.A2Min[d], m.A2Max[d]}, {m.S1Min[d], m.S1Max[d]}} {
		phys = max(phys, float64(r[0]+r[1])/2)
	}
	scale := float64(dm) / 100
	total := phys * scale
	for _, e := range m.Elem {
		if e.Max <= 0 {
			continue
		}
		chance := float64(e.Pct) / 100
		if e.Pct <= 0 {
			chance = 1
		}
		res := float64(max(min(elemResist(e.Type, p), 100), -100)) / 100
		total += chance * float64(e.Min+e.Max) / 2 * scale * (1 - res)
	}
	if total <= 0 {
		return 0, false
	}
	return total, true
}

// monsterSpeed is the walking speed in subtiles per second from the monstats Velocity (U: the missile conversion of
// threat.go, vel x 0.046875 x 25, is borrowed; a runner uses its Run column).
func monsterSpeed(m *data.Monster, byAI bool) float64 {
	v := m.Velocity
	if RunsBy(m, byAI) && m.Run > v {
		v = m.Run
	}
	return float64(v) * subtilesPerVel * framesPerSec
}

// DangerScore sums the expected damage of the hostiles over the horizon. A hostile contributes the attacks that fit in
// the time left after it walks into reach, each a landed hit chance times HitDamage (times EliteMult for an elite). Life
// above chickenLife is the headroom. Known is false (the old rules decide) when a hostile that could reach the hero in
// the horizon has no damage term, or the headroom is gone.
func DangerScore(p *d2.Player, hs []Target, chickenLife int, tb DangerTables, pr DangerParams) Danger {
	var out Danger
	if p == nil || pr.HorizonSec <= 0 || pr.HitSec <= 0 {
		return out
	}
	out.Headroom = float64(p.Life - chickenLife)
	if out.Headroom <= 0 {
		return out
	}
	for _, h := range hs {
		reach := pr.MeleeReach
		if h.Mon != nil && h.Mon.Shooter() {
			reach = pr.RangedReach
		}
		walk := 0.0
		if h.Dist > reach {
			sp := 0.0
			if h.Mon != nil {
				sp = monsterSpeed(h.Mon, pr.RunsByAI)
			}
			if sp <= 0 {
				if h.Mon == nil {
					return Danger{} // an unknown class that may be near: no verdict
				}
				continue // cannot walk (a stander); out of reach stays out of reach
			}
			walk = (h.Dist - reach) / sp
		}
		window := pr.HorizonSec - walk
		if window <= 0 {
			continue
		}
		if h.Mon == nil {
			return Danger{}
		}
		mlvl := h.Mon.Level[p.Difficulty]
		if tb.AreaMLvl != nil {
			if a, ok := tb.AreaMLvl(p.Area, p.Difficulty); ok && a > 0 && !h.Boss {
				mlvl = a
			}
		}
		hit, ok := HitDamage(h.Mon, p.Difficulty, mlvl, p, tb)
		if !ok {
			return Danger{}
		}
		if h.Elite || h.Boss || h.Champion {
			hit *= pr.EliteMult
		}
		hitSec := pr.HitSec
		if pr.HitSecOf != nil {
			if v := pr.HitSecOf(h.Mon); v > 0 {
				hitSec = v
			}
		}
		out.Damage += window / hitSec * pr.HitChance * hit
		out.Hostiles++
	}
	out.Known = true
	out.Score = out.Damage / out.Headroom
	return out
}
