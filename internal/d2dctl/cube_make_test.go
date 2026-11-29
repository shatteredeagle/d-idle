package d2dctl_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
)

// gfrReply is the answer the fork's tests/test_cube_make printed for three chipped rubies (V, worker host 2026-11-29).
const gfrReply = "cube row=0 det=1 n=1 consumed=0,1,2\n" +
	"#0 raw=4a4d1000a0006500007866260702 norm=4a4d1000a0006500007a66260702 code=gfr q=2 ilvl=1 uid=0 id'd=1 eth=0 sock=0 def=-1 dur=0/0 qty=-1 pre=0 suf=0 rare=0,0 aff=0.0.0.0.0.0. set=-1 uniq=-1 rw=-1 nprops=0 props= children=0\n" +
	"ok\n"

const chipped = "4a4d1000a0006500007a66630702"

func cubeClient(t *testing.T, replies ...string) (*d2dctl.Client, func() []string) {
	t.Helper()
	path, lines := payServer(t, replies...)
	c := d2dctl.New(path, d2dctl.Options{Timeout: 2 * time.Second})
	t.Cleanup(func() { c.Close() })
	return c, lines
}

func TestCubeMakeDeterministic(t *testing.T) {
	c, lines := cubeClient(t, gfrReply)
	res, err := c.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{chipped, chipped, chipped}, CubeOwned: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Deterministic || res.CannotYet() || res.Row != 0 || len(res.Out) != 1 || res.Out[0].Code != "gfr" || res.Out[0].Quality != 2 {
		t.Fatalf("%+v", res)
	}
	if res.Out[0].Norm != "4a4d1000a0006500007a66260702" || len(res.Consumed) != 3 || res.Consumed[2] != 2 {
		t.Fatalf("%+v", res)
	}
	if got := lines(); len(got) != 1 || got[0] != "cube make owned=1 "+strings.Repeat(chipped+" ", 2)+chipped {
		t.Fatalf("sent %q", got)
	}
}

func TestCubeMakeNotDeterministic(t *testing.T) {
	c, _ := cubeClient(t, "cube row=6 det=0 why=random consumed=0,1\nok\n")
	res, err := c.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{chipped, chipped}, CubeOwned: true})
	if err != nil || !res.CannotYet() || res.Why != "random" || len(res.Out) != 0 || res.Row != 6 {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestCubeMakeRefusals(t *testing.T) {
	c, lines := cubeClient(t, "err norecipe nothing happens\n", "err nogame not in a game: give clvl= and diff=\n", "err unknown verb cube\n")
	// Not owned: refused here, the fork is never asked (it transmutes without a Cube in the pack).
	if _, err := c.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{chipped}}); !errors.Is(err, d2dctl.ErrCubeNotOwned) {
		t.Fatalf("not owned: %v", err)
	}
	if len(lines()) != 0 {
		t.Fatal("asked the fork without a cube")
	}
	req := d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true}
	if _, err := c.CubeMake(context.Background(), req); !errors.Is(err, d2dctl.ErrCubeNoRecipe) {
		t.Fatalf("norecipe: %v", err)
	}
	if _, err := c.CubeMake(context.Background(), req); !errors.Is(err, d2dctl.ErrVaultState) {
		t.Fatalf("nogame: %v", err)
	}
	if _, err := c.CubeMake(context.Background(), req); !errors.Is(err, d2dctl.ErrVaultUnsupported) {
		t.Fatalf("older fork: %v", err)
	}
	for _, bad := range []d2dctl.CubeRequest{
		{CubeOwned: true},
		{Inputs: []string{"zz"}, CubeOwned: true},
		{Inputs: make([]string, d2dctl.MaxCubeInputs+1), CubeOwned: true},
	} {
		if _, err := c.CubeMake(context.Background(), bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if len(lines()) != 3 {
		t.Fatalf("bad requests reached the fork: %q", lines())
	}
}

func TestCubeLineLevels(t *testing.T) {
	for _, tc := range []struct {
		req  d2dctl.CubeRequest
		want string
	}{
		{d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true}, "cube make owned=1 " + chipped},
		{d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true, CLvl: 30}, "cube make owned=1 clvl=30 diff=0 " + chipped},
		{d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true, Diff: 2}, "cube make owned=1 diff=2 " + chipped},
		{d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true, CLvl: 9, Diff: -1}, "cube make owned=1 clvl=9 " + chipped},
	} {
		if got, err := d2dctl.CubeLine(tc.req); err != nil || got != tc.want {
			t.Fatalf("%+v: %q %v", tc.req, got, err)
		}
	}
}

func TestParseCubeReplyShapes(t *testing.T) {
	for _, bad := range [][]string{
		nil,
		{"cube row=x det=1"},
		{"cube row=0 det=1 n=2 consumed=0", "#0 raw=aa norm=aa code=gfr"},
		{"cube row=0 det=0 why=random", "#0 raw=aa norm=aa code=gfr"},
		{"#0 raw=aa norm=aa code=gfr", "cube row=0 det=1 n=1"},
		{"cube row=0 det=1 n=1 consumed=a", "#0 raw=aa norm=aa code=gfr"},
	} {
		if _, err := d2dctl.ParseCubeReply(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestVaultFakeCubeMake(t *testing.T) {
	f := d2dctl.NewVaultFake("Paladin")
	rune1, rune2 := "4a4d1000a000650000723031a0", "4a4d1000a000650000723032a0"
	out := d2dctl.VaultRecord{Raw: rune2, Norm: rune2, Code: "r02", Quality: 2}
	f.Cube = map[string]d2dctl.CubeResult{
		d2dctl.CubeKey([]string{rune1, rune1, rune1}): {Deterministic: true, Row: 5, Out: []d2dctl.VaultRecord{out}},
		d2dctl.CubeKey([]string{rune1, chipped}):      {Why: "random", Row: 6, Out: []d2dctl.VaultRecord{out}},
	}
	f.Carried = []d2dctl.FakeCarried{{Rec: d2dctl.VaultRecord{UnitID: 7, Norm: rune1, Code: "r01"}, Where: d2dctl.FakeStash}}
	var api d2dctl.CubeMaker = f
	res, err := api.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{rune1, rune1, rune1}, CubeOwned: true})
	if err != nil || !res.Deterministic || len(res.Out) != 1 || res.Out[0].Code != "r02" || len(res.Consumed) != 3 {
		t.Fatalf("%+v %v", res, err)
	}
	// The order of the inputs does not pick the row; a random row carries no output.
	res, err = api.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{chipped, rune1}, CubeOwned: true})
	if err != nil || !res.CannotYet() || len(res.Out) != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if _, err := api.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{rune1}, CubeOwned: true}); !errors.Is(err, d2dctl.ErrCubeNoRecipe) {
		t.Fatalf("norecipe: %v", err)
	}
	if _, err := api.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{rune1, rune1, rune1}}); !errors.Is(err, d2dctl.ErrCubeNotOwned) {
		t.Fatalf("not owned: %v", err)
	}
	f.NoGame = true
	if _, err := api.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{rune1, rune1, rune1}, CubeOwned: true}); !errors.Is(err, d2dctl.ErrVaultState) {
		t.Fatalf("nogame: %v", err)
	}
	if _, err := api.CubeMake(context.Background(), d2dctl.CubeRequest{Inputs: []string{rune1, rune1, rune1}, CubeOwned: true, CLvl: 12}); err != nil {
		t.Fatalf("clvl outside a game: %v", err)
	}
	if f.CubeCalls != 4 || len(f.Carried) != 1 || f.Carried[0].Rec.UnitID != 7 {
		t.Fatalf("calls %d, carried %+v: the cube must read only", f.CubeCalls, f.Carried)
	}
	if !d2dctl.VaultCapsOf([]string{d2dctl.CapCubeMake}).Cube || d2dctl.VaultCapsOf(nil).Cube {
		t.Fatal("caps")
	}
}
