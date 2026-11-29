package vaultcube

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// Item codes and sizes are test fixtures standing in for the game's tables (never committed game data). The recipes
// are the fake fork's answers, keyed by the inputs' bytes: nothing of the game's cube table is here.
var sizes = map[string][2]int{"gcs": {1, 1}, "gfs": {1, 1}, "r01": {1, 1}, "r02": {1, 1}, "r03": {1, 1}, "tst1": {2, 3}}

func sizer(code string) (int, int, bool) {
	s, ok := sizes[code]
	return s[0], s[1], ok
}

func chain(code string) []string {
	switch {
	case strings.HasPrefix(code, "g"):
		return []string{code, "gems", "gem"}
	case strings.HasPrefix(code, "r"):
		return []string{code, "rune"}
	}
	return []string{"tors", "armo"}
}

type rig struct {
	t    *testing.T
	dir  string
	hero string
	on   bool
	st   *vault.Store
	fake *d2dctl.VaultFake
	jrnl string
	p    *vaultplace.Placer
}

func newRig(t *testing.T, hero string) *rig {
	t.Helper()
	c, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, dir: t.TempDir(), hero: hero, on: true, fake: d2dctl.NewVaultFake(hero), p: vaultplace.New(c)}
	r.jrnl = filepath.Join(r.dir, hero, "cube.json")
	r.fake.Cube = map[string]d2dctl.CubeResult{}
	r.open()
	return r
}

func (r *rig) open() {
	r.t.Helper()
	small := []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 3, Rows: 3}}
	st, err := vault.Open(filepath.Join(r.dir, r.hero, "vault"), r.hero,
		vault.Options{NoSync: true, Tabs: func() bool { return r.on }, StarterTabs: small, Footprint: sizer})
	if err != nil {
		r.t.Fatal(err)
	}
	r.st = st
	r.t.Cleanup(func() { st.Close() })
}

// restart closes the store and opens it again from disk, as a process restart does.
func (r *rig) restart() {
	r.t.Helper()
	r.st.Close()
	r.open()
}

func (r *rig) desk() *Desk {
	return &Desk{Store: func() *vault.Store { return r.st }, Maker: r.fake, Placer: r.p, Size: sizer, Chain: chain,
		Journal: func() string { return r.jrnl }}
}

func rec(code string, q int) d2dctl.VaultRecord { return d2dctl.FakeRecord(0, code, q, 10, "") }

// put records n units of code at at (a grid cell or a currency slot) and returns their ids.
func (r *rig) put(code string, n int, at vault.At) []string {
	r.t.Helper()
	vr := rec(code, 2)
	var ids []string
	for i := 0; i < n; i++ {
		it := vault.Item{Raw: vr.Norm, Code: code, Name: code, Quality: 2, Ilvl: 10, Chain: chain(code), Identified: true}
		a := at
		got, err := r.st.AddAt(it, &a, 0)
		if err != nil {
			r.t.Fatalf("put %s %d: %v", code, i, err)
		}
		ids = append(ids, got.ID)
	}
	return ids
}

func (r *rig) recipe(in []string, out ...d2dctl.VaultRecord) {
	var raws []string
	for _, c := range in {
		raws = append(raws, rec(c, 2).Norm)
	}
	res := d2dctl.CubeResult{Row: 7, Deterministic: len(out) > 0, Out: out}
	if len(out) == 0 {
		res.Why = "random"
	}
	r.fake.Cube[d2dctl.CubeKey(raws)] = res
}

func (r *rig) live(code string) int {
	n := 0
	for _, x := range r.st.Dump() {
		if x.Code == code && x.State.Live() {
			n++
		}
	}
	return n
}

func (r *rig) outputs(order string) []vault.Rec {
	var out []vault.Rec
	for _, x := range r.st.Dump() {
		if x.Found.Zone == FoundZone && strings.HasPrefix(x.Found.Area, order+"#") {
			out = append(out, x)
		}
	}
	return out
}

func (r *rig) noHolds() {
	r.t.Helper()
	if h := r.st.Held(); len(h) != 0 {
		r.t.Fatalf("records still held: %v", h)
	}
}

var ctx = context.Background()

// Three equal chipped gems from a stack of five: three are archived (reason cubed), two stay in the stack, one flawed
// gem is a new record in the first free cube cell (card vaultglue), provenance vanilla. Two heroes, as the other vault tests.
func TestGemUpgradeFromStack(t *testing.T) {
	for _, hero := range []string{"sorceress", "paladin"} {
		r := newRig(t, hero)
		ids := r.put("gcs", 5, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
		r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
		d := r.desk()
		d.Observe(true)
		o, err := d.Combine(ctx, Request{IDs: ids[:3], Key: "k1"})
		if err != nil {
			t.Fatalf("%s: %v", hero, err)
		}
		if o.State != Done || len(o.Made) != 1 || o.Prov != "" || o.Where[0] != WhereCube {
			t.Fatalf("%s: order %+v", hero, o)
		}
		if r.live("gcs") != 2 || r.live("gfs") != 1 {
			t.Fatalf("%s: chipped %d flawed %d, want 2 and 1", hero, r.live("gcs"), r.live("gfs"))
		}
		for _, id := range ids[:3] {
			if x, _ := r.st.Get(id); x.State != vault.Discarded || x.Reason != "cubed: order vc-k1" {
				t.Fatalf("%s: input %s is %s %q", hero, id, x.State, x.Reason)
			}
		}
		arch, err := r.st.Archived()
		if err != nil || len(arch) != 3 {
			t.Fatalf("%s: archive %d %v, want the 3 inputs", hero, len(arch), err)
		}
		out := r.outputs("vc-k1")
		if len(out) != 1 || out[0].Code != "gfs" || out[0].At == nil || *out[0].At != (vault.At{Tab: vault.CubeTab, W: 1, H: 1}) {
			t.Fatalf("%s: outputs %+v", hero, out)
		}
		r.noHolds()
	}
}

// A rune upgrade from the rune tab: the output lands in the cube (card vaultglue), not in the rune tab.
func TestRuneUpgradeCurrencyTab(t *testing.T) {
	r := newRig(t, "sorceress")
	if err := r.st.SetTab(vault.Tab{ID: "runes", Kind: "runes", CapTier: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	ids := r.put("r01", 4, vault.At{Tab: "runes", Slot: "r01"})
	r.recipe([]string{"r01", "r01", "r01"}, rec("r02", 2))
	d := r.desk()
	d.Observe(true)
	o, err := d.Combine(ctx, Request{IDs: ids[1:], Key: "rune-1", Ver: r.st.Version()})
	if err != nil {
		t.Fatal(err)
	}
	out := r.outputs(o.ID)
	if len(out) != 1 || out[0].At == nil || out[0].At.Tab != vault.CubeTab {
		t.Fatalf("output %+v", out)
	}
	if r.live("r01") != 1 {
		t.Fatalf("r01 left %d, want 1", r.live("r01"))
	}
}

// Two item kinds in one recipe (runes from the rune tab and a gem from a grid tab), and the fork's consumed list
// decides: an input the transmute does not take is released, not archived.
func TestTwoKindsAndConsumedSubset(t *testing.T) {
	r := newRig(t, "paladin")
	if err := r.st.SetTab(vault.Tab{ID: "runes", Kind: "runes", CapTier: 1}, "test"); err != nil {
		t.Fatal(err)
	}
	runes := r.put("r02", 3, vault.At{Tab: "runes", Slot: "r02"})
	gem := r.put("gcs", 1, vault.At{Tab: vault.MainTab, X: 2, Y: 2, W: 1, H: 1})
	armor := r.put("tst1", 1, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 2, H: 3})
	in := append(append(append([]string{}, runes...), gem...), armor...)
	raws := []string{rec("r02", 2).Norm, rec("r02", 2).Norm, rec("r02", 2).Norm, rec("gcs", 2).Norm, rec("tst1", 2).Norm}
	r.fake.Cube[d2dctl.CubeKey(raws)] = d2dctl.CubeResult{Row: 9, Deterministic: true, Out: []d2dctl.VaultRecord{rec("r03", 2)}, Consumed: []int{0, 1, 2, 3}}
	d := r.desk()
	d.Observe(true)
	o, err := d.Combine(ctx, Request{IDs: in, Key: "mix"})
	if err != nil {
		t.Fatal(err)
	}
	if r.live("r02") != 0 || r.live("gcs") != 0 || r.live("tst1") != 1 || r.live("r03") != 1 {
		t.Fatalf("after %+v: r02 %d gcs %d tst1 %d r03 %d", o, r.live("r02"), r.live("gcs"), r.live("tst1"), r.live("r03"))
	}
	r.noHolds()
}

// A random-roll row answers the typed CubeCannotYet; no recipe answers "Nothing happens"; neither consumes anything.
func TestRefusalsConsumeNothing(t *testing.T) {
	r := newRig(t, "sorceress")
	ids := r.put("gcs", 5, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	r.recipe([]string{"gcs", "gcs"}) // det=0
	d := r.desk()
	d.Observe(true)
	ver := r.st.Version()
	o, err := d.Combine(ctx, Request{IDs: ids[:2], Key: "rnd"})
	var e *Error
	if !errors.Is(err, ErrCannotYet) || !errors.As(err, &e) || e.Text != d2dctl.CubeCannotYet || o.State != Failed {
		t.Fatalf("random row: %v %+v", err, o)
	}
	if _, err := d.Combine(ctx, Request{IDs: ids, Key: "five"}); !errors.Is(err, ErrNoRecipe) {
		t.Fatalf("stack of five: %v, want norecipe", err)
	}
	if r.live("gcs") != 5 || len(r.outputs("vc-rnd")) != 0 {
		t.Fatalf("gems %d, want the 5 untouched", r.live("gcs"))
	}
	if a, _ := r.st.Archived(); len(a) != 0 {
		t.Fatalf("archive %d, want 0", len(a))
	}
	r.noHolds()
	if r.st.Version() == ver {
		t.Fatal("the hold and release should be in the log")
	}
}

// The cube-owned flag gates the endpoint (the fork is never asked) and is sticky once seen.
func TestCubeNotOwned(t *testing.T) {
	r := newRig(t, "sorceress")
	ids := r.put("gcs", 3, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
	d := r.desk()
	if d.Observe(false) {
		t.Fatal("owned before the cube was seen")
	}
	if _, err := d.Combine(ctx, Request{IDs: ids, Key: "a"}); !errors.Is(err, ErrNoCube) || r.fake.CubeCalls != 0 {
		t.Fatalf("not owned: %v, calls %d", err, r.fake.CubeCalls)
	}
	if v := d.View(); v.Owned || v.Code != ErrNoCube.Code {
		t.Fatalf("view %+v", v)
	}
	d.Observe(true)
	d2 := r.desk() // a restart reads the flag back from the journal
	if !d2.Observe(false) || !d2.CubeOwned() {
		t.Fatal("the flag is not sticky across a restart")
	}
	if _, err := d2.Combine(ctx, Request{IDs: ids, Key: "a"}); err != nil {
		t.Fatal(err)
	}
}

func TestGateAndInputs(t *testing.T) {
	r := newRig(t, "sorceress")
	ids := r.put("gcs", 3, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	d := r.desk()
	d.Observe(true)
	if err := r.st.Pin(ids[0]); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		req  Request
		want *Error
	}{
		{Request{IDs: ids, Key: "bad key!"}, ErrKey},
		{Request{IDs: []string{ids[1], ids[1]}, Key: "dup"}, ErrInput},
		{Request{IDs: []string{"v-none"}, Key: "none"}, ErrInput},
		{Request{IDs: ids, Key: "pin"}, ErrInput},
		{Request{IDs: ids[1:], Key: "old", Ver: 1}, ErrStale},
	} {
		if _, err := d.Combine(ctx, c.req); !errors.Is(err, c.want) {
			t.Fatalf("%+v: %v, want %s", c.req, err, c.want.Code)
		}
	}
	r.on = false
	if _, err := d.Combine(ctx, Request{IDs: ids[1:], Key: "off"}); !errors.Is(err, ErrOff) {
		t.Fatalf("tabs off: %v", err)
	}
	r.on = true
	d.Measured = func() bool { return true }
	if _, err := d.Combine(ctx, Request{IDs: ids[1:], Key: "m"}); !errors.Is(err, ErrMeasured) {
		t.Fatalf("measured: %v", err)
	}
	if r.fake.CubeCalls != 0 || r.live("gcs") != 3 {
		t.Fatal("a refusal asked the fork or changed the vault")
	}
}

// The same key answers the same order and never combines twice; the key with other items is refused.
func TestKeyIdempotent(t *testing.T) {
	r := newRig(t, "sorceress")
	ids := r.put("gcs", 5, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
	d := r.desk()
	d.Observe(true)
	if _, err := d.Combine(ctx, Request{IDs: ids[:3], Key: "k"}); err != nil {
		t.Fatal(err)
	}
	o, err := d.Combine(ctx, Request{IDs: ids[:3], Key: "k"})
	if err != nil || !o.Already || r.live("gfs") != 1 || r.live("gcs") != 2 {
		t.Fatalf("repeat: %v %+v flawed %d", err, o, r.live("gfs"))
	}
	if _, err := d.Combine(ctx, Request{IDs: ids[3:], Key: "k"}); !errors.Is(err, ErrKey) {
		t.Fatalf("reused key: %v", err)
	}
}

// The process dies right after every step; a restart (store and desk read back from disk) resumes the order, and a
// repeat of the POST with the same key as well. The inputs are consumed once and the output is recorded once.
func TestCrashAfterEveryStep(t *testing.T) {
	steps := []string{"journaled", "reserved", "made", "consumed", "recorded-0"}
	for _, step := range steps {
		for _, via := range []string{"resume", "repost"} {
			r := newRig(t, "sorceress")
			ids := r.put("gcs", 5, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
			r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
			d := r.desk()
			d.Observe(true)
			d.crash = func(s string) bool { return s == step }
			o, err := d.Combine(ctx, Request{IDs: ids[:3], Key: "c"})
			if !errors.Is(err, ErrPending) || !o.active() {
				t.Fatalf("%s: crash answered %v %+v", step, err, o)
			}
			r.restart()
			d = r.desk()
			if via == "resume" {
				o = d.Resume(ctx)
			} else {
				o, err = d.Combine(ctx, Request{IDs: ids[:3], Key: "c"})
				if err != nil {
					t.Fatalf("%s %s: %v", step, via, err)
				}
			}
			if o == nil || o.State != Done {
				t.Fatalf("%s %s: order %+v", step, via, o)
			}
			if r.live("gcs") != 2 || r.live("gfs") != 1 || len(r.outputs("vc-c")) != 1 {
				t.Fatalf("%s %s: chipped %d flawed %d outputs %d", step, via, r.live("gcs"), r.live("gfs"), len(r.outputs("vc-c")))
			}
			if d.Resume(ctx) != nil {
				t.Fatalf("%s %s: an order is still open", step, via)
			}
			if r.fake.CubeCalls > 2 {
				t.Fatalf("%s %s: the fork was asked %d times", step, via, r.fake.CubeCalls)
			}
			r.noHolds()
		}
	}
}
