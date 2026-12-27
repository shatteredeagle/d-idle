package combat

import (
	"time"

	"d2lod-bot/internal/d2"
)

// Card decisionlog: one `combat decision` line per survival verdict that acts (a drink, a town portal, the chicken line,
// a crowd retreat or abandon) with the inputs it was made from, so a lab run can attribute a retreat, a drink or a
// portal to a rule and a state instead of guessing the cause split. Logging only: nothing here changes a verdict.
// Rate limited per action (decisionGap) so a verdict repeated every tick writes one line per second at most.

const decisionGap = time.Second

// decisionRule names the rule of Decide that returned a for in. Drinks reuse drinkRuleOf; the others follow decideBase
// in the same order. "other" = no branch explains it (a later rung: curse, pack drink, belt refill).
func decisionRule(in SafetyInput, a SafetyAction) string {
	switch a {
	case DrinkLife, DrinkMana, DrinkRejuv:
		r, _ := drinkRuleOf(in, a)
		return r
	}
	t := in.Tune
	lp := pct(in.Life, in.Max)
	rejuv, heal := in.Belt.Count(PotionRejuv) > 0, in.Belt.Count(PotionHealing) > 0
	chicken := t.ChickenPct
	if in.Diff == d2.Hell {
		chicken = t.ChickenHellPct
	}
	switch {
	case in.Arrival:
		return "arrival"
	case a == Chicken && lp <= chicken:
		return "chicken-line"
	case a == Chicken:
		return "no-escape"
	}
	if x, ok := dangerDecide(in, lp, heal, rejuv); ok && x == a {
		return "danger"
	}
	if x, ok := crowdDecide(in, lp, heal, rejuv); ok && x == a {
		return "crowd"
	}
	if x, ok := farCrowdDecide(in, lp, heal, rejuv); ok && x == a {
		return "crowd-far"
	}
	if a == TownPortal {
		if base := decideBase(in); base != a {
			return "leave-time"
		}
		return "life-or-belt"
	}
	return "other"
}

// noteDecision writes the line of a verdict a made by emitter for in.
func (f *Fighter) noteDecision(emitter string, in SafetyInput, a SafetyAction) {
	if a == SafetyNone {
		return
	}
	now, k := f.now(), "decision/"+a.String()
	f.diagMu.Lock()
	if at, ok := f.evidAt[k]; ok && now.Sub(at) < decisionGap {
		f.diagMu.Unlock()
		return
	}
	if f.evidAt == nil {
		f.evidAt = map[string]time.Time{}
	}
	f.evidAt[k] = now
	f.diagMu.Unlock()
	blocked, _ := in.castBlocked()
	f.info("decision", "action", a.String(), "rule", decisionRule(in, a), "emitter", emitter,
		"life_pct", pct(in.Life, in.Max), "mana_pct", pct(in.Mana, in.MMax),
		"hp", in.Belt.Count(PotionHealing), "rv", in.Belt.Count(PotionRejuv), "mp", in.Belt.Count(PotionMana),
		"hostiles", in.Crowd, "adjacent", in.Adjacent, "fight", in.InFight, "walking", in.Walking, "portal", in.HasPortal,
		"retreat_step", in.CanRetreat, "guard_mode", in.CastGuard.Mode, "guard_blocked", blocked,
		"staged", in.Staged, "softcore", in.Softcore)
}
