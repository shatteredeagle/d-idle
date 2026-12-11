package watch

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"d2lod-bot/internal/playcap"
	"d2lod-bot/internal/vault"
)

// Synthetic park check (Neo checklist item 10, probe docs/probes/park-synthetic-2026-12-10.md): the real cap on a fake clock
// behind the real answer-listener wrapper and the real vault routes. While parked the instant sale answers at once (no wait for
// the hero), and a Sell quote, which changes nothing, still unparks and restarts the clock.

type capDeskT struct{ c *playcap.Cap }

func (d capDeskT) View() any      { return d.c.View() }
func (d capDeskT) Act(src string) { d.c.Act(src) }

func TestSynthParkInstantSaleRunsAndQuoteTapUnparks(t *testing.T) {
	now := time.Unix(1e6, 0)
	cp := playcap.New(60, func() time.Time { return now }, "")
	run := func(d time.Duration) {
		for e := time.Duration(0); e < d; e += 30 * time.Second {
			now = now.Add(30 * time.Second)
			cp.Tick(true)
		}
	}
	cp.Tick(true)

	s := testVault(t, 6, 100)
	a := &fakeSaleActor{stubActor: &stubActor{st: s}, on: true, quote: VaultSaleQuote{Count: 1, Total: 30, Stash: 100, StashAfter: 130, ConfirmAt: 2000}}
	api := actAPI(s, a.stubActor)
	api.Bind(VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return s }, Act: a})
	_, all := getVault(t, api, "/api/vault?limit=5")
	ids := []string{all.Items[0].ID}

	pc := NewPlayCapAPI()
	pc.Bind(capDeskT{cp})
	mux := http.NewServeMux()
	mux.Handle(VaultSellRoute, api.PostHandler(AnswerOptions{}, VaultSellRoute))
	mux.Handle(VaultSellQuote, api.PostHandler(AnswerOptions{}, VaultSellQuote))
	mux.Handle(PlayCapRoute, pc.Handler())
	h := pc.Observe(mux)
	post := func(route string, body any) int {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", route, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	view := func() playcap.View {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", PlayCapRoute, nil))
		var v playcap.View
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil {
			t.Fatalf("GET %s = %d %s", PlayCapRoute, w.Code, w.Body.String())
		}
		return v
	}

	run(50 * time.Minute)
	if code := post(VaultSellQuote, vaultBody{IDs: ids}); code != 200 { // a quote is a player action: the clock restarts
		t.Fatalf("quote: %d", code)
	}
	run(50 * time.Minute)
	if v := view(); v.Parked {
		t.Fatalf("a Sell quote tap must reset the clock (100 min of play, tap at 50): %+v", v)
	}
	run(11 * time.Minute)
	if v := view(); !v.Parked || v.ParkedSince == nil || v.Schema != "watch.playcap/1" {
		t.Fatalf("60 min after the tap the hero parks: %+v", v)
	}

	// parked: the instant sale answers in its own POST, without the hero (nothing is queued), and it counts as an action
	if code := post(VaultSellRoute, vaultBody{IDs: ids, Confirm: true, Ack: true}); code != 200 || len(a.sold) != 1 {
		t.Fatalf("instant sale while parked: %d sold %v", code, a.sold)
	}
	if v := view(); v.Parked || v.RemainingSec != 3600 {
		t.Fatalf("the sale tap must end the park and restart the clock: %+v", v)
	}

	// a refused tap counts for nothing: park again, post a sell without the confirm (400)
	run(61 * time.Minute)
	if !view().Parked {
		t.Fatal("not parked again")
	}
	if code := post(VaultSellRoute, vaultBody{IDs: ids}); code != 400 || !view().Parked {
		t.Fatalf("a refused POST (%d) must not unpark", code)
	}
}
