package watch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/vaultplace"
)

type shopFakePayer struct{ *d2dctl.PayFake }

func (p shopFakePayer) Stash(context.Context) (int, error) { return p.PayFake.Stash, nil }

func shopFixture(t *testing.T, stash int, open *bool) (*VaultShopAPI, *d2dctl.PayFake, *vault.Store) {
	t.Helper()
	cfg, err := vaultplace.Parse(vaultdata.Tabs)
	if err != nil {
		t.Fatal(err)
	}
	var start []vault.Tab
	for _, tb := range cfg.StartTabs() {
		start = append(start, vault.Tab{ID: tb.ID, Kind: tb.Kind, Name: tb.Name, Cols: tb.Cols, Rows: tb.Rows})
	}
	root := t.TempDir()
	st, err := vault.OpenHero(root, "Testy", vault.Options{NoSync: true, Tabs: func() bool { return true }, StarterTabs: start})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	sh, err := vaultkeep.NewShop(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pf := &d2dctl.PayFake{Stash: stash}
	sh.Store = func() *vault.Store { return st }
	sh.Payer = shopFakePayer{pf}
	sh.Upkeep = func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{Shop: 500}, 500, nil }
	sh.Revealed = func() bool { return *open }
	sh.Journal = func() string { return filepath.Join(vault.HeroDir(root, "Testy"), "shop.json") }
	api := NewVaultShopAPI()
	api.Bind(sh)
	return api, pf, st
}

func shopPost(t *testing.T, h http.Handler, body string) (int, VaultShopReply) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, VaultShopRoute, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var rep VaultShopReply
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	return rec.Code, rep
}

func TestVaultShopAPI(t *testing.T) {
	open := false
	api, pf, st := shopFixture(t, 4000, &open)
	post := api.PostHandler(AnswerOptions{})

	get := func() vaultkeep.ShopView {
		rec := httptest.NewRecorder()
		api.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, VaultShopRoute, nil))
		var v vaultkeep.ShopView
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &v) != nil {
			t.Fatalf("GET %d %s", rec.Code, rec.Body.String())
		}
		return v
	}
	if v := get(); !v.Locked || len(v.Offers) > 0 {
		t.Fatalf("locked GET shows %+v", v)
	}
	if code, rep := shopPost(t, post, `{"buy":"tab","key":"a1"}`); code != http.StatusForbidden || rep.Code != "locked" {
		t.Fatalf("locked POST %d %+v", code, rep)
	}
	open = true
	if v := get(); v.Locked || len(v.Offers) == 0 || v.Offers[0].Buy != vaultkeep.BuyTab || v.Stash != 4000 {
		t.Fatalf("open GET %+v", v)
	}
	code, rep := shopPost(t, post, `{"buy":"tab","key":"a1"}`)
	if code != 200 || !rep.OK || rep.Order == nil || rep.Order.State != vaultkeep.ShopDone {
		t.Fatalf("buy %d %+v", code, rep)
	}
	paid := 4000 - pf.Stash
	code, rep = shopPost(t, post, `{"buy":"tab","key":"a1"}`)
	if code != 200 || !rep.Already || 4000-pf.Stash != paid {
		t.Fatalf("repeat %d %+v, paid %d", code, rep, 4000-pf.Stash)
	}
	for _, c := range []struct {
		body string
		code int
		want string
	}{
		{`{"buy":"tab","key":"a2"}`, http.StatusConflict, "reserve"}, // 2,500 left of which 1,000 is kept for the bot; the next tab costs 2,400
		{`{"buy":"currency","currency":"runes","key":"a3"}`, http.StatusConflict, "broke"},
		{`{"buy":"affinity","tab":"t9","key":"a4"}`, http.StatusNotFound, "unknown_tab"},
		{`{"buy":"cap","tab":"main","key":"a5"}`, http.StatusConflict, "kind"},
		{`{"buy":"tab","key":""}`, http.StatusBadRequest, "key"},
		{`{"buy":"tab","key":"a6","amount":1}`, http.StatusBadRequest, "body"}, // no unknown field rides along
	} {
		if code, rep := shopPost(t, post, c.body); code != c.code || rep.Code != c.want {
			t.Errorf("%s: %d %+v, want %d %s", c.body, code, rep, c.code, c.want)
		}
	}
	if n := len(st.Tabs()); n != 5 {
		t.Fatalf("tabs %d, want the 4 starters and the one bought", n)
	}
}

func TestVaultShopAPIUnbound(t *testing.T) {
	api := NewVaultShopAPI()
	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, VaultShopRoute, nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatal(rec.Code)
	}
	if code, _ := shopPost(t, api.PostHandler(AnswerOptions{}), `{"buy":"tab","key":"a"}`); code != http.StatusServiceUnavailable {
		t.Fatal(code)
	}
}
