package merc

import (
	"strings"
	"testing"
	"time"
)

// reviveCases covers every bar of ShouldRevive for two classes (the class only travels as data).
func reviveCases() []struct {
	s     MercState
	c     Ctx
	quote int
} {
	var out []struct {
		s     MercState
		c     Ctx
		quote int
	}
	dead := MercState{Known: true, Owned: true, Level: 10}
	for _, class := range []string{"Barbarian", "Sorceress"} {
		for _, mod := range []func(*Ctx){
			func(c *Ctx) {},
			func(c *Ctx) { c.Gold = 100 },
			func(c *Ctx) { c.RevivesLastHour = c.Knobs.ReviveMaxPerHour },
			func(c *Ctx) { c.SpendCapped = true },
			func(c *Ctx) { c.BackoffLeft = 90 * time.Second },
			func(c *Ctx) { c.Knobs.RevivePursePct = 10; c.Gold = 1000 },
			func(c *Ctx) {
				c.DeathsLastHour = c.Knobs.StopDeathsPerHour + 1
				c.Gold = ReviveNeed(*c, ReviveCost(10)) - 1
			},
		} {
			c := ctx()
			c.PlayerClass = class
			mod(&c)
			out = append(out, struct {
				s     MercState
				c     Ctx
				quote int
			}{dead, c, 0}, struct {
				s     MercState
				c     Ctx
				quote int
			}{dead, c, 640})
		}
	}
	return out
}

// The logged input replays to the logged verdict, reason and price.
func TestReviveAttrsRoundTrip(t *testing.T) {
	reasons := map[string]bool{}
	for _, k := range reviveCases() {
		want, wp := ShouldRevive(k.s, k.c, k.quote)
		reasons[want.Reason] = true
		attrs := ReviveAttrs(k.s, k.c, k.quote)
		in, tune, ok := strings.Cut(strings.TrimPrefix(attrs, " input="), " tune=")
		if !ok || tune != KnobsHash(k.c.Knobs) {
			t.Fatalf("attrs %q", attrs)
		}
		s, c, q, err := DecodeReviveInput(in, k.c.Knobs)
		if err != nil {
			t.Fatal(err)
		}
		got, gp := ShouldRevive(s, c, q)
		if got != want || gp != wp {
			t.Errorf("%s: replay %v/%d want %v/%d (%s)", k.c.PlayerClass, got, gp, want, wp, in)
		}
	}
	for _, r := range []string{ReasonOK, ReasonGold, ReasonCap, ReasonSpendCap, ReasonBackoff, ReasonPurse, ReasonStopped} {
		if !reasons[r] {
			t.Errorf("fixture never reaches %q", r)
		}
	}
}

func TestKnobsHashStable(t *testing.T) {
	k := DefaultKnobs()
	if KnobsHash(k) != KnobsHash(DefaultKnobs()) {
		t.Fatal("hash differs between equal knob sets")
	}
	k.ReviveGoldMult++
	if KnobsHash(k) == KnobsHash(DefaultKnobs()) {
		t.Fatal("hash ignores a knob")
	}
}

// Bytes per skip line over the fixture, before (no attrs) and after; logged for the card result.
func TestReviveAttrsBytes(t *testing.T) {
	var before, after, n int
	for _, k := range reviveCases() {
		d, price := ShouldRevive(k.s, k.c, k.quote)
		l := LogReviveSkipped(d.Reason, price, k.c.Gold, ReviveNeed(k.c, price))
		before += len(l)
		after += len(l) + len(ReviveAttrs(k.s, k.c, k.quote))
		n++
	}
	t.Logf("lines=%d mean bytes before=%d after=%d", n, before/n, after/n)
}
