package decide

import (
	"testing"
	"time"
)

// Owner decision 2026-12-05: with cards off no question opens and the policy value, else the default, decides. The
// proof is a decision equality: for every point, on two classes, an unanswered cards-on store, a cards-off store and
// the catalogue default (or the call site's legacy answer) agree, and the cards-off store opens nothing.
func TestCardsOffDecidesLikeTheDefaults(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		on, off := newRig(t), newRig(t)
		off.s.SetCards(false)
		opened, observed := 0, 0
		off.s.Subscribe(func(e Event) {
			if e.Kind == EvThoughtOpened {
				opened++
			}
		})
		off.s.SetAskObserver(func(AskEvent) { observed++ })
		n := 0
		for _, p := range on.cat.Points {
			c := on.rigClass(p.ID, class)
			want, err := on.cat.Default(c)
			if err != nil {
				t.Fatal(err)
			}
			for _, legacy := range []string{"", p.Answers[len(p.Answers)-1].ID} {
				a, err := on.s.AskWithDefault(c, legacy)
				if err != nil {
					t.Fatal(err)
				}
				b, err := off.s.AskWithDefault(c, legacy)
				if err != nil {
					t.Fatal(err)
				}
				exp := want
				if legacy != "" {
					exp = legacy
				}
				if a.Answer != exp || b.Answer != exp || b.Thought != nil {
					t.Errorf("%s/%s legacy %q: on %+v off %+v want %s", class, p.ID, legacy, a, b, exp)
				}
				if b.Source != "legacy" && b.Source != "default" {
					t.Errorf("%s/%s: cards-off source %q", class, p.ID, b.Source)
				}
				n++
			}
			on.clk.Advance(time.Minute)
			off.clk.Advance(time.Minute)
		}
		if opened != 0 || len(off.s.OpenThoughts()) != 0 {
			t.Errorf("%s: cards off opened %d thoughts", class, opened)
		}
		if observed != n {
			t.Errorf("%s: observer saw %d of %d firings", class, observed, n)
		}
	}
}

// A taught rule is not read while cards are off, stays in the log, and acts again when cards come back; a policy row
// answers either way.
func TestCardsOffIgnoresLearnedRulesAndIsReversible(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		r := newRig(t)
		c := r.rigClass("t1.restock", class)
		def, _ := r.cat.Default(c)
		other := r.otherAnswer("t1.restock", def)
		for i := 0; i < 2; i++ { // t1.restock is a safe point: 2 equal answers teach it
			r.say(c, other)
		}
		if !r.learned(c) {
			t.Fatalf("%s: rule not learned", class)
		}
		r.s.SetCards(false)
		if d := r.ask(c); d.Answer != def || d.Source != "default" || d.Thought != nil {
			t.Errorf("%s: cards off must use the default, got %+v", class, d)
		}
		r.s.SetCards(true)
		if d := r.ask(c); d.Answer != other || d.Source != "rule" {
			t.Errorf("%s: cards on again must restore the rule, got %+v", class, d)
		}
		r.s.SetCards(false)
		if err := r.s.SetPolicy("restock", "always", []PolicyRule{{Point: "t1.restock", Answer: "yes"}}); err != nil {
			t.Fatal(err)
		}
		if d := r.ask(c); d.Answer != "yes" || d.Source != "policy" {
			t.Errorf("%s: policy must answer with cards off, got %+v", class, d)
		}
	}
}
