package watch

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/lootrules"
)

// Shape goldens, batch 4 (card wiregoldens4): the characters POSTs and rules, the hero points POSTs, the quest verbs and the pacts
// POSTs. Reply fields are read from the handlers and the rigs of their own tests, not from a live bot (U). Not covered here: see
// docs/watch-api.md "Shape goldens, batch 4".

func wg4Body(t *testing.T, w *httptest.ResponseRecorder, want int) []byte {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status %d (want %d): %s", w.Code, want, w.Body)
	}
	return w.Body.Bytes()
}

// GET /api/characters/rules, and the POSTs switch, delete, restore and create: each answers the characters view, a refusal is {code, error}.
func TestContractShapeCharactersPost(t *testing.T) {
	auth := map[string]string{"Authorization": "Bearer tok"}
	o := AnswerOptions{Token: "tok"}
	api, _ := charRig(t, false)
	post := func(route, body string, want int) []byte {
		t.Helper()
		return wg4Body(t, invPost(api.PostHandler(o, route), route, body, auth), want)
	}
	w := httptest.NewRecorder()
	// the rules are static and need no desk
	NewCharactersAPI().RulesHandler().ServeHTTP(w, httptest.NewRequest("GET", CharactersRulesRoute, nil))
	checkShape(t, "app-characters-rules", wg4Body(t, w, 200))

	del := post(CharactersDeleteRoute, `{"name":"Zapp","confirm":"Zapp"}`, 200)
	res := post(CharactersRestoreRoute, `{"archive":"Zapp@20261115T120000Z"}`, 200)
	sw := post(CharactersSwitchRoute, `{"name":"Zapp"}`, 200)
	checkShapeUnion(t, "app-characters-post", del, res, sw)
	checkShape(t, "app-characters-refusal", post(CharactersDeleteRoute, `{"name":"Holy","confirm":"Holy"}`, 409))
}

// POST /api/hero/points/{stat,skill,autopilot}: the points.Reply, a refusal is the same type with a code.
func TestContractShapePointsPost(t *testing.T) {
	r := newPointsRig(t, d2.Paladin)
	stat := wg4Body(t, r.do("/api/hero/points/stat", `{"stat":"vit"}`), 200)
	skill := wg4Body(t, r.do("/api/hero/points/skill", `{"skill":96}`), 200)
	auto := wg4Body(t, r.do("/api/hero/points/autopilot", `{"on":true}`), 200)
	checkShapeUnion(t, "app-points-post", stat, skill, auto)
	checkShape(t, "app-points-refusal", wg4Body(t, r.do("/api/hero/points/skill", `{"skill":9999}`), http.StatusBadRequest))
}

// POST /api/quests/<id>/{auto,handin,cancel,try}: the questboard.Reply (the same type as start); `retry` and `choose` are not reached by this rig.
func TestContractShapeQuestVerbs(t *testing.T) {
	r := newQuestRig(t, "paladin", 6)
	var ok [][]byte
	ok = append(ok, wg4Body(t, r.do("/api/quests/den_of_evil/auto", `{"on":true}`), 200))
	ok = append(ok, wg4Body(t, r.do("/api/quests/den_of_evil/auto", `{"on":true}`), 200)) // already
	if w := r.do("/api/quests/den_of_evil/start", `{}`); w.Code != 200 {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	r.tick(4)
	ok = append(ok, wg4Body(t, r.do("/api/quests/den_of_evil/handin", `{}`), 202))
	checkShapeUnion(t, "app-quests-verb", ok...)
	r2 := newQuestRig(t, "paladin", 6)
	r2.do("/api/quests/den_of_evil/start", `{}`)
	checkShape(t, "app-quests-cancel", wg4Body(t, r2.do("/api/quests/den_of_evil/cancel", `{}`), 200))
	checkShape(t, "app-quests-refusal", wg4Body(t, r2.do("/api/quests/search_for_cain/auto", `{"on":true}`), 409))
}

// POST /api/pacts/{consent,revoke,select,hardcore}: {ok:true}; a refusal is {code, error}.
func TestContractShapePactsPost(t *testing.T) {
	a := NewPactAPI()
	a.Bind(&fakeDesk{})
	h := a.PostHandler(AnswerOptions{Token: "tok"})
	var ok [][]byte
	for _, c := range []struct{ path, body string }{
		{"/api/pacts/consent", `{"pact":"p","rank":1,"awayHours":4,"typed":"ok"}`},
		{"/api/pacts/revoke", `{"pact":"p"}`},
		{"/api/pacts/hardcore", `{"action":"revoke"}`},
	} {
		ok = append(ok, wg4Body(t, pactPost(h, c.path, "tok", "", c.body), 200))
	}
	checkShape(t, "app-pacts-post", ok[0])
	checkShape(t, "app-pacts-refusal", wg4Body(t, pactPost(h, "/api/pacts/hardcore", "tok", "", `{"action":"activate"}`), 501))
}

// GET /api/lootrules and /export, PUT /api/lootrules and POST /undo, over the real store. The preview reply comes from a fake desk
// in the rig (U), so it has no golden.
func TestContractShapeLootRules(t *testing.T) {
	auth := map[string]string{"Authorization": "Bearer tok"}
	opts := AnswerOptions{Token: "tok"}
	st := lootrules.OpenStore(filepath.Join(t.TempDir(), "lr.json"), []string{"Amazon", "Sorceress"})
	api := NewLootRulesAPI()
	api.Bind(&lrToolsDesk{lrDesk: lrDesk{st}})
	get, put, post := api.Handler(), api.PutHandler(opts), api.PostHandler(opts)
	checkShape(t, "app-lootrules", wg4Body(t, lrReq(get, "GET", "", nil), 200))
	checkShape(t, "app-lootrules-export", wg4Body(t, lrPath(get, "GET", "/api/lootrules/export", "", nil), 200))
	body := `{"schema":"lootrules/1","seq":1,"name":"x","limits":{"maxActions":1},"preset":"class:Amazon","options":{"minRune":7},"rules":[]}`
	saved := wg4Body(t, lrReq(put, "PUT", body, auth), 200)
	checkShape(t, "app-lootrules-put", saved)
	checkShape(t, "app-lootrules-undo", wg4Body(t, lrPath(post, "POST", "/api/lootrules/undo", `{"seq":2}`, auth), 200))
	stale := wg4Body(t, lrReq(put, "PUT", body, auth), 409)
	checkShape(t, "app-lootrules-conflict", stale)
}
