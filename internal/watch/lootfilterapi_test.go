package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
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
	if w := lfReq(put, "PUT", `{"seq":1,"filter":{"v":2,"on":true}}`, auth); w.Code != 403 || !strings.Contains(w.Body.String(), `"locked"`) {
		t.Errorf("locked PUT %d %s", w.Code, w.Body)
	}
	if st.Active().Seq != 1 || st.Filter().On {
		t.Error("a refused PUT changed the filter")
	}

	revealed := false
	api.SetRevealed(func() bool { return revealed })
	if lfReq(get, "GET", "", nil).Code != 200 || lfReq(put, "PUT", `{"seq":1,"filter":{"v":2,"on":true}}`, auth).Code != 403 {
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
	w = lfReq(put, "PUT", `{"seq":1,"filter":{"v":2,"on":true,"grid":{"weapons":["magic"]},"gems":{"ruby":["perfect"]},"bases":{"sst":"skip","crs":"keep"}}}`, auth)
	if w.Code != 200 || st.Active().Seq != 2 || !st.Filter().On {
		t.Fatalf("PUT %d %s", w.Code, w.Body)
	}
	if w := lfReq(put, "PUT", `{"seq":1,"filter":{"v":2}}`, auth); w.Code != 409 {
		t.Errorf("stale seq %d", w.Code)
	}
	if w := lfReq(put, "PUT", `{"seq":2,"filter":{"v":2,"grid":{"nope":[]}}}`, auth); w.Code != 400 || !strings.Contains(w.Body.String(), "unknown row") {
		t.Errorf("bad row %d %s", w.Code, w.Body)
	}
	// the body is the filter object only: a rule or a field name cannot ride along
	if w := lfReq(put, "PUT", `{"seq":2,"filter":{"v":2,"rules":[{"f":"stat:life"}]}}`, auth); w.Code != 400 || st.Active().Seq != 2 {
		t.Errorf("unknown key %d seq %d", w.Code, st.Active().Seq)
	}
}

// Card vaultfilterbase: the base item list rides on GET when the bot has one, PUT refuses unknown bases and states, an
// older page's version 1 body and the old name lists with typed errors, and a bot without item tables sends no list.
func TestLootFilterAPIBases(t *testing.T) {
	auth := map[string]string{"Authorization": "Bearer tok"}
	opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	st := lootrules.OpenStore(filepath.Join(t.TempDir(), "lr.json"), []string{"Sorceress", "Amazon"})
	api := NewLootFilterAPI()
	api.Bind(st)
	api.SetRevealed(func() bool { return true })
	get, put := api.Handler(), api.PutHandler(opts)

	// no catalog: the page gets no "bases" key and falls back to the grid only
	w := lfReq(get, "GET", "", nil)
	var v map[string]json.RawMessage
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v["bases"] != nil {
		t.Fatalf("GET without catalog %d %s", w.Code, w.Body)
	}
	if w := lfReq(put, "PUT", `{"seq":1,"filter":{"v":2,"bases":{"xyz":"skip"}}}`, auth); w.Code != 200 {
		t.Errorf("without a catalog only the shape is checked: %d %s", w.Code, w.Body)
	}

	cat := lootrules.BuildCatalog([]lootrules.BaseIn{
		{Code: "orb", Name: "Eagle Orb", Type: "orb", TypeName: "Orb", Chain: []string{"orb", "weap"}, Tier: "normal", Class: "Sorceress"},
		{Code: "ajv", Name: "Maiden Javelin", Type: "ajav", TypeName: "Amazon Javelin", Chain: []string{"ajav", "jave", "weap"}, Tier: "normal", Class: "Amazon"},
	})
	api.SetCatalog(&cat)
	w = lfReq(get, "GET", "", nil)
	var view struct {
		Schema string
		Bases  lootrules.Catalog
		Filter lootrules.VaultFilter
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &view) != nil || view.Schema != LootFilterSchema || len(view.Bases.Slots) != 1 ||
		view.Filter.Bases["xyz"] != "skip" {
		t.Fatalf("GET with catalog %d %s", w.Code, w.Body)
	}
	seq := st.Active().Seq
	for _, tc := range []struct{ name, body, want string }{
		{"unknown base", `{"seq":%d,"filter":{"v":2,"bases":{"orb":"skip","nope":"skip"}}}`, "filter.bases.nope"},
		{"bad state", `{"seq":%d,"filter":{"v":2,"bases":{"orb":"maybe"}}}`, "keep or skip"},
		{"bad code", `{"seq":%d,"filter":{"v":2,"bases":{"O R B":"skip"}}}`, "not an item code"},
		{"old page version", `{"seq":%d,"filter":{"v":1,"on":true}}`, "this build reads 2"},
		{"old name lists", `{"seq":%d,"filter":{"v":2,"never":["Ring"]}}`, "name lists were removed"},
		{"forged note", `{"seq":%d,"filter":{"v":2,"migrated":{"from":1}}}`, ""},
	} {
		w := lfReq(put, "PUT", strings.Replace(tc.body, "%d", strconv.Itoa(seq), 1), auth)
		if tc.want == "" { // accepted, the note is the store's: cleared, not kept
			if w.Code != 200 || st.Filter().Migrated != nil {
				t.Errorf("%s: %d %s", tc.name, w.Code, w.Body)
			}
			seq = st.Active().Seq
			continue
		}
		if w.Code != 400 || !strings.Contains(w.Body.String(), tc.want) || !strings.Contains(w.Body.String(), `"errors"`) || st.Active().Seq != seq {
			t.Errorf("%s: %d %s", tc.name, w.Code, w.Body)
		}
	}
	if w := lfReq(put, "PUT", `{"seq":`+strconv.Itoa(seq)+`,"filter":{"v":2,"on":true,"bases":{"orb":"skip","ajv":"keep"}}}`, auth); w.Code != 200 ||
		st.Filter().Bases["orb"] != "skip" || st.Filter().Bases["ajv"] != "keep" {
		t.Errorf("a good PUT %d %s", w.Code, w.Body)
	}
	if lfReq(get, "PUT", `{}`, auth).Code != http.StatusMethodNotAllowed {
		t.Error("mutations are for the answer listener only")
	}
}
