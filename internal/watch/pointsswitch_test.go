package watch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/points"
)

// POST /api/respec over HTTP (card planrespecgo): knob off, typed refusals, the free sentence, a stale answer, the audit; two classes.
func TestRespecRouteTwoClasses(t *testing.T) {
	for _, c := range []struct {
		class        d2.Class
		from, target string
	}{{d2.Sorceress, "sor_a", "sor_b"}, {d2.Paladin, "pal_a", "pal_b"}} {
		tok := d2.TokenOpen
		p := d2.Player{Class: c.class, Level: 12, Area: 1, StashGold: 50000}
		tb := points.Tables{Classes: []*data.CharClass{{Name: "Sorceress", Code: "sor"}, {Name: "Paladin", Code: "pal"}}}
		desk := points.NewDesk(points.Config{
			Hero: "Testy", T: tb, Dir: t.TempDir(),
			Builds: func() []points.BuildInfo {
				return []points.BuildInfo{{Name: "sor_a", Class: "sorceress", Tier: points.BuildSupported}, {Name: "sor_b", Class: "sorceress", Tier: points.BuildSupported},
					{Name: "pal_a", Class: "paladin", Tier: points.BuildSupported}, {Name: "pal_b", Class: "paladin", Tier: points.BuildSupported}}
			},
			Player: func() *d2.Player { q := p; return &q },
			Fresh:  func(context.Context) (*d2.Player, error) { q := p; return &q, nil },
		})
		api := NewPointsAPI()
		api.Bind(desk)
		opts := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
		post, lock, view := api.RespecPostHandler(opts), api.BuildPostHandler(opts), api.Handler()
		do := func(body string) (int, points.Reply) {
			w := invPost(post, RespecRoute, body, questAuth)
			var r points.Reply
			json.Unmarshal(w.Body.Bytes(), &r)
			if r.Reason == "" && w.Code >= 400 { // a policy refusal carries "error"
				var m map[string]any
				json.Unmarshal(w.Body.Bytes(), &m)
				r.Reason, _ = m["error"].(string)
			}
			return w.Code, r
		}
		if w := invPost(lock, BuildRoute, `{"build":"`+c.from+`"}`, questAuth); w.Code != 200 {
			t.Fatalf("%s lock: %d %s", c.class, w.Code, w.Body)
		}
		if code, r := do(`{"build":"` + c.target + `","confirm":true}`); code != 409 || r.Code != "off" {
			t.Errorf("%s knob off: %d %+v", c.class, code, r)
		}
		desk.SetSwitch(&points.SwitchHooks{Token: func(int) d2.RespecToken { return tok }})
		if w := invPost(post, RespecRoute, `{"build":"`+c.target+`","confirm":true}`, nil); w.Code != http.StatusUnauthorized {
			t.Errorf("%s no token: %d", c.class, w.Code)
		}
		if code, _ := do(`{"confirm":true}`); code != 400 {
			t.Errorf("%s no build: %d", c.class, code)
		}
		if code, _ := do(`{"build":"` + c.target + `","spend":"plat"}`); code != 400 {
			t.Errorf("%s bad spend: %d", c.class, code)
		}
		w := httptest.NewRecorder()
		view.ServeHTTP(w, httptest.NewRequest("GET", BuildRoute, nil))
		var bv points.BuildView
		json.Unmarshal(w.Body.Bytes(), &bv)
		if bv.Respec.Switch == nil || !bv.Respec.Switch.Legal || bv.Respec.Switch.Spend != "free" || bv.Road == nil || bv.Road.Gold.Button != "ready" {
			t.Fatalf("%s view: %+v road %+v", c.class, bv.Respec, bv.Road)
		}
		if code, r := do(`{"build":"` + c.target + `","spend":"free"}`); code != 409 || !r.NeedsConfirm || !strings.Contains(r.Reason, "free respec at Akara") {
			t.Errorf("%s no confirm: %d %+v", c.class, code, r)
		}
		p.Area = 3 // in the field
		if code, r := do(`{"build":"` + c.target + `","confirm":true,"spend":"free"}`); code != 409 || r.Code != "not_now" || !strings.Contains(r.Reason, "town") {
			t.Errorf("%s field: %d %+v", c.class, code, r)
		}
		p.Area = 1
		tok = d2.TokenUsed // spent meanwhile: the page must not be charged gold it did not read
		if code, r := do(`{"build":"` + c.target + `","confirm":true,"spend":"free"}`); code != 409 || r.Code != "not_now" {
			t.Errorf("%s used, no gold verb: %d %+v", c.class, code, r)
		}
		tok = d2.TokenOpen
		if code, r := do(`{"build":"` + c.target + `","confirm":true,"spend":"free"}`); code != 200 || !r.OK || r.Spend != "free" {
			t.Fatalf("%s order: %d %+v", c.class, code, r)
		}
		if s := desk.Recent(1); len(s) != 1 || s[0].Action != "respec" || !s[0].OK {
			t.Errorf("%s audit: %+v", c.class, s)
		}
		if code, r := do(`{"build":"` + c.target + `","confirm":true}`); code != 409 || !strings.Contains(r.Reason, "already running") {
			t.Errorf("%s second order: %d %+v", c.class, code, r)
		}
	}
}
