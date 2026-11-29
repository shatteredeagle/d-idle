package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/cuberecipes"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/watch"
)

// The cube's recipe book (card vaultrecipes): the real VaultRecipesAPI over a real cuberecipes.Service. The recipes are
// INVENTED rows (no game data); the pool is a few invented vault items. States (query recipes=):
//
//	locked  two recipes worked out, the Can make now toggle locked with its caption
//	open    the filter unlocked, one worked-out recipe and one hidden recipe makeable from the pool
//
// The page is /watch/vault-recipes-preview?recipes=open&theme=dark (a bare page that opens the sheet); the module is the
// real /watch/vault-recipes.js. Not on the Vault page yet: the cube panel calls window.VaultRecipes.open (card cubeui).

type recipeNoCat struct{}

func (recipeNoCat) TypeOf(string) (string, bool) { return "", false }
func (recipeNoCat) IsA(string, string) bool      { return false }

func fixtureRecipeRows() []*data.CubeRecipe {
	var rows []*data.CubeRecipe
	for i, w := range []string{"alpha", "beta", "gamma", "delta"} {
		rows = append(rows, &data.CubeRecipe{Description: fmt.Sprintf("3 small %s stones -> larger %s stone", w, w), Enabled: true,
			Inputs: []string{fmt.Sprintf("s%da,qty=3", i)}, Output: fmt.Sprintf("s%db", i)})
	}
	rows = append(rows, &data.CubeRecipe{Description: "2 plain tokens + 1 odd charm -> socketed trinket", Enabled: true, Inputs: []string{"tok,qty=2", "chm"}, Output: "trk"})
	return rows
}

func recipeFixtureService(open bool, dir string) *cuberecipes.Service {
	cfg, err := cuberecipes.Parse(vaultdata.RecipeBook)
	if err != nil {
		log.Fatalf("uishots: recipe book config: %v", err)
	}
	b, _ := cuberecipes.Build(fixtureRecipeRows(), recipeNoCat{}, cfg)
	st := &cuberecipes.Store{Path: func(h string) string { return filepath.Join(dir, h+".json") }}
	var pool []cuberecipes.Item
	if open {
		for i := 0; i < 3; i++ {
			pool = append(pool, cuberecipes.Item{ID: fmt.Sprintf("a%d", i), Code: "s0a", Name: "Small alpha stone"}, cuberecipes.Item{ID: fmt.Sprintf("b%d", i), Code: "s1a", Name: "Small beta stone"})
		}
	}
	s := &cuberecipes.Service{Book: func() *cuberecipes.Book { return b }, Store: st, Hero: func() string { return "Fixture" }, On: func() bool { return true },
		Pool: func() []cuberecipes.Item { return pool }, Unlocked: func() bool { return open }}
	s.Discovered("Fixture", b.Recipes[0].ID)
	if open {
		s.Discovered("Fixture", b.Recipes[4].ID)
	} else {
		s.Discovered("Fixture", b.Recipes[1].ID)
	}
	return s
}

const recipePreviewPage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Recipe book preview</title>
<style>:root{--d-bg:#14110d;--d-fg:#e8e0d0}:root[data-theme=light]{--d-bg:#f4efe4;--d-fg:#1d1a14}body{margin:0;background:var(--d-bg);color:var(--d-fg);font:16px system-ui}</style></head>
<body><button id="o" type="button">Recipes</button>
<script type="module">
const q = new URLSearchParams(location.search);
if (q.get('theme') === 'light') document.documentElement.dataset.theme = 'light';
const m = await import('/watch/vault-recipes.js');
m.open({ vaultItems: () => [{ id: 'a0', name: 'Small alpha stone' }, { id: 'a1', name: 'Small alpha stone' }, { id: 'a2', name: 'Small alpha stone' }], cubeItems: () => [{ id: 'a0', name: 'Small alpha stone' }] });
</script></body></html>`

func mountVaultRecipes(m *http.ServeMux) {
	dir, err := os.MkdirTemp("", "uishots-recipes-")
	if err != nil {
		log.Fatalf("uishots: recipes dir: %v", err)
	}
	apis := map[string]*watch.VaultRecipesAPI{}
	for _, mode := range []string{"locked", "open"} {
		a := watch.NewVaultRecipesAPI()
		a.Bind(recipeFixtureService(mode == "open", filepath.Join(dir, mode)))
		apis[mode] = a
	}
	modeOf := func(r *http.Request) string {
		mode := r.URL.Query().Get("recipes")
		if mode == "" {
			if ref, err := url.Parse(r.Referer()); err == nil {
				mode = ref.Query().Get("recipes")
			}
		}
		if apis[mode] == nil {
			return "locked"
		}
		return mode
	}
	m.HandleFunc(watch.VaultRecipesRoute, func(w http.ResponseWriter, r *http.Request) { apis[modeOf(r)].Handler().ServeHTTP(w, r) })
	m.Handle(watch.VaultRecipesScript, watch.VaultRecipesAsset())
	m.HandleFunc("/watch/vault-recipes-preview", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(recipePreviewPage))
	})
}
