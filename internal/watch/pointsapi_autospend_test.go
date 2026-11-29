package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/points"
)

// The Auto-spend switch over HTTP (card autoallocgrad): GET shows it, POST names the revision, typed refusals (no build,
// stale rev, bad body, no token), audited, two classes. That a paused hero spends nothing is TestAutoSpendToggleTwoClasses
// (internal/points).
func TestAutoSpendAPITwoClasses(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		build string
	}{{d2.Sorceress, "sor_a"}, {d2.Paladin, "pal_a"}} {
		r := newPointsRig(t, c.class)
		api := NewPointsAPI()
		api.Bind(r.desk)
		opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
		post, lock, view := api.AutoSpendPostHandler(opts), api.BuildPostHandler(opts), api.Handler()
		do := func(body string) *httptest.ResponseRecorder { return invPost(post, AutoSpendRoute, body, questAuth) }
		state := func() points.BuildState {
			w := httptest.NewRecorder()
			view.ServeHTTP(w, httptest.NewRequest("GET", BuildRoute, nil))
			var v points.BuildView
			if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
				t.Fatal(err)
			}
			return v.State
		}
		if w := do(`{"on":false,"rev":0}`); w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"no_build"`) {
			t.Errorf("%s no build: %d %s", c.class, w.Code, w.Body)
		}
		if w := invPost(lock, BuildRoute, `{"build":"`+c.build+`"}`, questAuth); w.Code != 200 {
			t.Fatalf("%s lock: %d %s", c.class, w.Code, w.Body)
		}
		st := state()
		if !st.AutoSpend || st.Rev == 0 {
			t.Fatalf("%s: a lock turns Auto-spend on: %+v", c.class, st)
		}
		if w := do(`{"on":false}`); w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"body"`) {
			t.Errorf("%s no rev: %d %s", c.class, w.Code, w.Body)
		}
		rev := strconv.Itoa(st.Rev)
		if w := do(`{"on":false,"rev":` + strconv.Itoa(st.Rev+3) + `}`); w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"conflict"`) || !strings.Contains(w.Body.String(), `"rev":`+rev) {
			t.Errorf("%s stale: %d %s", c.class, w.Code, w.Body)
		}
		if w := invPost(post, AutoSpendRoute, `{"on":false,"rev":`+rev+`}`, nil); w.Code != http.StatusUnauthorized {
			t.Errorf("%s no token: %d", c.class, w.Code)
		}
		if w := do(`{"on":false,"rev":` + rev + `}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"ok":true`) {
			t.Fatalf("%s pause: %d %s", c.class, w.Code, w.Body)
		}
		if s := state(); s.AutoSpend || s.Rev != st.Rev+1 || !s.Locked {
			t.Errorf("%s after pause: %+v", c.class, s)
		}
		if ev := r.desk.Recent(1); len(ev) != 1 || ev[0].Action != "autospend" || ev[0].Target != "off" || !ev[0].OK {
			t.Errorf("%s audit: %+v", c.class, ev)
		}
	}
}
