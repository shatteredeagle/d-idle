package watch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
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
