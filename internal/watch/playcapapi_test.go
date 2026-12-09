package watch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeCapDesk struct{ acts []string }

func (f *fakeCapDesk) View() any {
	return map[string]any{"schema": "watch.playcap/1", "parked": len(f.acts) == 0}
}
func (f *fakeCapDesk) Act(src string) { f.acts = append(f.acts, src) }

func TestPlayCapObserveCountsAcceptedPlayerPostsOnly(t *testing.T) {
	d := &fakeCapDesk{}
	a := NewPlayCapAPI()
	a.Bind(d)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/quests/accept", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/api/inventory/equip", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 409) })
	mux.HandleFunc(OnboardingRoute, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := a.Observe(mux)
	do := func(method, path string) {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, strings.NewReader("{}")))
	}
	do("GET", "/api/quests/accept")    // a read
	do("POST", "/api/inventory/equip") // refused
	do("POST", "/api/onboarding")      // a checklist tick is not an order
	do("POST", "/api/nowhere")         // unknown route: 404
	if len(d.acts) != 0 {
		t.Fatalf("counted %v", d.acts)
	}
	do("POST", "/api/quests/accept")
	if len(d.acts) != 1 || d.acts[0] != "POST /api/quests/accept" {
		t.Fatalf("a Start tap must count once: %v", d.acts)
	}
}

func TestPlayCapNilAndDesklessAreInert(t *testing.T) {
	var a *PlayCapAPI
	called := false
	h := a.Observe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/x", nil))
	if !called {
		t.Fatal("nil API must pass through")
	}
	b := NewPlayCapAPI() // no desk: a measured run
	rec := httptest.NewRecorder()
	b.Handler().ServeHTTP(rec, httptest.NewRequest("GET", PlayCapRoute, nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET without a desk = %d, want 503", rec.Code)
	}
	b.Observe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/x", nil))
}
