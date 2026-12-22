package combat

import (
	"context"
	"strings"
	"testing"
)

// Card drinkevents: a drink writes one `potion: drank` line with the kind, the percents before it, the rule and its
// source, for a caster and a melee build; the line does not change the keys sent.
func TestDrankLine(t *testing.T) {
	for _, cls := range builds {
		for _, c := range []struct {
			name         string
			ctx          context.Context
			ask          bool // run Safety first so a rule label exists
			rule, source string
		}{
			{"safety life line", WithCause(context.Background(), EmitterFight, "safety:drink-life"), true, "life-line", "runner"},
			{"boss", WithCause(context.Background(), EmitterBoss, "stage-line"), false, "stage-line", "boss"},
			{"untagged without a verdict", context.Background(), false, "other", "runner"},
		} {
			t.Run(cls.String()+"/"+c.name, func(t *testing.T) {
				h := newHarness(t)
				buf := logTo(h)
				h.s.class = cls
				h.s.life, h.s.maxL = 30, 100
				h.s.stock(itHP1, 0, 2)
				snap, _ := h.s.snapshot()
				h.f.Safety(snap) // selects the profile
				if c.ask {
					in := SafetyInput{Life: 30, Max: 100, InFight: true, Belt: Belt{}, HealReady: true, Tune: h.f.tune()}
					rule, src := drinkRuleOf(in, DrinkLife)
					h.f.noteDrinkWhy(DrinkLife, rule, src)
				} else {
					h.f.diagMu.Lock()
					h.f.drinkWhy = drinkWhy{}
					h.f.diagMu.Unlock()
				}
				if err := h.f.Act(c.ctx, DrinkLife); err != nil {
					t.Fatal(err)
				}
				ls := linesWith(buf.String(), "potion: drank")
				if len(ls) != 1 {
					t.Fatalf("want one drank line, got %q", buf.String())
				}
				for _, w := range []string{"kind=hp", "life_pct=30", "rule=" + c.rule, "source=" + c.source, "from=belt"} {
					if !strings.Contains(ls[0], w) {
						t.Errorf("missing %s in %s", w, ls[0])
					}
				}
			})
		}
	}
}

// drinkRuleOf names the rule family per verdict; the Runner life line is "runner".
func TestDrinkRuleOf(t *testing.T) {
	for _, cls := range builds {
		h := newHarness(t)
		h.s.class = cls
		snap, _ := h.s.snapshot()
		h.f.Safety(snap)
		tn := h.f.tune()
		in := SafetyInput{Life: tn.DrinkLifePct - 5, Max: 100, InFight: true, HealReady: true, Tune: tn}
		in.Belt = Belt{Cols: [beltCols]BeltColumn{{Kind: PotionHealing, Count: 1}}}
		if r, s := drinkRuleOf(in, DrinkLife); r != "life-line" || s != DrinkSrcRunner {
			t.Errorf("%v: %s/%s", cls, r, s)
		}
		if r, s := drinkRuleOf(in, DrinkMana); r != "mana-line" || s != DrinkSrcRunner {
			t.Errorf("%v: %s/%s", cls, r, s)
		}
	}
}
