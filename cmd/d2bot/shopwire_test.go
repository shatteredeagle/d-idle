package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultkeep"
)

type fakeUpkeep struct {
	round   appetite.Costs
	reserve int
}

func (f fakeUpkeep) CycleCosts(*d2.Snapshot) appetite.Costs { return f.round }
func (f fakeUpkeep) BotReserve() int                        { return f.reserve }

type fakeShopPayer struct{ *d2dctl.PayFake }

func (p fakeShopPayer) Stash(context.Context) (int, error) { return p.PayFake.Stash, nil }

var heroSnap = &d2.Snapshot{Player: &d2.Player{Area: 1, Life: 50, MaxLife: 100}, Inventory: &d2.Inventory{}}

func TestShopUpkeepNeedsTownAndHero(t *testing.T) {
	up := shopUpkeep(func() upkeeper { return nil }, func() *d2.Snapshot { return heroSnap })
	if _, _, err := up(context.Background()); err == nil {
		t.Fatal("no town: the reserve is unknown and must refuse")
	}
	up = shopUpkeep(func() upkeeper { return fakeUpkeep{} }, func() *d2.Snapshot { return nil })
	if _, _, err := up(context.Background()); err == nil {
		t.Fatal("no snapshot: the reserve is unknown and must refuse")
	}
	up = shopUpkeep(func() upkeeper { return fakeUpkeep{appetite.Costs{Repair: 700, Shop: 300}, 250} }, func() *d2.Snapshot { return heroSnap })
	if c, r, err := up(context.Background()); err != nil || c.Repair != 700 || c.Shop != 300 || r != 250 {
		t.Fatalf("upkeep %+v %d %v", c, r, err)
	}
}

func TestShopPayKeepsTheRevealReason(t *testing.T) {
	p := &d2dctl.Pay{Actor: "bot:vault"}
	if sp := shopPay(p); sp.ReasonPrefix != d2dctl.ReasonShop || p.ReasonPrefix != "" || sp.Actor != p.Actor {
		t.Fatalf("shop pay %+v, reveal pay %+v", sp, p)
	}
}

// The wired shop end to end for two heroes (the shop is build neutral; two classes as the build rule asks): locked until the
// vaultshop row opens, the reserve kept, one paid tab, the journal next to the vault log, an open order resumed by the bot's
// vault step and reported by `ops vault check` until then.
func TestShopWire(t *testing.T) {
	for _, hero := range []string{"Sorcy", "Pally"} {
		t.Run(hero, func(t *testing.T) {
			root := t.TempDir()
			home := vaultHomeFor(root)
			home.setTabs(func() bool { return true })
			st, err := home.Open(hero)
			if err != nil {
				t.Fatal(err)
			}
			before := len(st.Tabs())
			tune := env.DefaultTuning()
			e := &env.Env{Tune: &tune}
			pf := &d2dctl.PayFake{Stash: 20000}
			var lines []string
			shop, err := newVaultShop(e, home, fakeShopPayer{pf}, func() upkeeper { return fakeUpkeep{appetite.Costs{Shop: 1000}, 500} },
				func() *d2.Snapshot { return heroSnap }, func() string { return hero }, nil)
			if err != nil {
				t.Fatal(err)
			}
			shop.Log = func(l string) { lines = append(lines, l) }
			open := false
			f := func() bool { return open }
			vaultShopRevealed.Store(&f)
			t.Cleanup(func() { vaultShopRevealed.Store(nil) })

			if v := shop.View(context.Background()); !v.Locked {
				t.Fatalf("before the vaultshop row: %+v", v)
			}
			open = true
			o, err := shop.Buy(context.Background(), vaultkeep.ShopRequest{Buy: vaultkeep.BuyTab, Key: "k1", Confirm: true})
			if err != nil || o.State != vaultkeep.ShopDone || len(st.Tabs()) != before+1 || pf.Stash >= 20000 {
				t.Fatalf("buy: %+v %v tabs %d stash %d", o, err, len(st.Tabs()), pf.Stash)
			}
			if !strings.HasPrefix(strings.Join(lines, "\n"), "vault shop: order vs-k1") {
				t.Fatalf("evidence line: %q", lines)
			}
			dir := vault.HeroDir(root, hero)
			if _, err := os.Stat(filepath.Join(dir, vaultkeep.ShopFile)); err != nil {
				t.Fatalf("journal: %v", err)
			}
			// the reserve: a price over the spare gold is refused before anything is paid
			pf.Stash = 3000
			calls := len(pf.Calls)
			if _, err := shop.Buy(context.Background(), vaultkeep.ShopRequest{Buy: vaultkeep.BuyTab, Key: "k2", Confirm: true}); !errors.Is(err, vaultkeep.ErrShopReserve) {
				t.Fatalf("reserve: %v", err)
			}
			if len(pf.Calls) != calls {
				t.Fatalf("a refusal paid: %v", pf.Calls)
			}

			// an unanswered payment leaves the order open: ops vault check names it, the bot step finishes it once
			pf.Stash, pf.Fail = 50000, errors.New("socket closed")
			if _, err := shop.Buy(context.Background(), vaultkeep.ShopRequest{Buy: vaultkeep.BuyTab, Key: "k3", Confirm: true}); !errors.Is(err, vaultkeep.ErrShopPending) {
				t.Fatalf("lost reply: %v", err)
			}
			var out bytes.Buffer
			if code, _ := opsMain([]string{"vault", "check", "--dir", dir}, &out); code != 1 || !strings.Contains(out.String(), "orphan-shop-order") || !strings.Contains(out.String(), "vs-k3") {
				t.Fatalf("ops vault check: %d %q", code, out.String())
			}
			k := &vaultkeep.Keeper{Store: func() *vault.Store { return st }}
			dep := keepShop{k: k, shop: func() *vaultkeep.Shop { return shop }}
			if dep.Pending() != 1 {
				t.Fatalf("the open order is pending work for the bot step: %d", dep.Pending())
			}
			pf.Fail = nil
			got := dep.Run(context.Background())
			if len(got) == 0 || !strings.Contains(got[0], "vs-k3 resumed: done") || dep.Pending() != 0 {
				t.Fatalf("resume: %q pending %d", got, dep.Pending())
			}
			out.Reset()
			if code, _ := opsMain([]string{"vault", "check", "--dir", dir}, &out); strings.Contains(out.String(), "orphan-shop-order") {
				t.Fatalf("settled order still reported: %d %q", code, out.String())
			}
			st.Close()
		})
	}
}
