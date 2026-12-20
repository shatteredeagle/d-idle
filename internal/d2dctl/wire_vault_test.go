package d2dctl_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
)

const hex11 = "aabbccdd11"

func TestWireVaultFileShape(t *testing.T) {
	blocks, order := loadWireFile(t, "vault.txt")
	wireStatus(t, "vault.txt", blocks, order)
	for _, n := range []string{"ground-full", "ground-take", "item-full", "item-vault", "item-create-stash", "vault-stats", "item-decode",
		"pay-ok", "pay-lockstep", "credit-ok", "item-price", "respec-stats", "respecgold-ok", "equipdirect", "unequipdirect", "wearset",
		"equipdirect-lockstep", "cube-make"} {
		if _, ok := blocks[n]; !ok {
			t.Errorf("block %s missing", n)
		}
	}
	// every verb of verb-map families 13, 14, 15 and 18 is covered by a request
	covered := map[string]bool{}
	for _, b := range blocks {
		f := strings.Fields(b.req)
		if len(f) > 1 {
			covered[f[0]+" "+f[1]] = true
		}
	}
	for _, v := range []string{"ground full", "ground take", "item full", "item vault", "item create", "item decode", "vault stats",
		"debug paygold", "debug creditgold", "debug respecgold", "item price", "debug respec", "item equipdirect", "item unequipdirect",
		"item wearset", "cube make"} {
		if !covered[v] {
			t.Errorf("verb %q has no block", v)
		}
	}
}

// vcode is how a vault error is compared across the client and a fake: the refusal code, or the error's own text.
func vcode(err error) string {
	var vr *d2dctl.VaultRefused
	switch {
	case err == nil:
		return ""
	case errors.As(err, &vr):
		return vr.Code
	case errors.Is(err, d2dctl.ErrVaultUnsupported):
		return "unsupported"
	}
	return err.Error()
}

func sumRecs(rs []d2dctl.VaultRecord) string {
	var p []string
	for _, r := range rs {
		s := fmt.Sprintf("%d:%s", r.UnitID, r.Code)
		if r.HasPos {
			s += fmt.Sprintf("@%.1f,%.1f", r.X, r.Y)
		}
		p = append(p, s)
	}
	return strings.Join(p, ";")
}

func floorRec(unit int) d2dctl.VaultRecord {
	r := d2dctl.FakeRecord(unit, "lsd", 6, 30, "wire")
	r.X, r.Y = 45.5, 30.5
	return r
}

// vaultOp is one exchange both the real client (replaying the golden block) and VaultFake (set up to be in the state the
// block describes) must answer the same way: the same summary, or the same refusal code.
type vaultOp struct {
	block string
	setup func(f *d2dctl.VaultFake)
	call  func(api d2dctl.VaultAPI) (string, error)
	// clientOnly: the fake has no such state (a codec version, an older fork): only the client side is asserted.
	clientOnly bool
}

func TestWireVaultFakeAgreesWithGolden(t *testing.T) {
	blocks, _ := loadWireFile(t, "vault.txt")
	ctx := context.Background()
	carried := func(unit int, where string) func(f *d2dctl.VaultFake) {
		return func(f *d2dctl.VaultFake) {
			f.Carried = append(f.Carried, d2dctl.FakeCarried{Rec: d2dctl.FakeRecord(unit, "lsd", 6, 30, "wire"), Where: where})
		}
	}
	two := func(f *d2dctl.VaultFake) { f.Floor = []d2dctl.VaultRecord{floorRec(12), floorRec(13)} }
	recs := func(rs []d2dctl.VaultRecord, err error) (string, error) { return sumRecs(rs), err }
	one := func(r d2dctl.VaultRecord, err error) (string, error) { return sumRecs([]d2dctl.VaultRecord{r}), err }
	create := func(o d2dctl.CreateOpts, h string) func(api d2dctl.VaultAPI) (string, error) {
		return func(api d2dctl.VaultAPI) (string, error) {
			r, err := api.ItemCreate(ctx, h, o)
			return fmt.Sprintf("id>100:%v at %d,%d", r.ID > 100, r.Col, r.Row), err
		}
	}
	fakeHex := hexOf(d2dctl.FakeRecord(0, "lsd", 6, 30, "wire"))
	makeCreate := func(block string, o d2dctl.CreateOpts, setup func(f *d2dctl.VaultFake)) vaultOp {
		// the real client sends the golden's own hex; the fake only takes bytes it made itself
		h := strings.Fields(blocks[block].req)[2]
		return vaultOp{block: block, setup: setup, call: func(api d2dctl.VaultAPI) (string, error) {
			if _, ok := api.(*d2dctl.VaultFake); ok {
				h = fakeHex
			}
			return create(o, h)(api)
		}}
	}
	ops := []vaultOp{
		{block: "ground-full", setup: two, call: func(a d2dctl.VaultAPI) (string, error) { return recs(a.GroundFull(ctx, -1)) }},
		{block: "ground-full-one", setup: two, call: func(a d2dctl.VaultAPI) (string, error) { return recs(a.GroundFull(ctx, 12)) }},
		{block: "ground-take", setup: two, call: func(a d2dctl.VaultAPI) (string, error) { return one(a.GroundTake(ctx, 12)) }},
		{block: "ground-take-noitem", setup: two, call: func(a d2dctl.VaultAPI) (string, error) { return one(a.GroundTake(ctx, 99)) }},
		{block: "item-full", setup: carried(12, d2dctl.FakeStash), call: func(a d2dctl.VaultAPI) (string, error) { return recs(a.ItemFull(ctx, -1)) }},
		{block: "item-vault", setup: carried(12, d2dctl.FakeStash), call: func(a d2dctl.VaultAPI) (string, error) { return one(a.ItemVault(ctx, 12)) }},
		{block: "item-vault-worn", setup: carried(7, d2dctl.FakeWorn), call: func(a d2dctl.VaultAPI) (string, error) { return one(a.ItemVault(ctx, 7)) }},
		makeCreate("item-create-stash", d2dctl.CreateOpts{}, nil),
		makeCreate("item-create-pack", d2dctl.CreateOpts{Pack: true, Fixed: true, Col: 3, Row: 1, Key: "k-1"}, nil),
		makeCreate("item-create-nospace", d2dctl.CreateOpts{}, func(f *d2dctl.VaultFake) { f.StashRows = 0 }),
		makeCreate("item-create-state", d2dctl.CreateOpts{}, func(f *d2dctl.VaultFake) { f.Dead = true }),
		makeCreate("item-create-off", d2dctl.CreateOpts{}, func(f *d2dctl.VaultFake) { f.FlagOff = true }),
		makeCreate("item-create-nogame", d2dctl.CreateOpts{}, func(f *d2dctl.VaultFake) { f.NoGame = true }),
		{block: "vault-stats", setup: func(f *d2dctl.VaultFake) { f.Stats = d2dctl.VaultStats{Creates: 3, Takes: 2, Vaults: 1} },
			call: func(a d2dctl.VaultAPI) (string, error) {
				s, err := a.VaultStats(ctx)
				return fmt.Sprintf("%+v", s), err
			}},
	}
	for _, op := range ops {
		t.Run(op.block, func(t *testing.T) {
			b := blocks[op.block]
			var got string
			var gerr error
			onWire(t, b, func(c *d2dctl.Client) { got, gerr = op.call(c) })
			f := d2dctl.NewVaultFake("Sorceress")
			if op.setup != nil {
				op.setup(f)
			}
			want, werr := op.call(f)
			if vcode(gerr) != vcode(werr) {
				t.Fatalf("refusal: the golden says %q (%v), the fake says %q (%v)", vcode(gerr), gerr, vcode(werr), werr)
			}
			if gerr == nil && got != want {
				t.Fatalf("result: the golden gives %q, the fake gives %q", got, want)
			}
		})
	}
	t.Run("refusals only the client has: a codec version and an older fork", func(t *testing.T) {
		for _, n := range []string{"item-create-version", "item-create-unknown", "item-create-dup", "item-create-parse"} {
			b := blocks[n]
			onWire(t, b, func(c *d2dctl.Client) {
				_, err := c.ItemCreate(ctx, strings.Fields(b.req)[2], d2dctl.CreateOpts{})
				want := map[string]error{"item-create-version": d2dctl.ErrVaultVersion, "item-create-unknown": d2dctl.ErrVaultUnsupported,
					"item-create-dup": d2dctl.ErrVaultDup, "item-create-parse": d2dctl.ErrBadHex}[n]
				if !errors.Is(err, want) {
					t.Fatalf("%s: %v, want %v", n, err, want)
				}
			})
		}
		// the fake does answer a duplicate key and bad bytes the same way
		f := d2dctl.NewVaultFake("Sorceress")
		if _, err := f.ItemCreate(ctx, fakeHex, d2dctl.CreateOpts{Key: "k"}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.ItemCreate(ctx, fakeHex, d2dctl.CreateOpts{Key: "k"}); !errors.Is(err, d2dctl.ErrVaultDup) {
			t.Fatalf("dup: %v", err)
		}
		if _, err := f.ItemCreate(ctx, "aabbccdd99", d2dctl.CreateOpts{}); !errors.Is(err, d2dctl.ErrBadHex) {
			t.Fatalf("parse: %v", err)
		}
	})
	t.Run("caps", func(t *testing.T) {
		onWire(t, blocks["caps-vault"], func(c *d2dctl.Client) {
			vc, err := c.VaultCaps(ctx)
			if err != nil || !vc.Complete() || !vc.PayGold || !vc.CreditGold || !vc.Price || !vc.Decode || !vc.Cube {
				t.Fatalf("%+v %v", vc, err)
			}
		})
		onWire(t, blocks["caps-vault-off"], func(c *d2dctl.Client) {
			vc, err := c.VaultCaps(ctx)
			if err != nil || vc != (d2dctl.VaultCaps{}) {
				t.Fatalf("an older fork lists nothing: %+v %v", vc, err)
			}
		})
		if vc, _ := d2dctl.NewVaultFake("x").VaultCaps(ctx); !vc.Complete() {
			t.Fatalf("the fake lists every keep verb: %+v", vc)
		}
	})
	t.Run("the fake's own line parses back as the golden line does", func(t *testing.T) {
		golden, err := d2dctl.ParseVaultLine(blocks["ground-full-one"].reply[0])
		if err != nil {
			t.Fatal(err)
		}
		round, err := d2dctl.ParseVaultLine(d2dctl.FormatVaultLine(golden))
		if err != nil {
			t.Fatal(err)
		}
		golden.Raw, round.Raw = "", ""
		if fmt.Sprintf("%+v", golden) != fmt.Sprintf("%+v", round) {
			t.Fatalf("golden %+v\nround  %+v", golden, round)
		}
		ff := d2dctl.NewVaultFake("x")
		ff.Floor = []d2dctl.VaultRecord{floorRec(12)}
		floor, _ := ff.GroundFull(context.Background(), 12)
		fr, err := d2dctl.ParseVaultLine(d2dctl.FormatVaultLine(floor[0]))
		if err != nil || fr.UnitID != 12 || fr.Code != "lsd" || !fr.HasPos || fr.X != 45.5 {
			t.Fatalf("the fake's line %+v %v", fr, err)
		}
	})
	t.Run("a record with no unit id is read and dropped", func(t *testing.T) {
		onWire(t, blocks["item-full-nounit"], func(c *d2dctl.Client) {
			rs, err := c.ItemFull(ctx, -1)
			if err != nil || len(rs) != 1 || rs[0].UnitID != 12 {
				t.Fatalf("%v %v", sumRecs(rs), err)
			}
		})
	})
}

func hexOf(r d2dctl.VaultRecord) string { return r.Norm }

func TestWireVaultDecodePriceCube(t *testing.T) {
	blocks, _ := loadWireFile(t, "vault.txt")
	ctx := context.Background()
	t.Run("decode", func(t *testing.T) {
		onWire(t, blocks["item-decode"], func(c *d2dctl.Client) {
			r, err := c.ItemDecode(ctx, hex11)
			if err != nil || r.Code != "wsp" || !r.Identified || r.Props != "7:0:20;93:0:10;" || r.Norm != hex11 {
				t.Fatalf("%+v %v", r, err)
			}
			f := d2dctl.NewVaultFake("x")
			f.Bytes = map[string]d2dctl.VaultRecord{hex11: {Code: "wsp", Props: "7:0:20;93:0:10;"}}
			fr, err := f.ItemDecode(ctx, hex11)
			if err != nil || fr.Code != r.Code || fr.Props != r.Props || fr.Identified != r.Identified {
				t.Fatalf("the fake %+v %v", fr, err)
			}
		})
		onWire(t, blocks["item-decode-parse"], func(c *d2dctl.Client) {
			if _, err := c.ItemDecode(ctx, "aabbccdd99"); !errors.Is(err, d2dctl.ErrBadHex) {
				t.Fatalf("%v", err)
			}
		})
	})
	t.Run("price", func(t *testing.T) {
		want := d2dctl.ItemPrice{Sell: 87, SellID: 530, Was: false, Npc: "Akara"}
		for _, n := range []string{"item-price", "item-price-npc"} {
			npc := ""
			if n == "item-price-npc" {
				npc = "Akara"
			}
			onWire(t, blocks[n], func(c *d2dctl.Client) {
				p, err := c.ItemPrice(ctx, hex11, npc)
				if err != nil || p != want {
					t.Fatalf("%s: %+v %v", n, p, err)
				}
			})
		}
		f := d2dctl.NewVaultFake("x")
		f.Prices = map[string]d2dctl.ItemPrice{hex11: want}
		if p, err := f.ItemPrice(ctx, hex11, ""); err != nil || p != want {
			t.Fatalf("the fake %+v %v", p, err)
		}
	})
	t.Run("cube make", func(t *testing.T) {
		chipped := strings.Fields(blocks["cube-make"].req)[3]
		req := d2dctl.CubeRequest{Inputs: []string{chipped, chipped, chipped}, CubeOwned: true}
		var got d2dctl.CubeResult
		onWire(t, blocks["cube-make"], func(c *d2dctl.Client) {
			var err error
			got, err = c.CubeMake(ctx, req)
			if err != nil || !got.Deterministic || got.Row != 0 || len(got.Out) != 1 || got.Out[0].Code != "gfr" || len(got.Consumed) != 3 {
				t.Fatalf("%+v %v", got, err)
			}
		})
		f := d2dctl.NewVaultFake("x")
		f.Cube = map[string]d2dctl.CubeResult{d2dctl.CubeKey(req.Inputs): {Row: 0, Deterministic: true, Out: got.Out, Consumed: []int{0, 1, 2}}}
		fr, err := f.CubeMake(ctx, req)
		if err != nil || fr.Row != got.Row || fr.Deterministic != got.Deterministic || len(fr.Out) != 1 || fmt.Sprint(fr.Consumed) != fmt.Sprint(got.Consumed) {
			t.Fatalf("the fake %+v %v", fr, err)
		}
		onWire(t, blocks["cube-make-clvl"], func(c *d2dctl.Client) {
			if _, err := c.CubeMake(ctx, d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true, CLvl: 30}); err != nil {
				t.Fatal(err)
			}
		})
		onWire(t, blocks["cube-make-random"], func(c *d2dctl.Client) {
			r, err := c.CubeMake(ctx, d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true})
			if err != nil || r.Deterministic || !r.CannotYet() || r.Why != "random" || len(r.Out) != 0 {
				t.Fatalf("%+v %v", r, err)
			}
		})
		for name, want := range map[string]error{"cube-make-norecipe": d2dctl.ErrCubeNoRecipe, "cube-make-nogame": nil, "cube-make-unknown": d2dctl.ErrVaultUnsupported} {
			onWire(t, blocks[name], func(c *d2dctl.Client) {
				_, err := c.CubeMake(ctx, d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true})
				if err == nil || (want != nil && !errors.Is(err, want)) {
					t.Fatalf("%s: %v, want %v", name, err, want)
				}
			})
		}
		// the fake refuses the same two cases and never sends: no cube owned, and no recipe for the inputs
		if _, err := f.CubeMake(ctx, d2dctl.CubeRequest{Inputs: []string{chipped}}); !errors.Is(err, d2dctl.ErrCubeNotOwned) {
			t.Fatalf("not owned: %v", err)
		}
		if _, err := f.CubeMake(ctx, d2dctl.CubeRequest{Inputs: []string{chipped}, CubeOwned: true}); !errors.Is(err, d2dctl.ErrCubeNoRecipe) {
			t.Fatalf("no recipe: %v", err)
		}
	})
}

func vaultPay(t *testing.T, srv *replay, measured bool) (*d2dctl.Pay, *cheat.Ledger) {
	t.Helper()
	led := cheat.NewLedger(filepath.Join(t.TempDir(), "cheats.jsonl"))
	return &d2dctl.Pay{C: wireClient(srv), Ledger: led, Actor: "bot:vault", Instance: "i0", Character: "Hero", Measured: func() bool { return measured }}, led
}

func TestWireVaultGold(t *testing.T) {
	blocks, _ := loadWireFile(t, "vault.txt")
	ctx := context.Background()
	t.Run("paygold and its fake", func(t *testing.T) {
		srv := serveReplay(t, blocks["pay-ok"], blocks["pay-already"])
		p, led := vaultPay(t, srv, false)
		a, err := p.PayGold(ctx, 5800, "g-1")
		if err != nil {
			t.Fatal(err)
		}
		b, err := p.PayGold(ctx, 5800, "g-1")
		if err != nil {
			t.Fatal(err)
		}
		if got := srv.requests(t, p.C); strings.Join(got, "|") != "debug paygold 5800 g-1|debug paygold 5800 g-1" {
			t.Fatalf("requests %q", got)
		}
		f := &d2dctl.PayFake{Stash: 7200}
		fa, _ := f.PayGold(ctx, 5800, "g-1")
		fb, _ := f.PayGold(ctx, 5800, "g-1")
		if a != fa || b != fb || a.Paid != 5800 || a.StashAfter != 1400 || !b.Already || b.Paid != 0 {
			t.Fatalf("golden %+v %+v, fake %+v %+v", a, b, fa, fb)
		}
		if es, err := led.List(cheat.Filter{Kind: d2dctl.KindD2DDebug}); err != nil || len(es) != 4 || es[0].Success || !es[1].Success {
			t.Fatalf("ledger before and after each verb: %v %+v", err, es)
		}
	})
	refusals := []struct {
		block string
		amt   int
		want  error
		fake  func(f *d2dctl.PayFake)
	}{
		{"pay-off", 5, d2dctl.ErrPayOff, func(f *d2dctl.PayFake) { f.FlagOff = true }},
		{"pay-lockstep", 5, d2dctl.ErrPayMeasured, func(f *d2dctl.PayFake) { f.Measured = true }},
		{"pay-short", 9000, d2dctl.ErrPayShort, func(f *d2dctl.PayFake) { f.Stash = 10 }},
		{"pay-amount", 5, d2dctl.ErrPayAmount, func(f *d2dctl.PayFake) {}},
	}
	for _, r := range refusals {
		t.Run(r.block, func(t *testing.T) {
			b := blocks[r.block]
			srv := serveReplay(t, b)
			p, led := vaultPay(t, srv, false)
			_, err := p.PayGold(ctx, r.amt, "g-9")
			if !errors.Is(err, r.want) {
				t.Fatalf("%v, want %v", err, r.want)
			}
			if got := srv.requests(t, p.C); len(got) != 1 || got[0] != fmt.Sprintf("debug paygold %d g-9", r.amt) {
				t.Fatalf("requests %q", got)
			}
			if es, _ := led.List(cheat.Filter{}); len(es) != 2 || es[1].Success || es[1].Error == "" {
				t.Fatalf("a refusal is ledgered as failed: %+v", es)
			}
			f := &d2dctl.PayFake{Stash: 100}
			r.fake(f)
			amt := r.amt
			if r.block == "pay-amount" {
				amt = 0
			}
			if _, ferr := f.PayGold(ctx, amt, "g-9"); !errors.Is(ferr, r.want) {
				t.Fatalf("the fake says %v, the golden says %v", ferr, r.want)
			}
		})
	}
	t.Run("a measured run never sends", func(t *testing.T) {
		path, cleanup, err := fake.TempSocket()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
		ln, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		led := cheat.NewLedger(filepath.Join(t.TempDir(), "c.jsonl"))
		p := &d2dctl.Pay{C: d2dctl.New(path, d2dctl.Options{Timeout: time.Second}), Ledger: led, Actor: "a", Measured: func() bool { return true }}
		if _, err := p.PayGold(ctx, 5, "g-1"); !errors.Is(err, d2dctl.ErrPayMeasured) {
			t.Fatal(err)
		}
		ln.(*net.UnixListener).SetDeadline(time.Now().Add(100 * time.Millisecond))
		if conn, err := ln.Accept(); err == nil {
			conn.Close()
			t.Fatal("a measured run reached the socket")
		}
	})
	t.Run("creditgold and its fake", func(t *testing.T) {
		srv := serveReplay(t, blocks["credit-ok"], blocks["credit-already"])
		p, _ := vaultPay(t, srv, false)
		a, err := p.CreditGold(ctx, 600, "s-1", 3)
		if err != nil {
			t.Fatal(err)
		}
		b, err := p.CreditGold(ctx, 600, "s-1", 3)
		if err != nil {
			t.Fatal(err)
		}
		if got := srv.requests(t, p.C); strings.Join(got, "|") != "debug creditgold 600 s-1|debug creditgold 600 s-1" {
			t.Fatalf("requests %q", got)
		}
		f := &d2dctl.PayFake{Stash: 1000}
		fa, _ := f.CreditGold(ctx, 600, "s-1", 3)
		fb, _ := f.CreditGold(ctx, 600, "s-1", 3)
		if a != fa || b != fb || a.Room != 2498400 || !b.Already {
			t.Fatalf("golden %+v %+v, fake %+v %+v", a, b, fa, fb)
		}
	})
	t.Run("creditgold refusals", func(t *testing.T) {
		for name, tc := range map[string]struct {
			amt  int
			want error
			fake func(f *d2dctl.PayFake)
		}{
			"credit-room":     {9000, d2dctl.ErrCreditRoom, func(f *d2dctl.PayFake) { f.Stash = d2dctl.StashLimit - 10 }},
			"credit-lockstep": {600, d2dctl.ErrPayMeasured, func(f *d2dctl.PayFake) { f.Measured = true }},
		} {
			b := blocks[name]
			srv := serveReplay(t, b)
			p, _ := vaultPay(t, srv, false)
			order := strings.Fields(b.req)[3]
			if _, err := p.CreditGold(ctx, tc.amt, order, 1); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
			srv.requests(t, p.C)
			f := &d2dctl.PayFake{Stash: 1000}
			tc.fake(f)
			if _, err := f.CreditGold(ctx, tc.amt, order, 1); !errors.Is(err, tc.want) {
				t.Fatalf("%s: the fake says %v", name, err)
			}
		}
	})
}

func TestWireVaultRespec(t *testing.T) {
	blocks, _ := loadWireFile(t, "vault.txt")
	ctx := context.Background()
	respec := func(srv *replay) *d2dctl.RespecVerb {
		return &d2dctl.RespecVerb{C: wireClient(srv), Ledger: cheat.NewLedger(filepath.Join(t.TempDir(), "c.jsonl")), Actor: "bot:respec", Measured: func() bool { return false }}
	}
	t.Run("the recorded reply", func(t *testing.T) {
		srv := serveReplay(t, blocks["respec-stats"])
		v := respec(srv)
		r, err := v.Respec(ctx, "stats")
		if err != nil || r.Scope != "stats" || r.GameBehaviour || r.TokenBefore != "open" || r.TokenAfter != "used" || r.WordBefore != 8194 || r.WordAfter != 8193 ||
			r.Before.Str != 25 || r.After.StatPts != 15 {
			t.Fatalf("%+v %v", r, err)
		}
		if got := srv.requests(t, v.C); len(got) != 1 || got[0] != "debug respec stats" {
			t.Fatalf("requests %q", got)
		}
		f := &d2dctl.RespecFake{Token: "open", Pts: r.Before, Base: d2dctl.RespecPoints{Str: 25, Ene: 15, Dex: 20, Vit: 25}}
		fr, err := f.Respec(ctx, "stats")
		if err != nil || fr.Scope != r.Scope || fr.GameBehaviour != r.GameBehaviour || fr.TokenBefore != r.TokenBefore || fr.TokenAfter != r.TokenAfter ||
			fr.After.StatPts != r.After.StatPts || fr.After.Vit != r.After.Vit {
			t.Fatalf("golden %+v\nfake   %+v %v", r, fr, err)
		}
	})
	for name, tc := range map[string]struct {
		scope string
		want  error
		fake  *d2dctl.RespecFake
	}{
		"respec-notoken":  {"both", d2dctl.ErrRespecNoToken, &d2dctl.RespecFake{Token: "used"}},
		"respec-off":      {"stats", d2dctl.ErrRespecOff, &d2dctl.RespecFake{FlagOff: true}},
		"respec-measured": {"stats", d2dctl.ErrRespecMeasured, &d2dctl.RespecFake{Measured: true}},
		"respec-scope":    {"stats", d2dctl.ErrRespecScope, &d2dctl.RespecFake{Token: "open"}},
	} {
		t.Run(name, func(t *testing.T) {
			srv := serveReplay(t, blocks[name])
			v := respec(srv)
			if _, err := v.Respec(ctx, tc.scope); !errors.Is(err, tc.want) {
				t.Fatalf("%v, want %v", err, tc.want)
			}
			srv.requests(t, v.C)
			scope := tc.scope
			if name == "respec-scope" {
				scope = "nonsense"
			}
			if _, err := tc.fake.Respec(ctx, scope); !errors.Is(err, tc.want) {
				t.Fatalf("the fake says %v", err)
			}
		})
	}
	gold := func(srv *replay) *d2dctl.RespecGoldVerb {
		return &d2dctl.RespecGoldVerb{C: wireClient(srv), Ledger: cheat.NewLedger(filepath.Join(t.TempDir(), "c.jsonl")), Actor: "bot:respec", Measured: func() bool { return false }}
	}
	t.Run("respecgold", func(t *testing.T) {
		srv := serveReplay(t, blocks["respecgold-ok"])
		v := gold(srv)
		r, err := v.RespecGold(ctx, "plan-1")
		if err != nil || r.Order != "plan-1" || r.TokenTouched || r.Before.SkillLevels != 12 || r.After.SkillPts != 12 || r.After.SkillLevels != 0 {
			t.Fatalf("%+v %v", r, err)
		}
		if got := srv.requests(t, v.C); len(got) != 1 || got[0] != "debug respecgold plan-1" {
			t.Fatalf("requests %q", got)
		}
		f := &d2dctl.RespecGoldFake{Paid: map[string]bool{"plan-1": true}, Pts: r.Before, Base: r.After}
		fr, err := f.RespecGold(ctx, "plan-1")
		if err != nil || fr.Order != r.Order || fr.TokenTouched != r.TokenTouched || fr.After.SkillPts != r.After.SkillPts || fr.After.SkillLevels != r.After.SkillLevels {
			t.Fatalf("the fake %+v %v", fr, err)
		}
	})
	for name, tc := range map[string]struct {
		order string
		want  error
		fake  *d2dctl.RespecGoldFake
	}{
		"respecgold-notpaid":  {"plan-2", d2dctl.ErrRespecGoldNotPaid, &d2dctl.RespecGoldFake{}},
		"respecgold-used":     {"plan-3", d2dctl.ErrRespecGoldUsed, nil},
		"respecgold-off":      {"plan-4", d2dctl.ErrRespecGoldOff, &d2dctl.RespecGoldFake{FlagOff: true}},
		"respecgold-measured": {"plan-5", d2dctl.ErrRespecGoldMeasured, &d2dctl.RespecGoldFake{Measured: true}},
	} {
		t.Run(name, func(t *testing.T) {
			srv := serveReplay(t, blocks[name])
			v := gold(srv)
			if _, err := v.RespecGold(ctx, tc.order); !errors.Is(err, tc.want) {
				t.Fatalf("%v, want %v", err, tc.want)
			}
			srv.requests(t, v.C)
			f := tc.fake
			if f == nil { // an order that was reset already
				f = &d2dctl.RespecGoldFake{Paid: map[string]bool{tc.order: true}}
				f.RespecGold(ctx, tc.order)
			}
			if _, err := f.RespecGold(ctx, tc.order); !errors.Is(err, tc.want) {
				t.Fatalf("the fake says %v", err)
			}
		})
	}
}

func TestWireVaultDirectEquip(t *testing.T) {
	blocks, _ := loadWireFile(t, "vault.txt")
	ctx := context.Background()
	direct := func(srv *replay, measured bool) (*d2dctl.DirectEquip, *cheat.Ledger) {
		led := cheat.NewLedger(filepath.Join(t.TempDir(), "c.jsonl"))
		return &d2dctl.DirectEquip{C: wireClient(srv), Ledger: led, Actor: "bot:vault", Measured: func() bool { return measured }}, led
	}
	t.Run("equipdirect", func(t *testing.T) {
		srv := serveReplay(t, blocks["equipdirect"], blocks["equipdirect-empty"], blocks["unequipdirect"])
		d, led := direct(srv, false)
		r, err := d.EquipDirect(ctx, hex11, "torso", "o-1")
		if err != nil || !r.OK || r.Unit != 7 || r.Slot != "torso" || strings.Join(r.Removed, ",") != "aa11,bb22" {
			t.Fatalf("%+v %v", r, err)
		}
		if r, err := d.EquipDirect(ctx, hex11, "torso", "o-2"); err != nil || r.Unit != 8 || len(r.Removed) != 0 {
			t.Fatalf("nothing came off: %+v %v", r, err)
		}
		u, err := d.UnequipDirect(ctx, "torso", "o-3")
		if err != nil || !u.OK || u.Unit != 9 || len(u.Removed) != 1 || u.Removed[0] != "cc33" {
			t.Fatalf("%+v %v", u, err)
		}
		want := "item equipdirect aabbccdd11 3 identified=1|item equipdirect aabbccdd11 3 identified=1|item unequipdirect 3"
		if got := srv.requests(t, d.C); strings.Join(got, "|") != want {
			t.Fatalf("requests %q", got)
		}
		if es, err := led.List(cheat.Filter{Kind: d2dctl.KindD2DDebug}); err != nil || len(es) != 6 || es[0].Success || !es[1].Success {
			t.Fatalf("ledger %v %d", err, len(es))
		}
	})
	t.Run("wearset", func(t *testing.T) {
		srv := serveReplay(t, blocks["wearset"])
		d, _ := direct(srv, false)
		res, err := d.WearSet(ctx, []d2dctl.DirectPiece{{Hex: "aabbccdd11", Slot: "torso"}, {Hex: "aabbccdd22", Slot: "rhand"}}, "o-4")
		if err != nil || len(res) != 2 || !res[0].OK || res[0].Unit != 11 || strings.Join(res[0].Removed, ",") != "dd" ||
			res[1].OK || res[1].Code != "level" || res[1].Why != "needs level 30 ok really" || res[1].Slot != "rhand" {
			t.Fatalf("%+v %v", res, err)
		}
		if got := srv.requests(t, d.C); len(got) != 1 || got[0] != "item wearset 3=aabbccdd11 4=aabbccdd22 identified=1" {
			t.Fatalf("requests %q", got)
		}
	})
	t.Run("refusals, and the fake's agreement", func(t *testing.T) {
		srv := serveReplay(t, blocks["equipdirect-level"])
		d, _ := direct(srv, false)
		_, err := d.EquipDirect(ctx, hex11, "torso", "o-5")
		var dr *d2dctl.DirectRefused
		if !errors.As(err, &dr) || dr.Code != "level" {
			t.Fatalf("%v", err)
		}
		srv.requests(t, d.C)
		f := &d2dctl.DirectFake{Rule: func(hex, slot string) *d2dctl.DirectRefused {
			return &d2dctl.DirectRefused{Code: "level", Why: "needs level 30"}
		}}
		if _, ferr := f.EquipDirect(ctx, hex11, "torso", "o-5"); !errors.As(ferr, &dr) || dr.Code != "level" {
			t.Fatalf("the fake says %v", ferr)
		}
		for name, tc := range map[string]struct {
			want error
			fake *d2dctl.DirectFake
		}{
			"equipdirect-lockstep": {d2dctl.ErrDirectMeasured, &d2dctl.DirectFake{Measured: true}},
			"equipdirect-off":      {d2dctl.ErrDirectOff, &d2dctl.DirectFake{FlagOff: true}},
		} {
			srv := serveReplay(t, blocks[name])
			d, _ := direct(srv, false)
			if _, err := d.EquipDirect(ctx, hex11, "torso", "o-6"); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v, want %v", name, err, tc.want)
			}
			srv.requests(t, d.C)
			if _, err := tc.fake.EquipDirect(ctx, hex11, "torso", "o-6"); !errors.Is(err, tc.want) {
				t.Fatalf("%s: the fake says %v", name, err)
			}
		}
		// a measured run is refused before anything is sent (no block is replayed: the listener sees no connection)
		path, cleanup, err := fake.TempSocket()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
		ln, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		dm := &d2dctl.DirectEquip{C: d2dctl.New(path, d2dctl.Options{Timeout: time.Second}), Ledger: cheat.NewLedger(filepath.Join(t.TempDir(), "c.jsonl")), Actor: "a", Measured: func() bool { return true }}
		if _, err := dm.EquipDirect(ctx, hex11, "torso", "o-7"); !errors.Is(err, d2dctl.ErrDirectMeasured) {
			t.Fatal(err)
		}
		ln.(*net.UnixListener).SetDeadline(time.Now().Add(100 * time.Millisecond))
		if conn, err := ln.Accept(); err == nil {
			conn.Close()
			t.Fatal("a measured run reached the socket")
		}
	})
	t.Run("caps and the mercenary half", func(t *testing.T) {
		srv := serveReplay(t, blocks["caps-direct"], blocks["caps-direct"], blocks["merc-equip-direct"])
		d, _ := direct(srv, false)
		if ok, err := d.DirectCaps(ctx); err != nil || !ok {
			t.Fatalf("caps %v %v", ok, err)
		}
		if ok, err := d.MercDirectCaps(ctx); err != nil || !ok {
			t.Fatalf("merc caps %v %v", ok, err)
		}
		if r, err := d.MercEquipDirect(ctx, 5, "o-8"); err != nil || r.Slot != 1 || r.Displaced != -1 {
			t.Fatalf("%+v %v", r, err)
		}
		if got := srv.requests(t, d.C); strings.Join(got, "|") != "caps|caps|item merc-equip 5" {
			t.Fatalf("requests %q", got)
		}
		srv = serveReplay(t, blocks["caps-vault-off"])
		d, _ = direct(srv, false)
		if ok, err := d.DirectCaps(ctx); err != nil || ok {
			t.Fatalf("an older image has no direct verbs: %v %v", ok, err)
		}
		srv.requests(t, d.C)
	})
}
