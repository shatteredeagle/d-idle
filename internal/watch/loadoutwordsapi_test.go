package watch

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/loadoutwords"
	"d2lod-bot/internal/unlock"
)

type wordsPayer struct{ stash, calls int }

func (p *wordsPayer) Stash(context.Context) (int, error) { return p.stash, nil }

func (p *wordsPayer) PayGold(_ context.Context, amount int, order string) (d2dctl.PayResult, error) {
	p.calls++
	if amount > p.stash {
		return d2dctl.PayResult{}, d2dctl.ErrPayShort
	}
	p.stash -= amount
	return d2dctl.PayResult{Paid: amount, StashAfter: p.stash, Order: order}, nil
}

// GET on the viewer, POST on the answer listener with the loadout gates, typed refusals as status codes.
func TestLoadoutWordsAPI(t *testing.T) {
	o := AnswerOptions{Token: "tok", Origins: []string{"http://view"}}
	api := NewLoadoutAPI()
	view, answer := loadoutMuxes(api, o)
	get := func() (int, loadoutwords.View) {
		r := httptest.NewRecorder()
		view.ServeHTTP(r, httptest.NewRequest("GET", LoadoutWordsRoute, nil))
		var v loadoutwords.View
		_ = json.Unmarshal(r.Body.Bytes(), &v)
		return r.Code, v
	}
	if code, _ := get(); code != 503 {
		t.Fatalf("unbound GET: %d", code)
	}
	acct, err := loadoutwords.New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	payer := &wordsPayer{stash: 3000}
	acct.Profile, acct.Hero, acct.Payer = "acct", func() string { return "Palli" }, payer
	acct.Upkeep = func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{}, 0, nil }
	api.BindWords(acct)
	for _, ev := range []unlock.Event{{Type: unlock.EvCodexFirst, Sub: "champion", Name: "x"}, {Type: unlock.EvLevel, N: 6}} {
		if err := acct.Observe(ev); err != nil {
			t.Fatal(err)
		}
	}
	code, v := get()
	revealed := 0
	for _, w := range v.Words {
		if w.State != loadoutwords.StateHidden {
			revealed++
		}
	}
	if code != 200 || v.Schema != loadoutwords.Schema || revealed != 2 || len(v.Words) != 7 || v.Stash != 3000 {
		t.Fatalf("GET: %d %+v", code, v)
	}
	post := func(body, token string) (int, LoadoutWordsReply) {
		r := httptest.NewRequest("POST", LoadoutWordsRoute, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://view")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		answer.ServeHTTP(w, r)
		var rep LoadoutWordsReply
		_ = json.Unmarshal(w.Body.Bytes(), &rep)
		return w.Code, rep
	}
	for _, tc := range []struct {
		body, token string
		status      int
		code        string
	}{
		{`{"word":"mana","key":"k1"}`, "", 401, "token"},
		{`{"word":"mana","key":"k1","x":1}`, "tok", 400, "body"},
		{`{"word":"far","key":"k1"}`, "tok", 403, "locked"},
		{`{"word":"nope","key":"k1"}`, "tok", 404, "unknown"},
		{`{"word":"tough","key":"k1"}`, "tok", 409, "owned"},
		{`{"word":"mana","key":"k1","price":1}`, "tok", 409, "price"},
		{`{"word":"mana","key":"k1","price":2500}`, "tok", 200, ""},
		{`{"word":"mana","key":"k1"}`, "tok", 200, ""},
	} {
		status, rep := post(tc.body, tc.token)
		if status != tc.status || rep.Code != tc.code {
			t.Errorf("%s: %d %+v, want %d %q", tc.body, status, rep, tc.status, tc.code)
		}
	}
	if payer.calls != 1 || payer.stash != 500 {
		t.Errorf("one payment of 2500: %d calls, stash %d", payer.calls, payer.stash)
	}
	{
		r := httptest.NewRecorder()
		view.ServeHTTP(r, httptest.NewRequest("POST", LoadoutWordsRoute, nil))
		if r.Code != 405 {
			t.Errorf("POST on the viewer: %d", r.Code)
		}
	}
}
