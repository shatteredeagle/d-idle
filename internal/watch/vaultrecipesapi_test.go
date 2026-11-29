package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/cuberecipes"
	"d2lod-bot/internal/data"
)

type noCat struct{}

func (noCat) TypeOf(string) (string, bool) { return "", false }
func (noCat) IsA(string, string) bool      { return false }

func recipeService(t *testing.T, hero string, on bool) (*cuberecipes.Service, *cuberecipes.Book) {
	t.Helper()
	cfg, err := cuberecipes.Parse(vaultdata.RecipeBook)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := cuberecipes.Build([]*data.CubeRecipe{
		{Description: "3 chipped amethysts -> flawed amethyst", Enabled: true, Inputs: []string{"gcv,qty=3"}, Output: "gfv"},
		{Description: "3 flawed amethysts -> standard amethyst", Enabled: true, Inputs: []string{"gfv,qty=3"}, Output: "gsv"},
	}, noCat{}, cfg)
	dir := t.TempDir()
	return &cuberecipes.Service{Book: func() *cuberecipes.Book { return b },
		Store: &cuberecipes.Store{Path: func(h string) string { return filepath.Join(dir, h+".json") }},
		Hero:  func() string { return hero }, On: func() bool { return on }}, b
}

func getRecipes(a *VaultRecipesAPI) (int, string) {
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, VaultRecipesRoute, nil))
	return rec.Code, rec.Body.String()
}

// Card vaultrecipes: the route answers typed errors, never sends the ingredients of an undiscovered recipe, and has no
// POST (discovery is server-side).
func TestVaultRecipesAPI(t *testing.T) {
	a := NewVaultRecipesAPI()
	if code, body := getRecipes(a); code != http.StatusServiceUnavailable || !strings.Contains(body, `"off"`) {
		t.Errorf("unbound: %d %s", code, body)
	}
	off, _ := recipeService(t, "Sorc", false)
	a.Bind(off)
	if code, body := getRecipes(a); code != http.StatusConflict || !strings.Contains(body, `"tabs_off"`) {
		t.Errorf("tabs off: %d %s", code, body)
	}
	none, _ := recipeService(t, "", true)
	a.Bind(none)
	if code, body := getRecipes(a); code != http.StatusConflict || !strings.Contains(body, `"nohero"`) {
		t.Errorf("no hero: %d %s", code, body)
	}
	for _, hero := range []string{"Sorc", "Barb"} { // recipes are class-agnostic; the discovered sets are per hero
		s, b := recipeService(t, hero, true)
		a.Bind(s)
		if hero == "Sorc" {
			s.Discovered("Sorc", b.Recipes[0].ID)
		}
		code, body := getRecipes(a)
		if code != 200 {
			t.Fatalf("%s: %d %s", hero, code, body)
		}
		var v cuberecipes.View
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatal(err)
		}
		if v.Total != 2 || v.Unlock.Open || v.Unlock.Caption != "earned unlock" {
			t.Errorf("%s: %+v", hero, v)
		}
		leak := strings.Contains(body, "flawed amethysts")
		if hero == "Sorc" && (v.Count != 1 || !strings.Contains(body, "3 chipped amethysts") || leak) {
			t.Errorf("sorc discovered one: count %d body %s", v.Count, body)
		}
		if hero == "Barb" && (v.Count != 0 || strings.Contains(body, "chipped amethysts") || leak) {
			t.Errorf("barb leaks ingredients: %s", body)
		}
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, VaultRecipesRoute, strings.NewReader("{}")))
	if rec.Code == 200 {
		t.Error("the book takes no POST")
	}
}
