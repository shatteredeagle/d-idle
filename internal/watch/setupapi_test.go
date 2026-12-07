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
