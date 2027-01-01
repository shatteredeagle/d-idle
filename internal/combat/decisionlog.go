package combat

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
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
	f.info("decision", "input", EncodeSafetyInput(in), "tune", TuneHash(in.Tune),
		"action", a.String(), "rule", decisionRule(in, a), "emitter", emitter,
		"life_pct", pct(in.Life, in.Max), "mana_pct", pct(in.Mana, in.MMax),
		"hp", in.Belt.Count(PotionHealing), "rv", in.Belt.Count(PotionRejuv), "mp", in.Belt.Count(PotionMana),
		"hostiles", in.Crowd, "adjacent", in.Adjacent, "fight", in.InFight, "walking", in.Walking, "portal", in.HasPortal,
		"retreat_step", in.CanRetreat, "guard_mode", in.CastGuard.Mode, "guard_blocked", blocked,
		"staged", in.Staged, "softcore", in.Softcore)
}

// EncodeSafetyInput is the decision line's `input` attribute: every SafetyInput field except Tune as compact JSON, so a
// verdict can be replayed exactly (card dtlog-safety). Tune is constant per run and is logged as its TuneHash.
func EncodeSafetyInput(in SafetyInput) string {
	b, err := json.Marshal(in)
	if err != nil {
		return "!" + err.Error()
	}
	return string(b)
}

// DecodeSafetyInput parses an `input` attribute back; tune is the run's CombatTuning (its TuneHash is on the line).
func DecodeSafetyInput(s string, tune env.CombatTuning) (SafetyInput, error) {
	var in SafetyInput
	if err := json.Unmarshal([]byte(s), &in); err != nil {
		return SafetyInput{}, err
	}
	in.Tune = tune
	return in, nil
}

// TuneHash is a short stable hash of the tuning, to tell which knob set a decision line was made under.
func TuneHash(t env.CombatTuning) string {
	b, _ := json.Marshal(t)
	h := fnv.New64a()
	h.Write(b)
	return fmt.Sprintf("%012x", h.Sum64()&0xffffffffffff)
}
