package combat

import (
	"context"
	"time"

	"d2lod-bot/internal/d2"
)

// Card drinkevents: one `potion: drank` line per potion the hero drinks, so a drink can be binned by life percent and
// attributed to the rule that asked (the goalpatch live check needs proof of the 75/65 drink lines). Logging only: no
// rule here changes when a potion is drunk.

// Sources of a drink: the rule family that asked.
const (
	DrinkSrcRunner = "runner" // the plain life, rejuv, mana and chicken-line rules and the reflex
	DrinkSrcCrowd  = "crowd"
	DrinkSrcDanger = "danger"
	DrinkSrcBoss   = "boss"
)

// drinkWhyTTL: a label older than this was set by a verdict that was not carried out (the drink goes unlabeled, "other").
const drinkWhyTTL = 3 * time.Second

type drinkWhy struct {
	a            SafetyAction
	rule, source string
	at           time.Time
}

// drinkRuleOf names the rule of Decide that returns the drink action a for in. It follows the order of decideBase; a
// verdict that no branch below explains is "other" (source runner).
func drinkRuleOf(in SafetyInput, a SafetyAction) (rule, source string) {
	t := in.Tune
	lp := pct(in.Life, in.Max)
	rejuv, heal := in.Belt.Count(PotionRejuv) > 0, in.Belt.Count(PotionHealing) > 0
	chicken := t.ChickenPct
	if in.Diff == d2.Hell {
		chicken = t.ChickenHellPct
	}
	if lp <= chicken {
		return "chicken-line", DrinkSrcRunner
	}
	if x, ok := dangerDecide(in, lp, heal, rejuv); ok && x == a {
		return "danger", DrinkSrcDanger
	}
	if x, ok := crowdDecide(in, lp, heal, rejuv); ok && x == a {
		return "crowd", DrinkSrcCrowd
	}
	if x, ok := farCrowdDecide(in, lp, heal, rejuv); ok && x == a {
		return "crowd-far", DrinkSrcCrowd
	}
	switch {
	case a == DrinkRejuv && lp < t.DrinkRejuvPct:
		return "rejuv-line", DrinkSrcRunner
	case (a == DrinkLife || a == DrinkRejuv) && lp < t.DrinkLifePct:
		return "life-line", DrinkSrcRunner
	case a == DrinkMana:
		return "mana-line", DrinkSrcRunner
	}
	return "other", DrinkSrcRunner
}

// noteDrinkWhy remembers which rule asked for the next drink of a.
func (f *Fighter) noteDrinkWhy(a SafetyAction, rule, source string) {
	f.diagMu.Lock()
	f.drinkWhy = drinkWhy{a, rule, source, f.now()}
	f.diagMu.Unlock()
}

// drinkSource returns the rule and source of the drink a under ctx: the boss runner and the tagged paths (reflex,
// before-portal-cast, mana-burn) name themselves, the safety verdicts use the label noteDrinkWhy left.
func (f *Fighter) drinkSource(ctx context.Context, a SafetyAction) (rule, source string) {
	v, tagged := ctx.Value(emitCtxKey{}).(emitCtxVal)
	if tagged && v.emitter == EmitterBoss {
		return v.cause, DrinkSrcBoss
	}
	f.diagMu.Lock()
	w := f.drinkWhy
	f.diagMu.Unlock()
	if w.a == a && f.now().Sub(w.at) < drinkWhyTTL {
		return w.rule, w.source
	}
	if tagged && v.cause != "" {
		return v.cause, DrinkSrcRunner
	}
	return "other", DrinkSrcRunner
}

// logDrank writes the `potion: drank` line of a drink that was sent: kind, life and mana percent before it, the rule
// that asked and its source.
func (f *Fighter) logDrank(ctx context.Context, a SafetyAction, kind PotionKind, p *d2.Player, from string) {
	rule, source := f.drinkSource(ctx, a)
	f.log().Info("potion: drank", "kind", drinkKindTag(kind), "life_pct", pct(p.Life, p.MaxLife), "mana_pct", pct(p.Mana, p.MaxMana),
		"rule", rule, "source", source, "from", from)
}

// drinkKindTag is hp, mp or rv, the kinds the drink counter bins.
func drinkKindTag(k PotionKind) string {
	switch k {
	case PotionMana:
		return "mp"
	case PotionRejuv:
		return "rv"
	}
	return "hp"
}
