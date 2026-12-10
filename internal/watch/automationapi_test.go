package watch

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
)

func TestAutomationAPI(t *testing.T) {
	cat, err := automation.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	led := &automation.Ledger{Path: filepath.Join(dir, automation.LedgerFile)}
	g := automation.NewGate(cat, led, func() string { return "Anna" }, filepath.Join(dir, "a.json"), func(string) string { return "" })
	view := AutomationHandler(g)
	ans := AutomationAnswerHandler(g, AnswerOptions{Token: "tok"})

	get := httptest.NewRecorder()
	view.ServeHTTP(get, httptest.NewRequest("GET", "/api/automation", nil))
	if get.Code != 200 || !strings.Contains(get.Body.String(), `"unlocked":false`) || strings.Contains(get.Body.String(), `"unlocked":true`) {
		t.Fatalf("locked listing: %d %s", get.Code, get.Body)
	}
	if rec := httptest.NewRecorder(); func() int {
		view.ServeHTTP(rec, httptest.NewRequest("GET", "/watch/automation.json", nil))
		return rec.Code
	}() != 200 {
		t.Error("string table not served")
	}
	post := func(tok, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/automation/switch", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if tok != "" {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		ans.ServeHTTP(w, r)
		return w
	}
	if w := post("", `{"id":"auto_equip","on":false}`); w.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", w.Code)
	}
	if w := post("tok", `{"id":"auto_equip","on":false}`); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "locked") {
		t.Errorf("a locked switch must be refused: %d %s", w.Code, w.Body)
	}
	if w := post("tok", `{"id":"auto_equip"}`); w.Code != http.StatusBadRequest {
		t.Errorf("a body without on: %d", w.Code)
	}
	for _, f := range cat.Feats() {
		led.Record("Anna", f, false, time.Now())
	}
	if w := post("tok", `{"id":"auto_equip","on":false}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"on":false`) {
		t.Errorf("an unlocked switch: %d %s", w.Code, w.Body)
	}
	if g.Knobs()["resource.gearDecisions"] != 0 || g.Knobs()["quests.autoAll"] != 1 {
		t.Errorf("knobs after the switch: %v", g.Knobs())
	}
}
