package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/loadout"
)

// fakeLoadoutDesk validates against the real capability table for one class and keeps one file plus one undo step.
type fakeLoadoutDesk struct {
	class   string
	ceiling bool
	rev     int
	cur     *loadout.File
	prev    *loadout.File
}

func (d *fakeLoadoutDesk) revStr() string {
	if d.cur == nil {
		return ""
	}
	return string(rune('a' + d.rev))
}

func (d *fakeLoadoutDesk) View() (LoadoutView, error) {
	f := d.cur
	if f == nil {
		f = loadout.Example(d.class)
	}
	return LoadoutView{Schema: LoadoutSchema, Rev: d.revStr(), Saved: d.cur != nil, CanUndo: d.prev != nil, Class: d.class, Follow: f.Follow, Editable: !d.ceiling}, nil
}

func (d *fakeLoadoutDesk) Put(rev string, b []byte) (LoadoutView, error) {
	if rev != d.revStr() {
		return LoadoutView{}, LoadoutConflict{Rev: d.revStr()}
	}
	f, err := loadout.Decode(b)
	if err != nil {
		return LoadoutView{}, &loadout.Error{Problems: []loadout.Problem{{Code: "body", Slot: -1, Text: err.Error()}}}
	}
	if d.ceiling && f.Follow != loadout.FollowExample {
		return LoadoutView{}, ErrLoadoutCeiling
	}
	caps, err := loadout.DefaultCaps()
	if err != nil {
		return LoadoutView{}, err
	}
	lib := &loadout.Library{Class: d.class, Example: &loadout.Preset{ID: d.class, Class: d.class}}
	if err := loadout.Validate(f, d.class, caps, lib); err != nil {
		return LoadoutView{}, err
	}
	d.prev, d.cur = d.cur, f
	d.rev++
	return d.View()
}

func (d *fakeLoadoutDesk) Undo(rev string) (LoadoutView, error) {
	if rev != d.revStr() {
		return LoadoutView{}, LoadoutConflict{Rev: d.revStr()}
	}
	if d.prev == nil {
		return LoadoutView{}, ErrLoadoutNoUndo
	}
	d.cur, d.prev = d.prev, d.cur
	d.rev++
	return d.View()
}

type loadoutCall struct {
	method, path, body, origin, token, ctype string
}

func (c loadoutCall) do(t *testing.T, h http.Handler) (int, loadoutReply) {
	t.Helper()
	r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
	if c.ctype == "" {
		c.ctype = "application/json"
	}
	r.Header.Set("Content-Type", c.ctype)
	if c.origin != "" {
		r.Header.Set("Origin", c.origin)
	}
	if c.token != "" {
		r.Header.Set("Authorization", "Bearer "+c.token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var rep loadoutReply
	_ = json.Unmarshal(w.Body.Bytes(), &rep)
	return w.Code, rep
}

func loadoutMuxes(a *LoadoutAPI, o AnswerOptions) (view, answer http.Handler) {
	m := http.NewServeMux()
	for _, p := range LoadoutPutRoutes {
		m.Handle(p, a.PutHandler(o))
	}
	for _, p := range LoadoutPostRoutes {
		m.Handle(p, a.PostHandler(o))
	}
	return a.Handler(), m
}

// The routes for two classes: GET on the viewer, PUT and undo on the answer listener, version checks, typed errors.
func TestLoadoutAPI(t *testing.T) {
	o := AnswerOptions{Token: "tok", Origins: []string{"http://view"}}
	for _, tc := range []struct {
		class, own, other string
	}{{"paladin", "Zeal", "Ice Bolt"}, {"sorceress", "Ice Bolt", "Zeal"}} {
		t.Run(tc.class, func(t *testing.T) {
			api := NewLoadoutAPI()
			view, answer := loadoutMuxes(api, o)
			if code, rep := (loadoutCall{method: "GET", path: "/api/loadout"}).do(t, view); code != 503 || rep.Code != "off" {
				t.Fatalf("unbound GET: %d %+v", code, rep)
			}
			d := &fakeLoadoutDesk{class: tc.class}
			api.Bind(d)
			r := httptest.NewRecorder()
			view.ServeHTTP(r, httptest.NewRequest("GET", "/api/loadout", nil))
			var v LoadoutView
			if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &v) != nil || v.Schema != LoadoutSchema || v.Follow != "example" || v.Rev != "" {
				t.Fatalf("GET: %d %s", r.Code, r.Body)
			}
			if code, _ := (loadoutCall{method: "PUT", path: "/api/loadout", body: "{}"}).do(t, view); code != 405 {
				t.Errorf("PUT on the viewer: %d, want 405", code)
			}
			own := `{"rev":"","loadout":{"schema":"didle.loadout/1","class":"` + tc.class + `","follow":"","slots":[{"skill":"` + tc.own + `"}]}}`
			put := loadoutCall{method: "PUT", path: "/api/loadout", body: own, token: "tok", origin: "http://view"}
			for _, bad := range []struct {
				c    loadoutCall
				code int
				want string
			}{
				{loadoutCall{method: "PUT", path: "/api/loadout", body: own}, 401, "token"},
				{loadoutCall{method: "PUT", path: "/api/loadout", body: own, token: "tok", origin: "http://evil"}, 403, "origin"},
				{loadoutCall{method: "PUT", path: "/api/loadout", body: own, token: "tok", ctype: "text/plain"}, 415, "content-type"},
				{loadoutCall{method: "POST", path: "/api/loadout", body: own, token: "tok"}, 405, "method"},
				{loadoutCall{method: "PUT", path: "/api/loadout", body: `{"rev":"","x":1}`, token: "tok"}, 400, "body"},
				{loadoutCall{method: "PUT", path: "/api/loadout", body: strings.Repeat(" ", int(loadoutMaxBody)+2), token: "tok"}, 413, "body"},
			} {
				if code, rep := bad.c.do(t, answer); code != bad.code || rep.Code != bad.want {
					t.Errorf("%+v: %d %q, want %d %q", bad.c, code, rep.Code, bad.code, bad.want)
				}
			}
			code, rep := put.do(t, answer)
			if code != 200 || !rep.OK || rep.Rev == "" || rep.View == nil || rep.View.Follow != "" {
				t.Fatalf("PUT own: %d %+v", code, rep)
			}
			if code, rep := put.do(t, answer); code != 409 || rep.Code != "conflict" || rep.Rev != d.revStr() {
				t.Errorf("stale PUT: %d %+v", code, rep)
			}
			other := `{"rev":"` + d.revStr() + `","loadout":{"schema":"didle.loadout/1","class":"` + tc.class + `","slots":[{"skill":"` + tc.other + `"},{"skill":"Teleport-not-a-skill"}]}}`
			code, rep = loadoutCall{method: "PUT", path: "/api/loadout", body: other, token: "tok"}.do(t, answer)
			if code != 400 || rep.Code != "invalid" || len(rep.Problems) != 2 || rep.Problems[0].Code != loadout.CodeSkillOtherClass || rep.Problems[0].Slot != 0 || rep.Problems[1].Code != loadout.CodeSkillUnknown {
				t.Errorf("invalid PUT: %d %+v", code, rep)
			}
			undo := loadoutCall{method: "POST", path: "/api/loadout/undo", body: `{"rev":"` + d.revStr() + `"}`, token: "tok"}
			if code, rep := undo.do(t, answer); code != 409 || rep.Code != "no-undo" {
				t.Errorf("undo of the first save: %d %+v", code, rep)
			}
			auto := `{"rev":"` + d.revStr() + `","loadout":{"schema":"didle.loadout/1","class":"` + tc.class + `","follow":"example"}}`
			if code, rep := (loadoutCall{method: "PUT", path: "/api/loadout", body: auto, token: "tok"}).do(t, answer); code != 200 || rep.View.Follow != "example" {
				t.Fatalf("back to the example: %d %+v", code, rep)
			}
			undo.body = `{"rev":"` + d.revStr() + `"}`
			if code, rep := undo.do(t, answer); code != 200 || rep.View.Follow != "" {
				t.Errorf("undo: %d %+v", code, rep)
			}
		})
	}
}

// A side-loop class refuses an own list with the plain ceiling code; the unsupported text says only "not supported yet".
func TestLoadoutAPICeilingAndUnsupported(t *testing.T) {
	o := AnswerOptions{}
	api := NewLoadoutAPI()
	_, answer := loadoutMuxes(api, o)
	api.Bind(&fakeLoadoutDesk{class: "necromancer", ceiling: true})
	own := `{"rev":"","loadout":{"schema":"didle.loadout/1","class":"necromancer","slots":[{"skill":"Teeth"}]}}`
	if code, rep := (loadoutCall{method: "PUT", path: "/api/loadout", body: own}).do(t, answer); code != 409 || rep.Code != "ceiling" || !strings.Contains(rep.Error, "follows its example") {
		t.Errorf("ceiling: %d %+v", code, rep)
	}
	api.Bind(&fakeLoadoutDesk{class: "sorceress"})
	bad := `{"rev":"","loadout":{"schema":"didle.loadout/1","class":"sorceress","slots":[{"skill":"Warmth"}]}}`
	code, rep := loadoutCall{method: "PUT", path: "/api/loadout", body: bad}.do(t, answer)
	if code != 400 || len(rep.Problems) != 1 || rep.Problems[0].Code != loadout.CodeSkillUnsupported || !strings.Contains(rep.Problems[0].Text, "not supported yet") {
		t.Errorf("unsupported: %d %+v", code, rep)
	}
}

// The page is served with the CSP even when the loadout is off, and its script and style come from the embedded files.
func TestLoadoutPage(t *testing.T) {
	h := NewLoadoutAPI().Handler()
	for _, p := range []string{"/watch/loadout", "/watch/loadout.js", "/watch/loadout.css"} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest("GET", p, nil))
		if r.Code != 200 || r.Body.Len() == 0 {
			t.Errorf("%s: %d, %d bytes", p, r.Code, r.Body.Len())
		}
	}
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/watch/loadout", nil))
	if r.Header().Get("Content-Security-Policy") == "" || strings.Contains(r.Body.String(), "style=") || strings.Contains(r.Body.String(), "<script>") {
		t.Error("the page has inline code or no CSP")
	}
}
