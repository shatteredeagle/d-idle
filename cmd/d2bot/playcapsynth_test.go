package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/playcap"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/watch"
)

// Synthetic park check (Neo checklist item 10, docs/probes/park-synthetic-2026-12-10.md): the real cap on a fake clock, the real
// quest board desk over the scripted fake world, the dashboard glance fetched over HTTP from an in-process hub, and the real
// answer-listener wrapper with the real Resume route.
func TestSynthParkBannerOverHTTPAndResume(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		now := time.Unix(1e6, 0)
		cp := playcap.New(60, func() time.Time { return now }, "")
		run := func(d time.Duration) {
			for e := time.Duration(0); e < d; e += 30 * time.Second {
				now = now.Add(30 * time.Second)
				cp.Tick(true)
			}
		}
		cp.Tick(true)

		b, err := questboard.Load()
		if err != nil {
			t.Fatal(err)
		}
		st, err := questboard.Open(b, t.TempDir(), "Testy")
		if err != nil {
			t.Fatal(err)
		}
		f := questboard.NewFake(b, class, 6)
		x := questboard.NewExec(b, st, f, f, questboard.Options{Enabled: true})
		desk := questboard.NewDesk(b, questboard.DeskConfig{Exec: func() (*questboard.Exec, *questboard.Store) { return x, st }, Class: func() string { return class }})
		var title string
		for _, o := range desk.View().Offers {
			if o.Startable {
				title = o.QuestTitle
				break
			}
		}
		if title == "" {
			t.Fatalf("%s: no startable offer", class)
		}

		sim, err := watch.NewSim(strings.ToLower(class), 1)
		if err != nil {
			t.Fatal(err)
		}
		var src watch.GlanceSources
		for _, fn := range glanceExtra {
			fn(&src, glanceDeps{PlayCap: func() *playcap.Cap { return cp }, Quests: func() *questboard.Desk { return desk }})
		}
		sim.Hub.SetGlanceSources(src)
		view := sim.Hub.ViewHandler()

		glance := func() []watch.GlanceNeed {
			w := httptest.NewRecorder()
			view.ServeHTTP(w, httptest.NewRequest("GET", watch.GlanceRoute, nil))
			var g watch.GlanceView
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &g) != nil {
				t.Fatalf("GET glance %d", w.Code)
			}
			return g.Needs
		}
		parkedRow := func() (watch.GlanceNeed, bool) {
			for _, n := range glance() {
				if n.ID == "playcap:parked" {
					return n, true
				}
			}
			return watch.GlanceNeed{}, false
		}

		run(59 * time.Minute)
		if _, ok := parkedRow(); ok {
			t.Fatalf("%s: banner below the cap", class)
		}
		run(2 * time.Minute)
		n, ok := parkedRow()
		t.Logf("%s banner row: text=%q sub=%q actions=%+v", class, n.Text, n.Sub, n.Actions)
		if !ok || n.Text != "Parked: waiting for you" || n.Sev != "warn" || !strings.Contains(n.Sub, title) || !strings.Contains(n.Sub, "Tap Start") {
			t.Fatalf("%s: banner at the cap %+v %v (hint must name %q)", class, n, ok, title)
		}

		pc := watch.NewPlayCapAPI()
		pc.Bind(capDesk(cp))
		mux := http.NewServeMux()
		mux.Handle(watch.PlayCapRoute, pc.Handler())
		mux.Handle(watch.PlayCapResumeRoute, pc.ResumeHandler(watch.AnswerOptions{}))
		h := pc.Observe(mux)
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", watch.PlayCapResumeRoute, strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
		if w.Code != 200 || cp.Parked() {
			t.Fatalf("%s: Resume: %d parked=%v", class, w.Code, cp.Parked())
		}
		if _, ok := parkedRow(); ok {
			t.Fatalf("%s: banner still shown after Resume", class)
		}
		run(61 * time.Minute)
		if _, ok := parkedRow(); !ok {
			t.Fatalf("%s: the clock did not restart after Resume", class)
		}
	}
}
