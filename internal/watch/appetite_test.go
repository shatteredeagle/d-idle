package watch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/appetite"
)

type fakeAppetite struct{ v appetite.View }

func (f fakeAppetite) View() appetite.View { return f.v }

func TestAppetiteRouteIsAStatusLightOnly(t *testing.T) {
	api := NewAppetiteAPI()
	h := api.Handler()
	get := func(method string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, AppetiteRoute, nil))
		return w
	}
	if w := get("GET"); w.Code != 503 {
		t.Fatalf("desk not bound: %d", w.Code)
	}
	api.Bind(fakeAppetite{appetite.View{State: "sated", Label: appetite.Sated.Label(), Since: time.Unix(0, 0).UTC()}})
	w := get("GET")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"sated"`) || !strings.Contains(w.Body.String(), "travelling light") {
		t.Fatalf("get: %d %s", w.Code, w.Body)
	}
	for _, banned := range []string{"wealth", "gold", "line", "cycle"} {
		if strings.Contains(strings.ToLower(w.Body.String()), banned) {
			t.Errorf("the status light must not show %q: %s", banned, w.Body)
		}
	}
	if w := get("POST"); w.Code == http.StatusOK {
		t.Fatalf("not a control: POST answered %d", w.Code)
	}
}
