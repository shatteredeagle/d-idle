package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/watch"
)

// The recipe book is wired onto the cube desk and its route (card vaultrecipes). Without game tables the route says the
// recipes are not loaded; with the tabs knob off it says so; the desk hook is set either way.
func TestRecipeWire(t *testing.T) {
	home := vaultHomeFor(t.TempDir())
	on := false
	home.setTabs(func() bool { return on })
	desk := &vaultcube.Desk{}
	wireRecipes(desk, home, nil, func() string { return "Sorc" }, nil)
	if desk.OnDone == nil {
		t.Fatal("the desk hook is not set")
	}
	desk.OnDone(&vaultcube.Order{}, []vault.Rec{{}}) // no tables, no hero file: harmless

	get := func() (int, string) {
		rec := httptest.NewRecorder()
		vaultRecipesAPI.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, watch.VaultRecipesRoute, nil))
		return rec.Code, rec.Body.String()
	}
	if code, body := get(); code != http.StatusConflict || !strings.Contains(body, `"tabs_off"`) {
		t.Errorf("tabs off: %d %s", code, body)
	}
	on = true
	if code, body := get(); code != http.StatusServiceUnavailable || !strings.Contains(body, `"nobook"`) {
		t.Errorf("no tables: %d %s", code, body)
	}
	if recipeUnlocked("cuberecipesnow") {
		t.Error("the filter is locked before the ladder exists")
	}
}
