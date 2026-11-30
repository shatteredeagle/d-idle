package watch

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/loadout"
)

// previewDesk is the fake desk with a preview: the real loadout.Preview over the real tables for one class.
type previewDesk struct {
	*fakeLoadoutDesk
	known []string
}

func (d previewDesk) Preview(b []byte, preset string, tw map[string]string) (LoadoutPreviewView, error) {
	f, err := loadout.Decode(b)
	if err != nil {
		return LoadoutPreviewView{}, &loadout.Error{Problems: []loadout.Problem{{Code: "bad_file", Slot: -1, Text: err.Error()}}}
	}
	t, _ := loadout.ShippedPreview()
	s, ch, err := t.Situation(preset, tw)
	if err != nil {
		return LoadoutPreviewView{}, &PanelError{Code: "situation", Text: err.Error()}
	}
	caps, _ := loadout.DefaultCaps()
	lib := &loadout.Library{Class: d.class, Example: &loadout.Preset{ID: d.class, Class: d.class}}
	has := func(n string) bool { return n == "Attack" || strings.Contains(strings.Join(d.known, ","), n) }
	r, err := loadout.Preview(t, f, d.class, caps, lib, 20, has, s)
	if err != nil {
		return LoadoutPreviewView{}, err
	}
	return LoadoutPreviewView{Schema: LoadoutPreviewSchema, Preset: preset, Tweaks: ch, Lanes: r.Lanes, Cast: r.Pick(loadout.LaneCast), Aura: r.Pick(loadout.LaneAura)}, nil
}

type fakeAdvisor struct{ v LoadoutAdvisorView }

func (a *fakeAdvisor) Advisor() (LoadoutAdvisorView, error) { return a.v, nil }
func (a *fakeAdvisor) SetAdvisor(c LoadoutAdvisorChange) (LoadoutAdvisorView, error) {
	switch {
	case c.Show != nil:
		a.v.Show = *c.Show
	case c.Dismiss != "":
		a.v.Dismissed = append(a.v.Dismissed, c.Dismiss)
	default:
		return a.v, &PanelError{Code: "body", Text: "send show, dismiss or restore"}
	}
	return a.v, nil
}

type fakeSurvival struct {
	rev      string
	measured bool
	c        loadout.SurvivalChoice
}

func (s *fakeSurvival) view() LoadoutSurvivalView {
	t, _ := loadout.ShippedSurvival()
	return LoadoutSurvivalView{Schema: LoadoutSurvivalSchema, Rev: s.rev, Choice: s.c, Table: SurvivalWordsOf(t)}
}
func (s *fakeSurvival) Survival() (LoadoutSurvivalView, error) { return s.view(), nil }
func (s *fakeSurvival) PutSurvival(rev string, c loadout.SurvivalChoice) (LoadoutSurvivalView, error) {
	if s.measured {
		return LoadoutSurvivalView{}, ErrLoadoutMeasured
	}
	if rev != s.rev {
		return LoadoutSurvivalView{}, LoadoutConflict{Rev: s.rev}
	}
	t, _ := loadout.ShippedSurvival()
	c, err := t.Check(c)
	if err != nil {
		return LoadoutSurvivalView{}, err
	}
	s.c, s.rev = c, s.rev+"x"
	return s.view(), nil
}

// Every panel route: 503 "off" without its desk (an older bot), the preview a read-only POST on the viewer for two
// classes, the advisor and survival writes only on the answer listener behind the token, typed errors.
func TestLoadoutPanelsAPI(t *testing.T) {
	o := AnswerOptions{Token: "tok", Origins: []string{"http://view"}}
	api := NewLoadoutAPI()
	view, answer := loadoutMuxes(api, o)
	api.Bind(&fakeLoadoutDesk{class: "paladin"}) // an older desk: no preview
	for _, c := range []loadoutCall{{method: "GET", path: LoadoutPreviewRoute}, {method: "POST", path: LoadoutPreviewRoute, body: `{"loadout":{}}`},
		{method: "GET", path: LoadoutAdvisorRoute}, {method: "GET", path: LoadoutSurvivalRoute}} {
		if code, rep := c.do(t, view); code != 503 || rep.Code != "off" {
			t.Errorf("%s %s without a desk: %d %+v", c.method, c.path, code, rep)
		}
	}
	for _, tc := range []struct{ class, list, preset, cast, skipped string }{
		{"paladin", `[{"skill":"Zeal"},{"skill":"Holy Bolt"}]`, "lowmana", "", "Zeal"},
		{"sorceress", `[{"skill":"Lightning"},{"skill":"Ice Bolt"}]`, "boss", "Ice Bolt", "Lightning"},
	} {
		api.Bind(previewDesk{&fakeLoadoutDesk{class: tc.class}, []string{"Zeal", "Holy Bolt", "Ice Bolt", "Lightning"}})
		r := httptest.NewRecorder()
		view.ServeHTTP(r, httptest.NewRequest("GET", LoadoutPreviewRoute, nil))
		var sit LoadoutSituations
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &sit) != nil || len(sit.Presets) != 6 || !strings.HasPrefix(sit.Intro, "This shows which skill") {
			t.Fatalf("situations: %d %s", r.Code, r.Body)
		}
		body := `{"loadout":{"schema":"didle.loadout/1","class":"` + tc.class + `","slots":` + tc.list + `},"preset":"` + tc.preset + `"}`
		r = httptest.NewRecorder()
		req := httptest.NewRequest("POST", LoadoutPreviewRoute, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		view.ServeHTTP(r, req)
		var pv LoadoutPreviewView
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &pv) != nil || pv.Cast != tc.cast || pv.Lanes[0].Rows[0].Skill != tc.skipped || pv.Lanes[0].Rows[0].State != loadout.RowSkipped {
			t.Errorf("%s preview: %d %s", tc.class, r.Code, r.Body)
		}
		if code, rep := (loadoutCall{method: "POST", path: LoadoutPreviewRoute, body: `{"loadout":{"schema":"didle.loadout/1","class":"` + tc.class + `"},"preset":"nope"}`}).do(t, view); code != 400 || rep.Code != "situation" {
			t.Errorf("unknown preset: %d %+v", code, rep)
		}
		if code, rep := (loadoutCall{method: "POST", path: LoadoutPreviewRoute, body: body, ctype: "text/plain"}).do(t, view); code != 415 || rep.Code != "content-type" {
			t.Errorf("preview as text: %d %+v", code, rep)
		}
	}
	if code, _ := (loadoutCall{method: "PUT", path: LoadoutPreviewRoute, body: "{}"}).do(t, view); code != 405 {
		t.Errorf("PUT preview on the viewer: %d", code)
	}
	adv, surv := &fakeAdvisor{v: LoadoutAdvisorView{Schema: LoadoutAdvisorSchema, Caption: "Not yet earned"}}, &fakeSurvival{c: loadout.SurvivalChoice{Dial: "balanced", Stops: []int{2, 2, 2}}}
	api.BindPanels(adv, surv)
	if code, _ := (loadoutCall{method: "PUT", path: LoadoutAdvisorRoute, body: `{"show":true}`}).do(t, view); code != 405 {
		t.Errorf("advisor PUT on the viewer: %d", code)
	}
	if code, rep := (loadoutCall{method: "PUT", path: LoadoutAdvisorRoute, body: `{"show":true}`}).do(t, answer); code != 401 || rep.Code != "token" {
		t.Errorf("advisor PUT without token: %d %+v", code, rep)
	}
	if code, _ := (loadoutCall{method: "PUT", path: LoadoutAdvisorRoute, body: `{"show":true}`, token: "tok"}).do(t, answer); code != 200 || !adv.v.Show {
		t.Errorf("advisor show: %d %+v", code, adv.v)
	}
	if code, rep := (loadoutCall{method: "PUT", path: LoadoutAdvisorRoute, body: `{}`, token: "tok"}).do(t, answer); code != 400 || rep.Code != "body" {
		t.Errorf("advisor empty: %d %+v", code, rep)
	}
	put := func(body string) (int, loadoutReply) {
		return loadoutCall{method: "PUT", path: LoadoutSurvivalRoute, body: body, token: "tok"}.do(t, answer)
	}
	if code, _ := put(`{"rev":"","dial":"custom","base":"aggressive","stops":[3,3,4]}`); code != 200 || surv.c.Dial != "custom" || surv.c.Base != "aggressive" {
		t.Errorf("survival custom: %d %+v", code, surv.c)
	}
	if code, rep := put(`{"rev":"","dial":"balanced"}`); code != 409 || rep.Code != "conflict" {
		t.Errorf("stale: %d %+v", code, rep)
	}
	if code, rep := put(`{"rev":"x","dial":"reckless"}`); code != 400 || rep.Code != "dial" {
		t.Errorf("unknown dial: %d %+v", code, rep)
	}
	surv.measured = true
	if code, rep := put(`{"rev":"x","dial":"balanced"}`); code != 409 || rep.Code != "measured" {
		t.Errorf("measured: %d %+v", code, rep)
	}
	r := httptest.NewRecorder()
	view.ServeHTTP(r, httptest.NewRequest("GET", LoadoutSurvivalRoute, nil))
	if r.Code != 200 || strings.Contains(r.Body.String(), "combat.") || strings.Contains(r.Body.String(), `"ends":[8`) {
		t.Errorf("survival GET shows no knob and no number: %d %s", r.Code, r.Body)
	}
}
