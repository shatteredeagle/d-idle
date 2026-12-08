package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setupGet(h http.Handler, url string) (int, string) {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
	return w.Code, w.Body.String()
}

func TestPlansAnyClass(t *testing.T) {
	h := NewSetupAPI().PlansHandler()
	for class, want := range map[string]string{"Paladin": "paladin_hammerdin", "Sorceress": "sorceress_fire", "necromancer": "necromancer_bone"} {
		code, body := setupGet(h, PlansRoute+"?class="+class)
		if code != 200 {
			t.Fatalf("%s: %d %s", class, code, body)
		}
		var v PlansView
		if err := json.Unmarshal([]byte(body), &v); err != nil || v.Schema != PlansSchema || v.Class != strings.ToLower(class) {
			t.Fatalf("%s: %v %+v", class, err, v)
		}
		found := false
		for _, p := range v.Plans {
			found = found || p.ID == want
			if p.Class != v.Class || p.Name == "" {
				t.Errorf("%s: %+v", class, p)
			}
		}
		if !found {
			t.Errorf("%s: no %s in %+v", class, want, v.Plans)
		}
		if !strings.Contains(body, `"playStyle"`) || !strings.Contains(body, `"proof"`) {
			t.Errorf("%s: playStyle and proof must always be present: %s", class, body)
		}
	}
	code, body := setupGet(h, PlansRoute+"?class=Warlock")
	if code != 400 || !strings.Contains(body, "Warlock") {
		t.Errorf("unknown class must be named: %d %s", code, body)
	}
	if code, _ := setupGet(h, PlansRoute); code != 400 {
		t.Errorf("no class: %d", code)
	}
}

func TestGameCheckRoute(t *testing.T) {
	a := NewSetupAPI()
	_, body := setupGet(a.GameCheckHandler(), SetupGameCheckRoute)
	var v GameCheckView
	if err := json.Unmarshal([]byte(body), &v); err != nil || v.Schema != GameCheckSchema || v.Installed || v.Ready || v.Verdict != "no_folder" {
		t.Fatalf("unset: %v %s", err, body)
	}
	dir := t.TempDir()
	a.BindGameDir(func() string { return dir })
	_, body = setupGet(a.GameCheckHandler(), SetupGameCheckRoute)
	if strings.Contains(body, dir) {
		t.Errorf("the reply carries the folder path: %s", body)
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil || v.Ready || v.Installed {
		t.Errorf("empty folder: %v %s", err, body)
	}
	w := httptest.NewRecorder()
	a.GameCheckHandler().ServeHTTP(w, httptest.NewRequest("POST", SetupGameCheckRoute, nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", w.Code)
	}
}

// The plan list: vetted plans first in catalogue order with the default flag on the first (never "no plan"), the
// community orders apart and never default, every card with its three "You will see" lines, distinct style words.
func TestPlansFactsAndOrder(t *testing.T) {
	h := NewSetupAPI().PlansHandler()
	for class, first := range map[string]string{"Paladin": "paladin_hammerdin", "Sorceress": "sorceress_blizzard", "Necromancer": "necromancer_summoner"} {
		_, body := setupGet(h, PlansRoute+"?class="+class)
		var v PlansView
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatal(err)
		}
		if v.Default != first || len(v.Plans) == 0 || v.Plans[0].ID != first || !v.Plans[0].Default {
			t.Errorf("%s: default %q, first %+v", class, v.Default, v.Plans)
		}
		styles := map[string]bool{}
		for i, p := range v.Plans {
			if p.Default != (i == 0) || p.Group != "vetted" {
				t.Errorf("%s: %s default %v group %q", class, p.ID, p.Default, p.Group)
			}
			if p.Facts == nil || len(p.Facts.YouWillSee) != 3 || p.Facts.YouWillSee[0].CLvl != 12 || p.Facts.YouWillSee[1].CLvl != 18 || p.Facts.YouWillSee[2].CLvl != 30 {
				t.Fatalf("%s: %s facts %+v", class, p.ID, p.Facts)
			}
			if p.ShortName == "" || strings.HasPrefix(strings.ToLower(p.ShortName), strings.ToLower(class)) || p.Facts.Sentence == "" || p.PlayStyle == "" {
				t.Errorf("%s: %s names %q / %q", class, p.ID, p.ShortName, p.PlayStyle)
			}
			if styles[p.PlayStyle] {
				t.Errorf("%s: style %q repeats", class, p.PlayStyle)
			}
			styles[p.PlayStyle] = true
		}
		if len(v.Community) == 0 {
			t.Errorf("%s: no community orders", class)
		}
		for _, o := range v.Community {
			if o.Group != "community" || o.Name == "" || o.Description == "" || o.Facts == nil || len(o.Facts.YouWillSee) != 3 {
				t.Errorf("%s: order %+v", class, o)
			}
		}
		for _, bad := range []string{"normal30", "endgame90", "_normal", "paladin-normal"} {
			if strings.Contains(body, `"text":"`) && strings.Contains(strings.Join(allYouWillSee(v), " "), bad) {
				t.Errorf("%s: raw id %q in player text", class, bad)
			}
		}
		if strings.Contains(body, `"stars"`) || strings.Contains(body, `"pros"`) {
			t.Errorf("%s: ratings or pros leaked into /api/plans", class)
		}
	}
}

func allYouWillSee(v PlansView) []string {
	var out []string
	for _, p := range v.Plans {
		for _, m := range p.Facts.YouWillSee {
			out = append(out, m.Text)
		}
	}
	for _, o := range v.Community {
		for _, m := range o.Facts.YouWillSee {
			out = append(out, m.Text)
		}
	}
	return out
}

// The hero's own plan block carries the facts of the table it follows.
func TestHeroPlanCarriesFacts(t *testing.T) {
	hp := PlanForTable("paladin-normal30-v2", "paladin")
	if hp == nil || hp.Facts == nil || len(hp.Facts.YouWillSee) != 3 || hp.Facts.ToLevel != 30 {
		t.Fatalf("%+v", hp)
	}
	if PlanForTable("sorceress_normal30", "paladin") != nil {
		t.Error("a table of another class must not name the hero's plan")
	}
}
