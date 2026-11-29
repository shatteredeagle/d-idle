package watch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Card shopwire: Fun mounts GET /api/vault/shop on the viewer listener and POST on the answer listener once VaultShop is set;
// the POST keeps the answer gate (no token: refused) and pays once.
func TestFunMountsVaultShop(t *testing.T) {
	s, err := NewSim("sorceress", 1)
	if err != nil {
		t.Fatal(err)
	}
	f, err := NewFun(FunConfig{Hub: s.Hub})
	if err != nil {
		t.Fatal(err)
	}
	view := func() *http.ServeMux {
		m := http.NewServeMux()
		f.mountView(m, s.Hub.ViewHandler())
		return m
	}
	if w := artGet(view(), "GET", VaultShopRoute, nil); w.Code == 200 {
		t.Fatalf("no shop, no route: %d", w.Code)
	}
	open := true
	api, pf, _ := shopFixture(t, 10000, &open)
	f.VaultShop = api
	if w := artGet(view(), "GET", VaultShopRoute, nil); w.Code != 200 || !strings.Contains(w.Body.String(), `"offers"`) {
		t.Fatalf("viewer GET: %d %s", w.Code, w.Body)
	}
	opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	ans := f.wrapAnswer(http.NotFoundHandler(), opts)
	post := func(auth bool) int {
		req := strings.NewReader(`{"buy":"tab","key":"k1","confirm":true}`)
		r, _ := http.NewRequest(http.MethodPost, VaultShopRoute, req)
		r.Header.Set("Content-Type", "application/json")
		if auth {
			r.Header.Set("Authorization", "Bearer tok")
		}
		w := httptest.NewRecorder()
		ans.ServeHTTP(w, r)
		return w.Code
	}
	if c := post(false); c == 200 {
		t.Fatalf("no token must be refused: %d", c)
	}
	if c := post(true); c != 200 || len(pf.Calls) != 1 {
		t.Fatalf("answer POST: %d calls %v", c, pf.Calls)
	}
	if c := post(true); c != 200 || len(pf.Calls) != 1 {
		t.Fatalf("same key pays once: %d calls %v", c, pf.Calls)
	}
}
