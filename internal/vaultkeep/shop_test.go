package vaultkeep

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// shopPayer is the stash side over d2dctl.PayFake (the fork's paygold refusals and its idempotence by order id).
// lose makes the next n payments go through and then lose their reply, as a dropped socket would.
type shopPayer struct {
	*d2dctl.PayFake
	lose int
}

func (p *shopPayer) Stash(context.Context) (int, error) { return p.PayFake.Stash, nil }

func (p *shopPayer) PayGold(ctx context.Context, amount int, order string) (d2dctl.PayResult, error) {
	r, err := p.PayFake.PayGold(ctx, amount, order)
	if err == nil && p.lose > 0 {
		p.lose--
		return d2dctl.PayResult{}, errors.New("read: connection reset")
	}
	return r, err
}

// shopRig is one hero's vault on disk, a fork stand-in and a shop; reopen() is a process restart.
type shopRig struct {
	t      *testing.T
	root   string
	cfg    *vaultplace.Config
	st     *vault.Store
	pay    *shopPayer
	shop   *Shop
	on     bool
	open   bool
	round  appetite.Costs
	resv   int
	logged []string
}

func testCfg(t *testing.T, edit func(m map[string]any)) *vaultplace.Config {
	t.Helper()
	if edit == nil {
		c, err := vaultplace.Parse(vaultdata.Tabs)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	var m map[string]any
	if err := json.Unmarshal(vaultdata.Tabs, &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	b, _ := json.Marshal(m)
	c, err := vaultplace.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newShopRig(t *testing.T, cfg *vaultplace.Config, stash int) *shopRig {
	r := &shopRig{t: t, root: t.TempDir(), cfg: cfg, on: true, open: true, pay: &shopPayer{PayFake: &d2dctl.PayFake{Stash: stash, Purse: 300}}}
	r.reopen()
	return r
}

func (r *shopRig) reopen() {
	r.t.Helper()
	if r.st != nil {
		r.st.Close()
	}
	var start []vault.Tab
	for _, t := range r.cfg.StartTabs() {
		start = append(start, vault.Tab{ID: t.ID, Kind: t.Kind, Name: t.Name, Cols: t.Cols, Rows: t.Rows})
	}
	st, err := vault.OpenHero(r.root, "Testy", vault.Options{NoSync: true, Tabs: func() bool { return r.on }, StarterTabs: start})
	if err != nil {
		r.t.Fatal(err)
	}
	r.st = st
	r.t.Cleanup(func() { st.Close() })
	sh, err := NewShop(r.cfg)
	if err != nil {
		r.t.Fatal(err)
	}
	sh.Store = func() *vault.Store { return r.st }
	sh.Payer = r.pay
	sh.Upkeep = func(context.Context) (appetite.Costs, int, error) { return r.round, r.resv, nil }
	sh.Revealed = func() bool { return r.open }
	sh.Journal = func() string { return filepath.Join(vault.HeroDir(r.root, "Testy"), "shop.json") }
	sh.Log = func(s string) { r.logged = append(r.logged, s) }
	r.shop = sh
}

func (r *shopRig) buy(req ShopRequest) (*ShopOrder, error) {
	return r.shop.Buy(context.Background(), req)
}

func (r *shopRig) tab(id string) (vault.Tab, bool) { return tabByID(r.st.Tabs(), id) }

// tabLines counts the `tab` lines in the log that carry a shop order's reason.
func (r *shopRig) tabLines() int {
	b, err := os.ReadFile(filepath.Join(vault.HeroDir(r.root, "Testy"), vault.LogFile))
	if err != nil {
		r.t.Fatal(err)
	}
	return strings.Count(string(b), "player vault shop order vs-")
}

func wantCode(t *testing.T, err error, want *ShopError) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want code %s", err, want.Code)
	}
}

// The prices come from the data file: a changed file changes what is charged, and the default shop charges what
// data/vault/tabs.json says.
func TestShopPricesFromData(t *testing.T) {
	cfg := testCfg(t, func(m map[string]any) {
		m["prices"].(map[string]any)["plainTabs"] = []int{111, 222}
	})
	r := newShopRig(t, cfg, 10_000)
	for i, want := range []int{111, 222} {
		before := r.pay.PayFake.Stash
		o, err := r.buy(ShopRequest{Buy: BuyTab, Key: "k" + string(rune('a'+i))})
		if err != nil || o.Price != want || before-r.pay.PayFake.Stash != want {
			t.Fatalf("tab %d: %+v %v, paid %d, want %d", i+1, o, err, before-r.pay.PayFake.Stash, want)
		}
	}
	_, err := r.buy(ShopRequest{Buy: BuyTab, Key: "kc"})
	wantCode(t, err, ErrShopMaxTier)

	var raw struct {
		Prices struct {
			PlainTabs   []int          `json:"plainTabs"`
			CurrencyTab map[string]int `json:"currencyTab"`
		} `json:"prices"`
	}
	if err := json.Unmarshal(vaultdata.Tabs, &raw); err != nil {
		t.Fatal(err)
	}
	def := newShopRig(t, testCfg(t, nil), 1_000_000)
	v := def.shop.View(context.Background())
	got := map[string]int{}
	for _, of := range v.Offers {
		got[of.Buy+of.Currency] = of.Price
	}
	if got[BuyTab] != raw.Prices.PlainTabs[0] || got[BuyCurrency+"gems"] != raw.Prices.CurrencyTab["gems"] {
		t.Fatalf("offers %v do not carry the data file's prices %+v", got, raw.Prices)
	}
}

// A grid tab and a currency tab: every tier is bought in turn from the data, then the last one refuses.
func TestShopGridAndCurrencyTiers(t *testing.T) {
	r := newShopRig(t, testCfg(t, nil), 2_000_000)
	aff := r.cfg.Prices.Affinity
	for tier := 1; tier <= len(aff); tier++ {
		before := r.pay.PayFake.Stash
		o, err := r.buy(ShopRequest{Buy: BuyAffinity, Tab: "t1", Key: "aff" + string(rune('0'+tier))})
		if err != nil || o.Tier != tier {
			t.Fatalf("affinity tier %d: %+v %v", tier, o, err)
		}
		if paid := before - r.pay.PayFake.Stash; paid != aff[tier-1] {
			t.Fatalf("affinity tier %d paid %d, want %d", tier, paid, aff[tier-1])
		}
		if tb, _ := r.tab("t1"); tb.AffTier != tier || tb.Kind != vault.KindPlain {
			t.Fatalf("t1 after tier %d: %+v", tier, tb)
		}
	}
	_, err := r.buy(ShopRequest{Buy: BuyAffinity, Tab: "t1", Key: "aff9"})
	wantCode(t, err, ErrShopMaxTier)

	if _, err := r.buy(ShopRequest{Buy: BuyCurrency, Currency: "gems", Key: "gems1"}); err != nil {
		t.Fatal(err)
	}
	if tb, ok := r.tab("gems"); !ok || tb.Grid() || tb.CapTier != 1 {
		t.Fatalf("gem tab: %+v %v", tb, ok)
	}
	_, err = r.buy(ShopRequest{Buy: BuyCurrency, Currency: "gems", Key: "gems2"})
	wantCode(t, err, ErrShopOwned)
	caps := r.cfg.Prices.CapTiers["gems"]
	for i, p := range caps {
		before := r.pay.PayFake.Stash
		o, err := r.buy(ShopRequest{Buy: BuyCap, Tab: "gems", Key: "cap" + string(rune('0'+i))})
		if err != nil || o.Tier != i+2 || before-r.pay.PayFake.Stash != p {
			t.Fatalf("cap tier %d: %+v %v", i+2, o, err)
		}
	}
	if tb, _ := r.tab("gems"); tb.CapTier != len(caps)+1 {
		t.Fatalf("gem cap tier %d", tb.CapTier)
	}
	_, err = r.buy(ShopRequest{Buy: BuyCap, Tab: "gems", Key: "cap9"})
	wantCode(t, err, ErrShopMaxTier)

	for _, c := range []struct {
		req  ShopRequest
		want *ShopError
	}{
		{ShopRequest{Buy: BuyAffinity, Tab: "main"}, ErrShopKind},
		{ShopRequest{Buy: BuyAffinity, Tab: "gems"}, ErrShopKind},
		{ShopRequest{Buy: BuyCap, Tab: "t1"}, ErrShopKind},
		{ShopRequest{Buy: BuyAffinity, Tab: "t9"}, ErrShopUnknownTab},
		{ShopRequest{Buy: BuyCurrency, Currency: "other"}, ErrShopUnknown}, // not in the data file yet (design question 3)
		{ShopRequest{Buy: "stack"}, ErrShopUnknown},
	} {
		c.req.Key = "x1"
		_, err := r.buy(c.req)
		wantCode(t, err, c.want)
	}
	if r.pay.PayFake.Purse != 300 {
		t.Fatalf("the purse changed: %d", r.pay.PayFake.Purse)
	}
}

// A currency the data file adds is sold without a Go change (a data-only "other" tab).
func TestShopCurrencyFromData(t *testing.T) {
	cfg := testCfg(t, func(m map[string]any) {
		m["currency"] = append(m["currency"].([]any), map[string]any{"id": "other", "accepts": []string{"key"}, "capBy": "code", "caps": []int{10}})
		m["prices"].(map[string]any)["currencyTab"].(map[string]any)["other"] = 777
	})
	r := newShopRig(t, cfg, 5000)
	if _, err := r.buy(ShopRequest{Buy: BuyCurrency, Currency: "other", Key: "o1"}); err != nil || r.pay.PayFake.Stash != 5000-777 {
		t.Fatalf("other tab: %v, stash %d", err, r.pay.PayFake.Stash)
	}
	_, err := r.buy(ShopRequest{Buy: BuyCap, Tab: "other", Key: "o2"})
	wantCode(t, err, ErrShopMaxTier) // one cap tier and no cap prices in the data
}

// The bot's reserve is protected first; short is broke; nothing reaches the fork.
func TestShopReserveAndBroke(t *testing.T) {
	r := newShopRig(t, testCfg(t, nil), 6000)
	price := r.cfg.Prices.PlainTabs[0]
	r.round, r.resv = appetite.Costs{Repair: 2500, Shop: 1000, Revive: 500}, 1000 // 6000 - 5000 leaves less than the price
	_, err := r.buy(ShopRequest{Buy: BuyTab, Key: "r1"})
	wantCode(t, err, ErrShopReserve)
	r.round = appetite.Costs{}
	r.pay.PayFake.Stash = price - 1
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "r2"})
	wantCode(t, err, ErrShopBroke)
	r.pay.PayFake.Stash = 6000
	r.shop.Upkeep = nil
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "r3"})
	wantCode(t, err, ErrShopReserve)
	if len(r.pay.PayFake.Calls) != 0 || len(r.st.Tabs()) != len(r.cfg.Start) {
		t.Fatalf("a refused order reached the fork %v or made a tab", r.pay.PayFake.Calls)
	}
	v := r.shop.View(context.Background())
	if v.Offers[0].OK || v.Offers[0].Code != ErrShopReserve.Code {
		t.Fatalf("view offer %+v", v.Offers[0])
	}
}

// Before the reveal the shop is locked and shows no price; the knob off and a measured run refuse.
func TestShopLockedOffMeasured(t *testing.T) {
	r := newShopRig(t, testCfg(t, nil), 100_000)
	r.open = false
	_, err := r.buy(ShopRequest{Buy: BuyTab, Key: "l1"})
	wantCode(t, err, ErrShopLocked)
	if v := r.shop.View(context.Background()); !v.Locked || len(v.Offers) != 0 || v.Stash != 0 {
		t.Fatalf("locked view shows %+v", v)
	}
	r.open, r.on = true, false
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "l2"})
	wantCode(t, err, ErrShopOff)
	r.on = true
	r.shop.Measured = func() bool { return true }
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "l3"})
	wantCode(t, err, ErrShopMeasured)
	r.shop.Measured = nil
	r.pay.PayFake.FlagOff = true
	o, err := r.buy(ShopRequest{Buy: BuyTab, Key: "l4"})
	wantCode(t, err, ErrShopPayOff)
	if o.State != ShopFailed || len(r.st.Tabs()) != len(r.cfg.Start) {
		t.Fatalf("a refused payment bought something: %+v", o)
	}
}

// The same key is the same order: one payment, one tab, the repeat says already; another purchase under it is refused.
func TestShopIdempotentKey(t *testing.T) {
	r := newShopRig(t, testCfg(t, nil), 100_000)
	price := r.cfg.Prices.PlainTabs[0]
	for i := range 3 {
		o, err := r.buy(ShopRequest{Buy: BuyTab, Key: "same", Price: price})
		if err != nil || o.State != ShopDone || o.Already != (i > 0) {
			t.Fatalf("press %d: %+v %v", i, o, err)
		}
	}
	if r.pay.PayFake.Stash != 100_000-price || len(r.st.Tabs()) != len(r.cfg.Start)+1 || r.tabLines() != 1 {
		t.Fatalf("stash %d tabs %d lines %d", r.pay.PayFake.Stash, len(r.st.Tabs()), r.tabLines())
	}
	_, err := r.buy(ShopRequest{Buy: BuyCurrency, Currency: "gems", Key: "same"})
	wantCode(t, err, ErrShopKey)
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "bad key!"})
	wantCode(t, err, ErrShopKey)
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "fresh", Price: price}) // the page still shows the old price
	wantCode(t, err, ErrShopPrice)
	r.shop.Confirm = func() int { return 1000 }
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "fresh"})
	wantCode(t, err, ErrShopConfirm)
	if _, err := r.buy(ShopRequest{Buy: BuyTab, Key: "fresh", Confirm: true}); err != nil {
		t.Fatal(err)
	}
}

// A process kill after every step of the order, for a grid tab and a currency tab: the restart's Resume (or a repeated
// press) pays once and writes the tab once.
func TestShopCrashAfterEveryStep(t *testing.T) {
	for _, req := range []ShopRequest{{Buy: BuyTab}, {Buy: BuyCurrency, Currency: "runes"}} {
		for _, step := range []string{"journaled", "paid-unjournaled", "paid", "applied"} {
			for _, how := range []string{"resume", "press"} {
				t.Run(req.Buy+"/"+step+"/"+how, func(t *testing.T) {
					r := newShopRig(t, testCfg(t, nil), 100_000)
					r.shop.crash = func(s string) bool { return s == step }
					req.Key = "c1"
					o, _ := r.buy(req)
					if o == nil || o.State == ShopDone {
						t.Fatalf("the crash at %s did not stop the order: %+v", step, o)
					}
					r.reopen() // a new process: the journal and the vault log are all it has
					if how == "resume" {
						o = r.shop.Resume(context.Background())
					} else {
						var err error
						o, err = r.buy(req)
						if err != nil {
							t.Fatal(err)
						}
					}
					if o == nil || o.State != ShopDone {
						t.Fatalf("after the restart: %+v", o)
					}
					if paid := 100_000 - r.pay.PayFake.Stash; paid != o.Price || o.Price == 0 {
						t.Fatalf("paid %d for a %d order", paid, o.Price)
					}
					if _, ok := r.tab(o.Tab); !ok || r.tabLines() != 1 || len(r.st.Tabs()) != len(r.cfg.Start)+1 {
						t.Fatalf("tab %s: lines %d tabs %d", o.Tab, r.tabLines(), len(r.st.Tabs()))
					}
					if r.shop.Pending() || r.shop.Resume(context.Background()) != nil {
						t.Fatal("the order is still open")
					}
				})
			}
		}
	}
}

// A lost reply leaves the order open; the repeat with the same key is answered "already" by the fork: paid once.
func TestShopLostReply(t *testing.T) {
	r := newShopRig(t, testCfg(t, nil), 100_000)
	r.pay.lose = 1
	o, err := r.buy(ShopRequest{Buy: BuyCurrency, Currency: "gems", Key: "lost"})
	wantCode(t, err, ErrShopPending)
	if o.State != ShopQueued {
		t.Fatalf("%+v", o)
	}
	_, err = r.buy(ShopRequest{Buy: BuyTab, Key: "other"})
	if err != nil { // the open order is settled first, then the new one runs
		t.Fatal(err)
	}
	gems := r.cfg.Prices.CurrencyTab["gems"]
	if want := 100_000 - gems - r.cfg.Prices.PlainTabs[0]; r.pay.PayFake.Stash != want {
		t.Fatalf("stash %d, want %d (calls %v)", r.pay.PayFake.Stash, want, r.pay.PayFake.Calls)
	}
	if _, ok := r.tab("gems"); !ok || r.tabLines() != 2 {
		t.Fatalf("lines %d", r.tabLines())
	}
	found := false
	for _, l := range r.logged {
		found = found || strings.HasPrefix(l, "vault shop: order vs-lost done")
	}
	if !found {
		t.Fatalf("no done line in %q", r.logged)
	}
}
