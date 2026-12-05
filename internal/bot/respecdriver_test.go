package bot

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

// verbAkara is the fake Akara that also has the fork verb. The verb mirrors the fork: the token is consumed for every
// scope, skills come back for skills and both, stat points for stats and both.
type verbAkara struct {
	*fakeAkara
	verbCalls []string
	verbErr   error
}

func (v *verbAkara) ResetByVerb(_ context.Context, scope string) (RespecReadback, error) {
	v.verbCalls = append(v.verbCalls, scope)
	if v.verbErr != nil {
		return RespecReadback{}, v.verbErr
	}
	if v.tok != d2.TokenOpen {
		return RespecReadback{}, ErrRespecNoToken
	}
	v.tok = d2.TokenUsed
	rb := RespecReadback{Token: d2.TokenUsed, SkillsZero: scope != leveler.RefundStats}
	v.w.set(func(w *world) {
		if scope != leveler.RefundStats {
			w.skillPts += v.skillPts
			rb.SkillPts = w.skillPts
		}
		if scope != leveler.RefundSkills {
			w.statPts += v.statPts
			rb.StatPts = w.statPts
		}
	})
	return rb, nil
}

// pairJSON makes a source table with one respec step (refund text "" for the default) and its target, for any class.
func pairJSON(class, refund string) (src, tgt string) {
	if refund != "" {
		refund = `,"refund":"` + refund + `"`
	}
	rows := `"rows":[{"clvl":2,"vitality":5,"skills":[{"skill":"A","points":1}]},{"clvl":3,"vitality":5,"skills":[{"skill":"A","points":1}]}]`
	src = `{"build":"src_` + class + `","class":"` + class + `","combat":"x",` + rows + `,"respec":{"enabled":true,"at_clvl":3,"to":"tgt_` + class + `","respend_pool":[{"skill":"B","points":2}],"stats":{"strength":4,"vitality":6}` + refund + `}}`
	tgt = `{"build":"tgt_` + class + `","class":"` + class + `","combat":"x",` + rows + `}`
	return
}

type scopeRig struct {
	*respecRig
	ak *verbAkara
}

func newScopeRig(t *testing.T, cls d2.Class, class, refund string) *scopeRig {
	t.Helper()
	srcJSON, tgtJSON := pairJSON(class, refund)
	src, err := leveler.ParseBuild([]byte(srcJSON))
	if err != nil {
		t.Fatal(err)
	}
	tgt, err := leveler.ParseBuild([]byte(tgtJSON))
	if err != nil {
		t.Fatal(err)
	}
	g := newRespecRig(t, cls, sorcSrc, 3)
	if _, err := g.store.LockBuild(src.Name, 3, g.clock.Now()); err != nil {
		t.Fatal(err)
	}
	ak := &verbAkara{fakeAkara: g.ak}
	d := g.r.d.Respec
	d.Akara = ak
	d.Source = func() (*leveler.Build, error) { return src, nil }
	d.Load = func(n string) (*leveler.Build, error) {
		if n == tgt.Name {
			return tgt, nil
		}
		return nil, errors.New("no table " + n)
	}
	return &scopeRig{respecRig: g, ak: ak}
}

func (g *scopeRig) dialogCalls() int {
	return g.ak.count("walk") + g.ak.count("line") + g.ak.count("confirm")
}

// Each refund scope on two classes: the dialog never runs for stats or skills, the verb carries the scope, the token is
// consumed once, and the hero file ends done. Both is the game's dialog.
func TestRespecRefundScopes(t *testing.T) {
	for _, c := range []struct {
		cls   d2.Class
		class string
	}{{d2.Sorceress, "sorceress"}, {d2.Paladin, "paladin"}} {
		for _, refund := range []string{"", leveler.RefundBoth, leveler.RefundSkills, leveler.RefundStats} {
			g := newScopeRig(t, c.cls, c.class, refund)
			if acted, hold := g.step(false); !acted || hold {
				t.Fatalf("%s %q: acted %v hold %v", c.class, refund, acted, hold)
			}
			st := g.store.Get()
			if st.FreeRespecs["normal"] != points.RespecDone || st.RespecIntent != nil || st.ActiveTable != "tgt_"+c.class {
				t.Fatalf("%s %q: hero file %+v", c.class, refund, st)
			}
			if refund == "" || refund == leveler.RefundBoth {
				if len(g.ak.verbCalls) != 0 || g.ak.count("confirm") != 1 {
					t.Errorf("%s %q: the game's reset must use the dialog: verb %v calls %v", c.class, refund, g.ak.verbCalls, g.ak.calls)
				}
				continue
			}
			if g.dialogCalls() != 0 || len(g.ak.verbCalls) != 1 || g.ak.verbCalls[0] != refund {
				t.Errorf("%s %q: dialog %d verb %v", c.class, refund, g.dialogCalls(), g.ak.verbCalls)
			}
			if g.ak.tok != d2.TokenUsed {
				t.Errorf("%s %q: the token must be consumed for every scope", c.class, refund)
			}
		}
	}
}

// A refund other than both with no verb wired: typed refusal, nothing clicked, the step is not burned.
func TestRespecRefundNeedsVerb(t *testing.T) {
	g := newScopeRig(t, d2.Paladin, "paladin", leveler.RefundStats)
	g.r.d.Respec.Akara = g.ak.fakeAkara // no verb
	acted, hold := g.step(false)
	st := g.store.Get()
	if !acted || hold || len(g.ak.calls) != 0 || st.RespecIntent != nil || st.FreeRespecs["normal"] != "" || g.ak.tok != d2.TokenOpen {
		t.Fatalf("acted %v hold %v calls %v state %+v", acted, hold, g.ak.calls, st)
	}
}

// Lab and tests: PreferVerb sends even refund both through the verb.
func TestRespecPreferVerb(t *testing.T) {
	g := newScopeRig(t, d2.Sorceress, "sorceress", "")
	g.r.d.Respec.PreferVerb = true
	g.step(false)
	if g.dialogCalls() != 0 || len(g.ak.verbCalls) != 1 || g.ak.verbCalls[0] != leveler.RefundBoth || g.store.Get().FreeRespecs["normal"] != points.RespecDone {
		t.Fatalf("dialog %d verb %v", g.dialogCalls(), g.ak.verbCalls)
	}
}

// The dialog fails with the token still open: the verb finishes the job as the typed fallback. A dialog that fails after the
// token was used never calls the verb.
func TestRespecVerbIsTheTypedFallback(t *testing.T) {
	g := newScopeRig(t, d2.Paladin, "paladin", "")
	g.ak.failAt, g.ak.failMany = "confirm", true
	g.step(false)
	if len(g.ak.verbCalls) != 1 || g.store.Get().FreeRespecs["normal"] != points.RespecDone {
		t.Fatalf("verb %v state %+v", g.ak.verbCalls, g.store.Get())
	}
	g2 := newScopeRig(t, d2.Paladin, "paladin", "")
	g2.ak.failAt, g2.ak.failMany = "readback", true
	g2.step(false)
	if len(g2.ak.verbCalls) != 0 {
		t.Fatalf("the verb ran after the dialog's confirm: %v", g2.ak.verbCalls)
	}
}

// Typed refusals: the chore keeps the step open, writes no MISSED and waits one backoff.
func TestRespecTypedRefusals(t *testing.T) {
	g := newScopeRig(t, d2.Sorceress, "sorceress", leveler.RefundStats)
	g.ak.verbErr = ErrRespecNoToken
	acted, hold := g.step(false)
	st := g.store.Get()
	if !acted || hold || st.RespecIntent != nil || st.FreeRespecs["normal"] != "" || g.r.loop.respec.backoffs["normal"] != 0 {
		t.Fatalf("no token: acted %v hold %v state %+v backoffs %v", acted, hold, st, g.r.loop.respec.backoffs)
	}
	g.ak.verbErr = nil
	if g.step(false); len(g.ak.verbCalls) != 1 {
		t.Fatalf("retried inside the backoff: %v", g.ak.verbCalls)
	}
	g.clock.Sleep(respecBackoff)
	g.step(false)
	if len(g.ak.verbCalls) != 2 || g.store.Get().FreeRespecs["normal"] != points.RespecDone {
		t.Fatalf("after the backoff: %v %+v", g.ak.verbCalls, g.store.Get())
	}

	// wrong difficulty and not in town, straight at the reset: nothing is clicked, nothing is sent.
	g = newScopeRig(t, d2.Paladin, "paladin", "")
	snap, _ := g.w.snapshot()
	in := points.RespecIntent{Difficulty: "nightmare", AtClvl: 3, To: "tgt_paladin", Table: "src_paladin"}
	g.r.respecReset(g.t.Context(), snap, control{}, in)
	g.w.set(func(w *world) { w.area = 2 })
	snap, _ = g.w.snapshot()
	in.Difficulty = "normal"
	g.r.respecReset(g.t.Context(), snap, control{}, in)
	if len(g.ak.calls) != 0 || len(g.ak.verbCalls) != 0 || g.ak.tok != d2.TokenOpen {
		t.Fatalf("calls %v verb %v", g.ak.calls, g.ak.verbCalls)
	}
}

// The read-back after a stats-only refund does not need the skills at zero, a skills refund does.
func TestRespecReadbackScope(t *testing.T) {
	g := newScopeRig(t, d2.Sorceress, "sorceress", leveler.RefundSkills)
	g.ak.verbErr = nil
	g.r.d.Respec.Akara = &badSkillsAkara{g.ak}
	g.step(false)
	if g.store.Get().FreeRespecs["normal"] == points.RespecDone {
		t.Fatalf("a skills refund with skills left must not complete: %+v", g.store.Get())
	}
}

type badSkillsAkara struct{ *verbAkara }

func (b *badSkillsAkara) ResetByVerb(ctx context.Context, scope string) (RespecReadback, error) {
	rb, err := b.verbAkara.ResetByVerb(ctx, scope)
	rb.SkillsZero = false
	return rb, err
}
