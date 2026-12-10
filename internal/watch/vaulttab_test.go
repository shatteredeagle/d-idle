package watch

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/bulkid"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// Per-tab Identify all and Sell all (card vaulttab): scope "tab" plus a tab id on the same two routes.

// sealedTabs is a tabs vault with unidentified, sealed armor: two in main, one in t1.
func sealedTabs(t *testing.T) *vault.Store {
	t.Helper()
	on := true
	s := tabsVault(t, &on)
	for i, tab := range []string{vault.MainTab, vault.MainTab, "t1"} {
		it := tabArmor(i)
		it.Identified, it.Sealed = false, "7:0:20"
		at := vault.At{Tab: tab, X: 2 * (i % 2), Y: 0, W: 2, H: 3}
		if _, err := s.AddAt(it, &at, 0); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

type tabAllActor struct {
	*fakeAllActor
	tabs []string
}

func (a *tabAllActor) SellAllQuote(_ context.Context, tab string) VaultSaleQuote {
	a.tabs = append(a.tabs, "quote:"+tab)
	return VaultSaleQuote{Count: 1, Total: 5}
}
func (a *tabAllActor) SellAll(ctx context.Context, id, tab string) (string, string, *VaultSale) {
	a.tabs = append(a.tabs, "sell:"+tab)
	return a.fakeAllActor.SellAll(ctx, id, tab)
}

func TestVaultSellAllTabScope(t *testing.T) {
	s := sealedTabs(t)
	sa := &fakeSaleActor{stubActor: &stubActor{st: s}, on: true}
	a := &tabAllActor{fakeAllActor: &fakeAllActor{fakeSaleActor: sa}}
	api := actAPI(s, sa.stubActor)
	api.Bind(VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return s }, Act: a})
	for _, bad := range []vaultBody{
		{Scope: bulkid.ScopeTab, Tab: "nope", Confirm: true, OrderID: "o"},
		{Scope: bulkid.ScopeTab, Confirm: true, OrderID: "o"},
		{Scope: bulkid.ScopeTab, Tab: "t1", IDs: []string{"x"}, Confirm: true, OrderID: "o"},
		{Scope: "all_sellable", Tab: "t1", Confirm: true, OrderID: "o"}, // a whole-vault scope names no tab
	} {
		if code, _, pr := postVault(t, api, VaultSellRoute, bad); code != 400 || (pr.Code != "tab" && pr.Code != "scope") || len(a.tabs) != 0 {
			t.Fatalf("%+v: %d %+v", bad, code, pr)
		}
	}
	var q VaultSaleQuote
	if c := postRaw(t, api, VaultSellQuote, vaultBody{Scope: bulkid.ScopeTab, Tab: "t1"}, &q); c != 200 || q.Count != 1 {
		t.Fatalf("quote: %d %+v", c, q)
	}
	if code, rep, _ := postVault(t, api, VaultSellRoute, vaultBody{Scope: bulkid.ScopeTab, Tab: vault.ShelfTab, Confirm: true, OrderID: "o1"}); code != 200 || !rep.OK {
		t.Fatalf("shelf scope: %d %+v", code, rep)
	}
	if code, rep, _ := postVault(t, api, VaultSellRoute, vaultBody{Scope: bulkid.ScopeTab, Tab: "t1", Confirm: true, OrderID: "o2"}); code != 200 || !rep.OK {
		t.Fatalf("order: %d %+v", code, rep)
	}
	if code, _, _ := postVault(t, api, VaultSellRoute, vaultBody{Scope: "all_sellable", Confirm: true, OrderID: "o3"}); code != 200 {
		t.Fatalf("whole vault still works: %d", code)
	}
	want := []string{"quote:t1", "sell:" + vault.ShelfTab, "sell:t1", "sell:"}
	if fmt.Sprint(a.tabs) != fmt.Sprint(want) {
		t.Fatalf("tabs reaching the bot %v, want %v", a.tabs, want)
	}
}

type tabGold struct {
	*goldStub
	tabs []string
}

func (g *tabGold) EnqueueRevealGoldAll(ctx context.Context, max int, confirm bool, tab string) ([]VaultKeepResult, *VaultGoldOrder) {
	g.tabs = append(g.tabs, tab)
	return g.goldStub.EnqueueRevealGoldAll(ctx, max, confirm, tab)
}

func TestVaultGoldTabScopeAndCounts(t *testing.T) {
	s := sealedTabs(t)
	g := &tabGold{goldStub: &goldStub{stubActor: &stubActor{st: s}, info: VaultGoldInfo{On: true, ScrollGold: 80, Stash: 7200, Decode: true}}}
	api := massAPI(t, s, g.stubActor, true)
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	api.Bind(VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return s }, Act: g, MassFilter: api.desk().MassFilter, Quality: api.desk().Quality,
		ScrollGold: 80, Footprint: tabSizes, Placer: vaultplace.New(cfg)})
	_, v := getVault(t, api, "/api/vault?limit=5")
	gi := v.Act.Reveal.Gold
	if gi.Unrevealed != 3 || gi.UnrevealedTabs[vault.MainTab] != 2 || gi.UnrevealedTabs["t1"] != 1 {
		t.Fatalf("counts: %d %v", gi.Unrevealed, gi.UnrevealedTabs)
	}
	for _, bad := range []vaultBody{{Scope: bulkid.ScopeTab, Tab: "nope"}, {Scope: bulkid.ScopeTab}, {Scope: bulkid.ScopeAllUnrevealed, Tab: "t1"}} {
		if code, _, pr := postVault(t, api, VaultRevealGoldRoute, bad); code != 400 || (pr.Code != "tab" && pr.Code != "scope") {
			t.Fatalf("%+v: %d %+v", bad, code, pr)
		}
	}
	code, rep, _ := postVault(t, api, VaultRevealGoldRoute, vaultBody{Scope: bulkid.ScopeTab, Tab: "t1", MaxGold: 800, Confirm: true})
	if code != 200 || len(rep.Done) != 1 || fmt.Sprint(g.tabs) != "[t1]" {
		t.Fatalf("t1 order: %d %+v tabs %v", code, rep, g.tabs)
	}
}

// Tidy over HTTP: the preview writes nothing, a confirm with the preview's version applies it, a stale version moves nothing.
func TestVaultTidyRoute(t *testing.T) {
	r := newTabsRig(t)
	if err := r.s.Discard(r.armor[0], "test"); err != nil { // frees a place for the one on the shelf
		t.Fatal(err)
	}
	post := func(body any, out *VaultTidyReply) int {
		t.Helper()
		return postRaw(t, r.a, VaultTidyRoute, body, out)
	}
	var pre VaultTidyReply
	ver := r.s.Version()
	if c := post(vaultTidyBody{}, &pre); c != 200 || !pre.OK || pre.Applied || pre.N == 0 || pre.N+pre.Same != 6 || pre.Ver != ver || r.s.Version() != ver {
		t.Fatalf("preview: %d %+v (version %d -> %d)", c, pre, ver, r.s.Version())
	}
	if len(pre.Moves) != pre.N || len(pre.Tabs) == 0 || pre.Moves[0].ID != r.shelfA || pre.Moves[0].From != "" {
		t.Fatalf("preview moves %+v", pre)
	}
	if err := r.s.Pin(r.armor[1]); err != nil { // the vault changed after the preview
		t.Fatal(err)
	}
	var stale VaultTidyReply
	if c := post(vaultTidyBody{Ver: &pre.Ver, Confirm: true}, &stale); c != 409 || stale.Code != VaultCodeStale || r.at(t, r.shelfA) != nil {
		t.Fatalf("stale confirm: %d %+v", c, stale)
	}
	var fresh, done, again VaultTidyReply
	post(vaultTidyBody{}, &fresh)
	if c := post(vaultTidyBody{Ver: &fresh.Ver, Confirm: true}, &done); c != 200 || !done.Applied || done.N == 0 || r.at(t, r.shelfA) == nil {
		t.Fatalf("confirm: %d %+v", c, done)
	}
	if c := post(vaultTidyBody{}, &again); c != 200 || again.N != 0 {
		t.Fatalf("second preview moves %d", again.N)
	}
}
