package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/lootrules"
)

func lfReq(h http.Handler, method, body string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/api/lootfilter", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestLootFilterAPILockedUntilRevealed(t *testing.T) {
	auth := map[string]string{"Authorization": "Bearer tok"}
	opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	st := lootrules.OpenStore(filepath.Join(t.TempDir(), "lr.json"), []string{"Sorceress"})
	api := NewLootFilterAPI()
	get, put := api.Handler(), api.PutHandler(opts)
	if lfReq(get, "GET", "", nil).Code != 503 || lfReq(put, "PUT", `{}`, auth).Code != 503 {
		t.Error("unbound must answer 503")
	}
	api.Bind(st)

	// locked by default: the answer says so and carries nothing else
	w := lfReq(get, "GET", "", nil)
	var v map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v["locked"] != true || len(v) != 2 {
		t.Fatalf("locked GET %d %s", w.Code, w.Body)
	}
	if w := lfReq(put, "PUT", `{"seq":1,"filter":{"v":1,"on":true}}`, auth); w.Code != 403 || !strings.Contains(w.Body.String(), `"locked"`) {
		t.Errorf("locked PUT %d %s", w.Code, w.Body)
	}
	if st.Active().Seq != 1 || st.Filter().On {
		t.Error("a refused PUT changed the filter")
	}

	revealed := false
	api.SetRevealed(func() bool { return revealed })
	if lfReq(get, "GET", "", nil).Code != 200 || lfReq(put, "PUT", `{"seq":1,"filter":{"v":1,"on":true}}`, auth).Code != 403 {
		t.Error("an unset reveal flag stays locked")
	}
	revealed = true

	w = lfReq(get, "GET", "", nil)
	var view struct {
		Locked    bool
		Seq       int
		Filter    lootrules.VaultFilter
		Rows      []lootrules.FilterRow
		Gems      []lootrules.GemRow
		GemGrades []string
		Allowlist []string
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &view) != nil || view.Locked || view.Seq != 1 || view.Filter.On ||
		len(view.Rows) == 0 || len(view.Gems) == 0 || len(view.GemGrades) != 5 || len(view.Filter.Grid) != len(view.Rows) {
		t.Fatalf("GET %d %s", w.Code, w.Body)
	}
	for _, banned := range []string{"count", "would", "preview", "usable", "stat:", "ilvl"} {
		if strings.Contains(w.Body.String(), banned) {
			t.Errorf("the player's answer mentions %q", banned)
		}
	}

	// gates, then a write
	if lfReq(put, "PUT", `{}`, nil).Code != 401 {
		t.Error("no token")
	}
	if lfReq(get, "PUT", `{}`, auth).Code != http.StatusMethodNotAllowed {
		t.Error("PUT on the viewer listener")
	}
	if w := lfReq(put, "PUT", `{"seq":1}`, auth); w.Code != 400 {
		t.Errorf("missing filter %d", w.Code)
	}
	w = lfReq(put, "PUT", `{"seq":1,"filter":{"v":1,"on":true,"grid":{"weapons":["magic"]},"gems":{"ruby":["perfect"]},"never":["Arrows"]}}`, auth)
	if w.Code != 200 || st.Active().Seq != 2 || !st.Filter().On {
		t.Fatalf("PUT %d %s", w.Code, w.Body)
	}
	if w := lfReq(put, "PUT", `{"seq":1,"filter":{"v":1}}`, auth); w.Code != 409 {
		t.Errorf("stale seq %d", w.Code)
	}
	if w := lfReq(put, "PUT", `{"seq":2,"filter":{"v":1,"grid":{"nope":[]}}}`, auth); w.Code != 400 || !strings.Contains(w.Body.String(), "unknown row") {
		t.Errorf("bad row %d %s", w.Code, w.Body)
	}
	// the body is the filter object only: a rule or a field name cannot ride along
	if w := lfReq(put, "PUT", `{"seq":2,"filter":{"v":1,"rules":[{"f":"stat:life"}]}}`, auth); w.Code != 400 || st.Active().Seq != 2 {
		t.Errorf("unknown key %d seq %d", w.Code, st.Active().Seq)
	}
}
