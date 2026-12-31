package watch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/loadoutwords"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/unlock"
)

// Shape goldens, batch 5 (card wiregoldens5): the loadout panels, loot rules preview/import, the quest choose verbs and the hero
// build POSTs. Reply fields are read from the handlers and the rigs of their own tests, not from a live bot (U). Not covered here:
// see docs/watch-api.md "Shape goldens, batch 5".

func wg5Do(t *testing.T, h http.Handler, c loadoutCall, want int) []byte {
	t.Helper()
	r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
	r.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		r.Header.Set("Authorization", "Bearer "+c.token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return wg4Body(t, w, want)
}

// GET/POST /api/loadout/preview, GET/PUT /api/loadout/{advisor,survival}, PUT and POST /api/loadout/undo.
func TestContractShapeLoadoutPanels(t *testing.T) {
	o := AnswerOptions{Token: "tok", Origins: []string{"http://view"}}
	api := NewLoadoutAPI()
	view, answer := loadoutMuxes(api, o)
	desk := previewDesk{&fakeLoadoutDesk{class: "sorceress"}, []string{"Ice Bolt", "Lightning"}}
	api.Bind(desk)
	adv := &fakeAdvisor{v: LoadoutAdvisorView{Schema: LoadoutAdvisorSchema, Caption: "Not yet earned"}}
	surv := &fakeSurvival{c: loadout.SurvivalChoice{Dial: "balanced", Stops: []int{2, 2, 2}}}
	api.BindPanels(adv, surv)
	get := func(path string) []byte { return wg5Do(t, view, loadoutCall{method: "GET", path: path}, 200) }
	put := func(path, body string) []byte {
		return wg5Do(t, answer, loadoutCall{method: "PUT", path: path, body: body, token: "tok"}, 200)
	}

	checkShape(t, "app-loadout-preview-situations", get(LoadoutPreviewRoute))
	body := `{"loadout":{"schema":"didle.loadout/1","class":"sorceress","slots":[{"skill":"Lightning"},{"skill":"Ice Bolt"}]},"preset":"boss"}`
	checkShape(t, "app-loadout-preview", wg5Do(t, view, loadoutCall{method: "POST", path: LoadoutPreviewRoute, body: body}, 200))
	checkShape(t, "app-loadout-advisor", get(LoadoutAdvisorRoute))
	checkShape(t, "app-loadout-advisor-put", put(LoadoutAdvisorRoute, `{"show":true}`))
	checkShape(t, "app-loadout-survival", get(LoadoutSurvivalRoute))
	checkShape(t, "app-loadout-survival-put", put(LoadoutSurvivalRoute, `{"rev":"","dial":"custom","base":"aggressive","stops":[3,3,4]}`))
	checkShape(t, "app-loadout-refusal", wg5Do(t, answer, loadoutCall{method: "POST", path: "/api/loadout/undo", body: `{"rev":""}`, token: "tok"}, 409))

	saved := wg5Do(t, answer, loadoutCall{method: "PUT", path: "/api/loadout", token: "tok",
		body: `{"rev":"","loadout":{"schema":"didle.loadout/1","class":"sorceress","follow":"","slots":[{"skill":"Ice Bolt"}]}}`}, 200)
	checkShape(t, "app-loadout-put", saved)
	wg5Do(t, answer, loadoutCall{method: "PUT", path: "/api/loadout", token: "tok",
		body: `{"rev":"b","loadout":{"schema":"didle.loadout/1","class":"sorceress","follow":"","slots":[{"skill":"Ice Bolt"},{"skill":"Attack"}]}}`}, 200)
	checkShape(t, "app-loadout-undo", wg5Do(t, answer, loadoutCall{method: "POST", path: "/api/loadout/undo", body: `{"rev":"c"}`, token: "tok"}, 200))
}

// GET and POST /api/loadout/words over the real account with a fake payer (as TestLoadoutWordsAPI).
func TestContractShapeLoadoutWords(t *testing.T) {
	o := AnswerOptions{Token: "tok", Origins: []string{"http://view"}}
	api := NewLoadoutAPI()
	view, answer := loadoutMuxes(api, o)
	acct, err := loadoutwords.New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	acct.Profile, acct.Hero, acct.Payer = "acct", func() string { return "Palli" }, &wordsPayer{stash: 3000}
	acct.Upkeep = func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{}, 0, nil }
	api.BindWords(acct)
	for _, ev := range []unlock.Event{{Type: unlock.EvCodexFirst, Sub: "champion", Name: "x"}, {Type: unlock.EvLevel, N: 6}} {
		if err := acct.Observe(ev); err != nil {
			t.Fatal(err)
		}
	}
	checkShape(t, "app-loadout-words", wg5Do(t, view, loadoutCall{method: "GET", path: LoadoutWordsRoute}, 200))
	checkShape(t, "app-loadout-words-post", wg5Do(t, answer, loadoutCall{method: "POST", path: LoadoutWordsRoute, token: "tok", body: `{"word":"mana","key":"k1","price":2500}`}, 200))
	checkShape(t, "app-loadout-words-refusal", wg5Do(t, answer, loadoutCall{method: "POST", path: LoadoutWordsRoute, token: "tok", body: `{"word":"far","key":"k2"}`}, 403))
}

// POST /api/lootrules/{preview,import}: the preview reply is the fake desk's PreviewDoc (U), import answers {ok, seq} like undo.
func TestContractShapeLootRulesTools(t *testing.T) {
	auth := map[string]string{"Authorization": "Bearer tok"}
	opts := AnswerOptions{Token: "tok"}
	st := lootrules.OpenStore(filepath.Join(t.TempDir(), "lr.json"), []string{"Amazon", "Sorceress"})
	api := NewLootRulesAPI()
	api.Bind(&lrToolsDesk{lrDesk: lrDesk{st}})
	post := api.PostHandler(opts)
	checkShape(t, "app-lootrules-preview", wg4Body(t, lrPath(post, "POST", "/api/lootrules/preview", `{"preset":"starter"}`, auth), 200))
	exp, err := st.Export()
	if err != nil {
		t.Fatal(err)
	}
	checkShape(t, "app-lootrules-import", wg4Body(t, lrPath(post, "POST", "/api/lootrules/import?seq=1", string(exp), auth), 200))
	checkShape(t, "app-lootrules-tools-refusal", wg4Body(t, lrPath(post, "POST", "/api/lootrules/import", string(exp), auth), 400))
}

// POST /api/quests/<id>/choose[/cancel|skip] on the choice rig; the questboard.Reply with pending, a refusal is {ok:false, code, ...}.
func TestContractShapeQuestChoose(t *testing.T) {
	const p = "/api/quests/tools_of_the_trade/"
	cr := newChoiceRig(t, "Sorceress")
	nonce, _, _ := cr.card()
	cr.src.hold = make(chan struct{}) // keeps the spend in flight so the second pick meets choice_taken, not reward_spent
	defer close(cr.src.hold)
	var oks [][]byte
	oks = append(oks, wg4Body(t, cr.do(p+"choose/skip", `{"chunk":"malus"}`), 200))
	oks = append(oks, wg4Body(t, cr.do(p+"choose/cancel", `{"chunk":"malus"}`), 200))
	oks = append(oks, wg4Body(t, cr.do(p+"choose", `{"chunk":"malus","item":7,"nonce":"`+nonce+`","confirm":true}`), 202))
	checkShapeUnion(t, "app-quests-choose", oks...)
	checkShape(t, "app-quests-choose-refusal", wg4Body(t, cr.do(p+"choose", `{"chunk":"malus","item":8,"nonce":"`+nonce+`","confirm":true}`), 409))
}

// POST /api/hero/build and /api/hero/build/autospend: the build desk reply (points rig, two classes in their own tests).
func TestContractShapeHeroBuildPost(t *testing.T) {
	r := newPointsRig(t, d2.Sorceress)
	api := NewPointsAPI()
	api.Bind(r.desk)
	opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	lock, auto := api.BuildPostHandler(opts), api.AutoSpendPostHandler(opts)
	locked := wg4Body(t, invPost(lock, BuildRoute, `{"build":"sor_a"}`, questAuth), 200)
	paused := wg4Body(t, invPost(auto, AutoSpendRoute, `{"on":false,"rev":1}`, questAuth), 200)
	checkShapeUnion(t, "app-hero-build-post", locked, paused)
	checkShape(t, "app-hero-build-refusal", wg4Body(t, invPost(auto, AutoSpendRoute, `{"on":false}`, questAuth), 400))
}
