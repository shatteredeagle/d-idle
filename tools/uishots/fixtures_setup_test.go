package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"d2lod-bot/internal/watch"
)

// The viewer serves /api/plans and the game check for Sorceress and Paladin (they used to be 404).
func TestSetupFixturesAreServed(t *testing.T) {
	m := http.NewServeMux()
	registerSetupFixtures(m)
	for _, class := range []string{"Sorceress", "Paladin"} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("GET", watch.PlansRoute+"?class="+class, nil))
		var v watch.PlansView
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v.Plans) == 0 || !v.Plans[0].Default || len(v.Community) == 0 {
			t.Fatalf("%s: %d %s", class, w.Code, w.Body.String())
		}
	}
	for variant, ready := range map[string]bool{"": true, "nofolder": false, "wrongversion": false, "missing": false} {
		r := httptest.NewRequest("GET", watch.SetupGameCheckRoute, nil)
		r.Header.Set("Referer", "http://x/watch/characters?setupcheck="+variant)
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		var v watch.GameCheckView
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Ready != ready || v.Schema != watch.GameCheckSchema {
			t.Errorf("variant %q: %d %s", variant, w.Code, w.Body.String())
		}
	}
}
