package bot

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

var errStage = errors.New("stage boom")

// fakeAkara is the Akara sequence on the fake world. The token lives here so a "restart" (a new runner state over the
// same store) still sees what the game would remember.
type fakeAkara struct {
	w        *world
	tok      d2.RespecToken
	noLine   bool
	failAt   string // a stage that fails once with errStage ("" none)
	failMany bool   // that stage fails every time
	calls    []string
	spent    *leveler.Build
	skillPts int
	statPts  int
}

func (f *fakeAkara) stage(name string) error {
	f.calls = append(f.calls, name)
	if f.failAt == name {
		if !f.failMany {
			f.failAt = ""
		}
		return errStage
	}
	return nil
}
func (f *fakeAkara) GoToAkara(context.Context) error { return f.stage("walk") }
func (f *fakeAkara) PickRespecLine(context.Context) error {
	if err := f.stage("line"); err != nil {
		return err
	}
	if f.noLine {
		return ErrNoRespecLine
	}
	return nil
}
func (f *fakeAkara) Confirm(context.Context) error {
	if err := f.stage("confirm"); err != nil {
		return err
	}
	f.tok = d2.TokenUsed
	f.w.set(func(w *world) { w.skillPts, w.statPts = f.skillPts, f.statPts })
	return nil
}
func (f *fakeAkara) ReadBack(context.Context) (RespecReadback, error) {
	if err := f.stage("readback"); err != nil {
		return RespecReadback{}, err
	}
	return RespecReadback{SkillsZero: true, SkillPts: f.skillPts, StatPts: f.statPts, Token: f.tok}, nil
}
func (f *fakeAkara) Spend(_ context.Context, t *leveler.Build) error {
	if err := f.stage("spend"); err != nil {
		return err
	}
	f.spent = t
	f.w.set(func(w *world) { w.skillPts, w.statPts = 0, 0 })
	return nil
}
func (f *fakeAkara) Rebind(context.Context) error { return f.stage("rebind") }

func (f *fakeAkara) count(name string) (n int) {
	for _, c := range f.calls {
		if c == name {
			n++
		}
	}
	return n
}

type respecRig struct {
	*rig
	ak    *fakeAkara
	store *points.Store
	asks  []string
	// src and target name the plan switch of respecswitch_test.go.
	src, target string
}

// newRespecRig wires the chore for a hero of class cls on build src (a locked build, Auto-spend on).
func newRespecRig(t *testing.T, cls d2.Class, src string, level int) *respecRig {
	t.Helper()
	g := &respecRig{rig: newRig(t)}
	g.w.set(func(w *world) { w.class, w.level = cls, level })
	g.ak = &fakeAkara{w: g.w, tok: d2.TokenOpen, skillPts: 25, statPts: 125}
	g.store = points.NewStore("", "hero")
	if _, err := g.store.LockBuild(src, level, g.clock.Now()); err != nil {
		t.Fatal(err)
	}
	g.r.d.Respec = &RespecDeps{
		Store:  g.store,
		Source: func() (*leveler.Build, error) { return leveler.LoadBuild(src, "") },
		Load:   func(n string) (*leveler.Build, error) { return leveler.LoadBuild(n, "") },
		Token:  func(int) (d2.RespecToken, error) { return g.ak.tok, nil },
		Akara:  g.ak,
		Ask:    func(title, detail string) { g.asks = append(g.asks, title+": "+detail) },
	}
	return g
}

// step runs one tick of the chore; restart first forgets the runner's own memory (backoffs, asked) as a restart does.
func (g *respecRig) step(restart bool) (acted, hold bool) {
	if restart {
		g.r.loop.respec = respecState{}
	}
	snap, _ := g.w.snapshot()
	return g.r.respecStep(g.t.Context(), snap, control{})
}

const (
	sorcSrc = "sorceress_fire_normal30"
	palSrc  = "paladin-normal30"
)

func TestRespecHappyPath(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	if acted, hold := g.step(false); !acted || hold {
		t.Fatalf("acted %v hold %v", acted, hold)
	}
	want := []string{"walk", "line", "confirm", "readback", "spend", "rebind"}
	if len(g.ak.calls) != len(want) {
		t.Fatalf("calls %v, want %v", g.ak.calls, want)
	}
	for i, c := range want {
		if g.ak.calls[i] != c {
			t.Fatalf("calls %v, want %v", g.ak.calls, want)
		}
	}
	st := g.store.Get()
	if st.FreeRespecs["normal"] != points.RespecDone || st.RespecIntent != nil || st.ActiveTable == "" {
		t.Fatalf("hero file %+v", st)
	}
	if g.ak.spent == nil || g.ak.spent.Name != st.ActiveTable || g.ak.spent.Rows[0].Clvl != 26 {
		t.Fatalf("spent toward %v", g.ak.spent)
	}
	if !st.Locked || st.Build != sorcSrc || st.Respecs != 0 {
		t.Fatalf("lock card or gold counter touched: %+v", st)
	}
	n := len(g.ak.calls)
	if acted, _ := g.step(false); acted || len(g.ak.calls) != n { // idempotent: done stays done
		t.Fatal("a second call acted")
	}
}

func TestRespecTokenClosedNeverClicks(t *testing.T) {
	for _, tok := range []d2.RespecToken{d2.TokenClosed, d2.TokenUnknown} {
		g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
		g.ak.tok = tok
		if acted, hold := g.step(false); acted || hold || len(g.ak.calls) != 0 {
			t.Fatalf("%v: acted %v hold %v calls %v", tok, acted, hold, g.ak.calls)
		}
		if st := g.store.Get(); st.RespecIntent != nil || st.FreeRespecs["normal"] != "" {
			t.Fatalf("%v: state written: %+v", tok, st)
		}
	}
}

func TestRespecTokenUsedByHand(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	g.ak.tok = d2.TokenUsed
	if acted, _ := g.step(false); !acted {
		t.Fatal("not recorded")
	}
	st := g.store.Get()
	if st.FreeRespecs["normal"] != points.RespecDone || st.ActiveTable == "" || len(g.ak.calls) != 0 {
		t.Fatalf("state %+v calls %v", st, g.ak.calls)
	}
	if acted, _ := g.step(false); acted {
		t.Fatal("retried a used token")
	}
}

// A crash after each stage resumes without a second reset and ends in the same state.
func TestRespecCrashAtEveryStage(t *testing.T) {
	for _, stage := range []string{"walk", "line", "confirm", "readback", "spend", "rebind"} {
		g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
		g.ak.failAt = stage
		for i := 0; i < 4 && g.store.Get().FreeRespecs["normal"] != points.RespecDone; i++ {
			g.step(true) // a restart before every tick
			g.clock.Sleep(respecBackoff)
		}
		st := g.store.Get()
		if st.FreeRespecs["normal"] != points.RespecDone || st.RespecIntent != nil {
			t.Fatalf("%s: not finished: %+v calls %v", stage, st, g.ak.calls)
		}
		if n := g.ak.count("confirm"); n != 1 && stage != "confirm" && stage != "line" && stage != "walk" {
			t.Fatalf("%s: confirm clicked %d times (a used token must not reset again)", stage, n)
		}
	}
}

func TestRespecCrashAfterResetResumesSpendOnly(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	g.ak.failAt = "spend"
	if acted, hold := g.step(false); !acted || !hold {
		t.Fatalf("spend failed: acted %v hold %v", acted, hold)
	}
	if st := g.store.Get(); st.RespecIntent == nil || st.RespecIntent.Phase != points.PhaseSpend || st.ActiveTable == "" {
		t.Fatalf("after the reset: %+v", st)
	}
	g.step(true)
	if g.ak.count("confirm") != 1 || g.ak.count("walk") != 1 || g.store.Get().FreeRespecs["normal"] != points.RespecDone {
		t.Fatalf("calls %v", g.ak.calls)
	}
}

func TestRespecGivesUpAfterThreeBackoffs(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	g.ak.noLine = true
	for i := 0; i < 6; i++ {
		g.step(false)
		g.clock.Sleep(respecBackoff)
	}
	st := g.store.Get()
	if st.FreeRespecs["normal"] != points.RespecMissed || st.RespecIntent != nil || g.ak.count("confirm") != 0 {
		t.Fatalf("state %+v calls %v", st, g.ak.calls)
	}
	if g.ak.count("line") != respecMaxBackoffs || len(g.asks) != 1 {
		t.Fatalf("lines %d asks %v", g.ak.count("line"), g.asks)
	}
}

func TestRespecBigMismatchHoldsSpending(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	g.r.d.Respec.Expected = func(*d2.Snapshot, string) (int, int, bool) { return 25, 100, true } // game returns 125
	g.step(false)
	if g.ak.count("spend") != 0 || !g.r.loop.respec.held {
		t.Fatalf("calls %v held %v", g.ak.calls, g.r.loop.respec.held)
	}
}

// Not locked: no action, one Needs-you row per difficulty, text from RespecAskText.
func TestRespecNotLockedAsksOnce(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	g.store = points.NewStore("", "hero") // nothing locked
	g.r.d.Respec.Store = g.store
	src, _ := leveler.LoadBuild(sorcSrc, "")
	title, detail := leveler.RespecAskText(src.RespecSteps[0], false, true)
	for i := 0; i < 3; i++ {
		if acted, hold := g.step(false); acted || hold {
			t.Fatal("acted without a locked build")
		}
	}
	if len(g.asks) != 1 || g.asks[0] != title+": "+detail || len(g.ak.calls) != 0 {
		t.Fatalf("asks %q calls %v", g.asks, g.ak.calls)
	}
	// Auto-spend paused on a locked build is the same rule.
	g2 := newRespecRig(t, d2.Sorceress, sorcSrc, 26)
	if _, _, err := g2.store.SetAutoSpend(false, g2.store.Get().Rev, g2.clock.Now()); err != nil {
		t.Fatal(err)
	}
	g2.step(false)
	if len(g2.asks) != 1 || len(g2.ak.calls) != 0 {
		t.Fatalf("paused: asks %q calls %v", g2.asks, g2.ak.calls)
	}
}

func TestRespecBelowClvlAndActIVWait(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 20)
	g.step(false)
	g.w.set(func(w *world) { w.level, w.act = 26, 3 })
	g.step(false)
	if len(g.ak.calls) != 0 {
		t.Fatalf("acted: %v", g.ak.calls)
	}
}

// A hero already in a later difficulty with the step unused: missed, never moved (D2).
func TestRespecMissedInLaterDifficulty(t *testing.T) {
	g := newRespecRig(t, d2.Sorceress, sorcSrc, 30)
	g.w.set(func(w *world) { w.diff = d2.Nightmare })
	g.step(false)
	if g.store.Get().FreeRespecs["normal"] != points.RespecMissed || len(g.ak.calls) != 0 {
		t.Fatalf("%+v %v", g.store.Get(), g.ak.calls)
	}
}

// The second build (Paladin, no respec row) and a nil Deps.Respec never act and never write.
func TestRespecInertForOtherBuilds(t *testing.T) {
	g := newRespecRig(t, d2.Paladin, palSrc, 30)
	before := g.store.Get()
	if acted, hold := g.step(false); acted || hold || len(g.ak.calls) != 0 || len(g.asks) != 0 {
		t.Fatalf("acted %v hold %v calls %v asks %v", acted, hold, g.ak.calls, g.asks)
	}
	if after := g.store.Get(); after.ActiveTable != before.ActiveTable || after.FreeRespecs != nil || after.RespecIntent != nil {
		t.Fatalf("state changed: %+v", after)
	}
	g.r.d.Respec = nil
	if acted, hold := g.step(false); acted || hold {
		t.Fatal("nil deps acted")
	}
}
