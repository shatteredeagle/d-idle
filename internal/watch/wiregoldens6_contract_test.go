package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/questboard"
)

// Shape goldens, batch 6 (card wiregoldens6): POST /api/quests/<id>/retry and GET /api/lootrules/shadow. Reply fields are
// read from the handlers (U), not from a live bot. See docs/watch-api.md "Shape goldens, batch 6".

// POST /api/quests/<id>/retry on a chunk the board parked for real: the quest starts, the next decision is reported as a
// step that spent the own-exit budget (the same path the bot takes), so the store parks it as gave_up.
func TestContractShapeQuestsRetry(t *testing.T) {
	r := newQuestRig(t, "paladin", 6)
	if w := r.do("/api/quests/den_of_evil/start", `{}`); w.Code != 200 {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	d, err := r.x.Next()
	if err != nil || d.Quest != "den_of_evil" {
		t.Fatalf("next: %+v %v", d, err)
	}
	r.x.Report(d, questboard.StepResult{Outcome: questboard.StepFailed, Why: "own exits spent", Code: questboard.CodeOwnExitBudget})
	st, err := r.x.State()
	if err != nil {
		t.Fatal(err)
	}
	parked := false
	for _, v := range st.Views {
		for _, c := range v.Chunks {
			parked = parked || v.ID == "den_of_evil" && c.State == questboard.Blocked
		}
	}
	if !parked {
		t.Fatalf("the chunk did not park: %+v", st.Views)
	}
	w := r.do("/api/quests/den_of_evil/retry", `{}`)
	if w.Code != 200 {
		t.Fatalf("retry: %d %s", w.Code, w.Body)
	}
	checkShape(t, "app-quests-retry", w.Body.Bytes())
}

// GET /api/lootrules/shadow with the real report type (loot.Shadow over the starter preset, as cmd/d2bot binds it). No item
// went through the pass here, so topRules is null (left out of the golden) and scopes is empty: the rows are not pinned (U).
func TestContractShapeLootShadow(t *testing.T) {
	a := NewLootShadowAPI()
	sh := loot.NewShadow(lootrules.Starter())
	a.Bind(func() any { return sh.Report(true) })
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/lootrules/shadow", nil))
	var doc map[string]any
	if err := json.Unmarshal(wg4Body(t, w, http.StatusOK), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["topRules"] != nil {
		t.Fatalf("topRules is no longer null on an idle shadow: pin its row shape: %v", doc["topRules"])
	}
	delete(doc, "topRules") // a null path is noise; the rows are read from loot.ShadowRule, not pinned
	body, _ := json.Marshal(doc)
	checkShape(t, "app-lootrules-shadow", body)
}
