package combat

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

var builds = []d2.Class{d2.Sorceress, d2.Paladin}

func linesWith(log, msg string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, `msg="`+msg) {
			out = append(out, l)
		}
	}
	return out
}

func wantCause(t *testing.T, lines []string, emitter, cause string) {
	t.Helper()
	if len(lines) == 0 {
		t.Fatalf("no line to check for %s/%s", emitter, cause)
	}
	for _, l := range lines {
		if !regexp.MustCompile(` emitter=` + emitter + `( |$)`).MatchString(l) {
			t.Errorf("want emitter=%s: %s", emitter, l)
		}
		if !regexp.MustCompile(` cause="?` + regexp.QuoteMeta(cause) + `"?( |$)`).MatchString(l) {
			t.Errorf("want cause=%s: %s", cause, l)
		}
	}
}

// One potion line per emitter, for a caster and a melee build.
func TestPotionLineEmitterAndCause(t *testing.T) {
	for _, cls := range builds {
		for _, c := range []struct {
			name, emitter, cause string
			ctx                  func() context.Context
			reflex               bool
		}{
			{"guard untagged", "guard", "drink-life", context.Background, false},
			{"guard reflex", "guard", "reflex", context.Background, true},
			{"fight loop", "fight", "safety:drink-life", func() context.Context {
				return WithCause(context.Background(), EmitterFight, "safety:drink-life")
			}, false},
			{"boss", "boss", "stage-line", func() context.Context {
				return WithCause(context.Background(), EmitterBoss, "stage-line")
			}, false},
		} {
			t.Run(cls.String()+"/"+c.name, func(t *testing.T) {
				h := newHarness(t)
				buf := logTo(h)
				h.s.class = cls
				h.s.life, h.s.maxL = 30, 100
				h.s.stock(itHP1, 0, 2)
				var err error
				if c.reflex {
					_, err = h.f.ReflexDrink(c.ctx(), DrinkLife)
				} else {
					err = h.f.Act(c.ctx(), DrinkLife)
				}
				if err != nil {
					t.Fatal(err)
				}
				wantCause(t, linesWith(buf.String(), "combat potion"), c.emitter, c.cause)
			})
		}
	}
}

// The portal cast line carries the emitter of the caller, guard when untagged.
func TestPortalCastLineEmitterAndCause(t *testing.T) {
	for _, cls := range builds {
		for _, c := range []struct{ emitter, cause string }{{"guard", "town-portal"}, {"boss", "stage-retreat"}} {
			t.Run(cls.String()+"/"+c.emitter, func(t *testing.T) {
				h, _ := newPortalHarness(t)
				h.s.class = cls
				ctx := context.Background()
				if c.emitter != "guard" {
					ctx = WithCause(ctx, c.emitter, c.cause)
				}
				buf := logTo(h)
				if err := h.f.Act(ctx, TownPortal); err != nil {
					t.Fatal(err)
				}
				wantCause(t, linesWith(buf.String(), "combat town portal cast"), c.emitter, c.cause)
			})
		}
	}
}

// The refused cast and the skipped drink name the emitter that asked.
func TestDecisionLinesEmitter(t *testing.T) {
	for _, cls := range builds {
		for _, em := range []string{EmitterGuard, EmitterFight} {
			h := newHarness(t)
			buf := logTo(h)
			a, in := portalDecision(cls, 1, 200, guardTargets(1, guardMon(120), true))
			h.f.noteCastGuard(em, in, a)
			var ls []string
			for _, l := range strings.Split(buf.String(), "\n") {
				if strings.Contains(l, "portal cast refused") {
					ls = append(ls, l)
				}
			}
			if len(ls) != 1 || !strings.Contains(ls[0], "emitter="+em) || !strings.Contains(ls[0], "cause=") {
				t.Fatalf("%v %s: %q", cls, em, buf.String())
			}
			h.f.noteDrinkSkip(em, "potion cooldown", in)
			wantCause(t, linesWith(buf.String(), "potion: not drinking"), em, "potion cooldown")
		}
	}
}

// No decision changes: the emitter name never reaches the decision, and a tagged context sends the same keys.
func TestEmitterDoesNotChangeTheDecision(t *testing.T) {
	for _, cls := range builds {
		for life := 5; life <= 100; life += 5 {
			h := newHarness(t)
			h.s.class = cls
			h.s.life, h.s.maxL = float64(life), 100
			h.s.stock(itHP1, 0, 2)
			snap, _ := h.s.snapshot()
			h.f.Safety(snap) // the first call selects the profile and its drink row
			want := h.f.Safety(snap)
			for _, em := range []string{EmitterFight, EmitterBoss, "x"} {
				if got := h.f.safetyAs(em, snap); got != want {
					t.Fatalf("%v life %d emitter %s: %v, want %v", cls, life, em, got, want)
				}
			}
		}
		keys := func(ctx context.Context) []string {
			h := newHarness(t)
			h.s.class = cls
			h.s.life, h.s.maxL = 30, 100
			h.s.stock(itHP1, 0, 2)
			if err := h.f.Act(ctx, DrinkLife); err != nil {
				t.Fatal(err)
			}
			return h.s.keysPressed
		}
		a, b := keys(context.Background()), keys(WithCause(context.Background(), EmitterBoss, "x"))
		if strings.Join(a, ",") != strings.Join(b, ",") || len(a) == 0 {
			t.Fatalf("%v: keys %v vs %v", cls, a, b)
		}
	}
}

// A fight-loop portal cast hands its emitter and cause to OnTownIntent; the guard's and an unhooked cast do not, and the
// commands sent are the same in all three.
func TestPortalCastNotesTownIntent(t *testing.T) {
	for _, cls := range builds {
		var keys [3]string
		for i, c := range []struct {
			name, emitter string
			hook          bool
		}{{"fight", EmitterFight, true}, {"guard", "", true}, {"unhooked", EmitterFight, false}} {
			h, g := newPortalHarness(t)
			h.s.class = cls
			var got []string
			if c.hook {
				h.f.OnTownIntent = func(e, cause string) { got = append(got, e+"/"+cause) }
			}
			ctx := context.Background()
			if c.emitter != "" {
				ctx = WithCause(ctx, c.emitter, "abort:x")
			}
			if err := h.f.Act(ctx, TownPortal); err != nil {
				t.Fatalf("%v %s: %v", cls, c.name, err)
			}
			want := 0
			if c.name == "fight" {
				want = 1
			}
			if len(got) != want || want == 1 && got[0] != "fight/abort:x" {
				t.Errorf("%v %s: got %v", cls, c.name, got)
			}
			keys[i] = fmt.Sprint(g.keys, g.clicks)
		}
		if keys[0] != keys[1] || keys[0] != keys[2] {
			t.Errorf("%v: commands differ: %q", cls, keys)
		}
	}
}
