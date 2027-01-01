package watch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/playcap"
)

// Shape goldens for the /api routes the UI reads that had none (card wiregoldens). Each pins the idle reply; where a field is
// optional the test also feeds the loaded reply and pins the union, as TestContractShapeOnboarding does.

func wgBody(t *testing.T, h http.Handler, method, path, body string) []byte {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer tok")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
	}
	return w.Body.Bytes()
}

// GET /api/automation: the locked idle listing plus one unlocked, switched-on row (adds scope).
func TestContractShapeAutomation(t *testing.T) {
	tr, led := treeRig(t, "Anna", nil)
	idle := wgBody(t, AutomationHandler(tr.Gate), "GET", "/api/automation", "")
	led.Record("Anna", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	loaded := wgBody(t, AutomationHandler(tr.Gate), "GET", "/api/automation", "")
	checkShapeUnion(t, "app-automation", idle, loaded)
}

// POST /api/automation/switch: the 200 reply of an unlocked automation.
func TestContractShapeAutomationSwitch(t *testing.T) {
	tr, led := treeRig(t, "Anna", nil)
	led.Record("Anna", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	body := wgBody(t, AutomationAnswerHandler(tr.Gate, AnswerOptions{Token: "tok"}), "POST", "/api/automation/switch", `{"id":"auto_quests","on":false}`)
	checkShape(t, "app-automation-switch", body)
}

type wgCapDesk struct{ v playcap.View }

func (d wgCapDesk) View() any  { return d.v }
func (d wgCapDesk) Act(string) {}

func wgCap(parked bool) PlayCapDesk {
	v := playcap.View{Schema: "watch.playcap/1", Enabled: true, Minutes: 30, RemainingSec: 1800}
	if parked {
		now := time.Unix(1e9, 0)
		v.Parked, v.RemainingSec, v.ParkedSince = true, 0, &now
	}
	return wgCapDesk{v}
}

// GET /api/playcap: running clock plus the parked one (adds parkedSince).
func TestContractShapePlayCap(t *testing.T) {
	get := func(p bool) []byte {
		a := NewPlayCapAPI()
		a.Bind(wgCap(p))
		return wgBody(t, a.Handler(), "GET", PlayCapRoute, "")
	}
	checkShapeUnion(t, "app-playcap", get(false), get(true))
}

// POST /api/playcap/resume: {ok, playcap}.
func TestContractShapePlayCapResume(t *testing.T) {
	a := NewPlayCapAPI()
	a.Bind(wgCap(true))
	body := wgBody(t, a.ResumeHandler(AnswerOptions{Token: "tok"}), "POST", PlayCapResumeRoute, `{}`)
	checkShape(t, "app-playcap-resume", body)
}

// GET /api/plans?class=: one class floor; the paladin catalogue adds nothing optional by design but is unioned anyway.
func TestContractShapePlans(t *testing.T) {
	h := NewSetupAPI().PlansHandler()
	checkShapeUnion(t, "app-plans", wgBody(t, h, "GET", "/api/plans?class=Sorceress", ""), wgBody(t, h, "GET", "/api/plans?class=Paladin", ""))
}

// GET /api/orders: idle (no orders) plus one queued order.
func TestContractShapeOrders(t *testing.T) {
	idle := newRig(t, "sorceress")
	loaded := newRigC(t)
	checkShapeUnion(t, "app-orders", idle.get("/api/orders", nil).Body.Bytes(), loaded.get("/api/orders", nil).Body.Bytes())
}

// GET /api/thoughts: idle rig plus one that ran an order for a few steps.
func TestContractShapeThoughts(t *testing.T) {
	idle := newRig(t, "sorceress")
	loaded := newRigC(t)
	checkShapeUnion(t, "app-thoughts", idle.get("/api/thoughts", nil).Body.Bytes(), loaded.get("/api/thoughts", nil).Body.Bytes())
}

// GET /api/whyline.
func TestContractShapeWhyline(t *testing.T) {
	idle := newRig(t, "sorceress")
	loaded := newRigC(t)
	checkShapeUnion(t, "app-whyline", idle.get("/api/whyline", nil).Body.Bytes(), loaded.get("/api/whyline", nil).Body.Bytes())
}

// GET /api/explain: off (no source) and on; the explain value is the bot's type (bot.ExplainView), not pinned here.
func TestContractShapeExplain(t *testing.T) {
	r := newRig(t, "sorceress")
	off := r.get(ExplainRoute, nil).Body.Bytes()
	r.sim.Hub.SetExplainSource(func() any { return map[string]any{} })
	on := r.get(ExplainRoute, nil).Body.Bytes()
	checkShapeUnion(t, "app-explain", off, on)
}

// GET /api/return (the return screen data) of the retRig, which has an away log with an area change and a kill.
func TestContractShapeReturn(t *testing.T) {
	r := newRetRig(t, "sorceress", "")
	checkShape(t, "app-return", r.get("/api/return", "").Body.Bytes())
}

// GET /api/skills: both classes of the fake tables.
func TestContractShapeSkills(t *testing.T) {
	var bodies [][]byte
	for _, c := range []struct{ class, name string }{{"pal", "Paladin"}, {"sor", "Sorceress"}} {
		api := NewSkillsAPI()
		api.Bind(fakeSkills{skillsFixture(c.class, c.name, 20, 3)})
		bodies = append(bodies, wgBody(t, api.Handler(), "GET", "/api/skills", ""))
	}
	checkShapeUnion(t, "app-skills", bodies...)
}

// GET /api/merc: dead and alive; POST /api/merc/revive: the queued reply.
func TestContractShapeMerc(t *testing.T) {
	get := func(r *mercRig) (*MercAPI, []byte) {
		api := NewMercAPI()
		api.Bind(r)
		return api, wgBody(t, api.Handler(), "GET", "/api/merc", "")
	}
	dead := newMercRig("Paladin", 10, 750, merc.MercState{Known: true, Owned: true, Level: 10})
	api, b1 := get(dead)
	_, b2 := get(newMercRig("Paladin", 10, 5000, merc.MercState{Known: true, Owned: true, Alive: true, Level: 17, LifePct: 64}))
	_, b3 := get(newMercRig("Paladin", 10, 5000, merc.MercState{}))
	checkShapeUnion(t, "app-merc", b1, b2, b3)
	revive := wgBody(t, api.PostHandler(AnswerOptions{Token: "tok"}), "POST", "/api/merc/revive", `{}`)
	checkShape(t, "app-merc-revive", revive)
}

// GET /api/unlocks/next: the first locked entry, and null once none is left.
func TestContractShapeUnlocksNext(t *testing.T) {
	r, _ := unlockRig(t, "Sorceress")
	_, first := r.do("GET", r.view, UnlocksNextRoute, funToken, "")
	checkShape(t, "app-unlocks-next", first)
}

// GET /api/hello?n=: the proof reply.
func TestContractShapeHello(t *testing.T) {
	h := HelloGate("tok", http.NotFoundHandler())
	checkShape(t, "app-hello", wgBody(t, h, "GET", HelloRoute+"?n=abcdefgh12345678", ""))
}
