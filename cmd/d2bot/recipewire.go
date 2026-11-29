package main

import (
	"log/slog"
	"path/filepath"
	"sync"
	"sync/atomic"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/cuberecipes"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/watch"
)

// The cube's recipe book in the bot (card vaultrecipes, internal/cuberecipes). The recipes are the loaded cubemain; the
// hero's discovered set is <vault dir>/recipes.json; a finished Combine of the hero's cube desk files the recipe it
// worked out (vaultcube.Desk.OnDone); GET /api/vault/recipes serves the book. The Can make now filter is the ladder row
// named by data/vault/recipebook.json, opened by the seen event the book sends when enough recipes are worked out.

// vaultRecipesAPI is the process's recipe route; until wireRecipes binds the hero's book it answers "not available".
var vaultRecipesAPI = watch.NewVaultRecipesAPI()

// recipesOpen is the ladder's test for the Can make now row once the watch screen exists; before that the filter is locked.
var recipesOpen atomic.Pointer[func(id string) bool]

// recipeUnlocked reports whether the ladder row is open.
func recipeUnlocked(id string) bool {
	if f := recipesOpen.Load(); f != nil {
		return (*f)(id)
	}
	return false
}

// wireRecipes builds the hero's book over the desk's vault and hooks the desk's finished orders. db nil (no game tables):
// the route answers "not loaded" and nothing is filed.
func wireRecipes(desk *vaultcube.Desk, home *vaultHome, db *data.DB, hero func() string, log *slog.Logger) {
	cfg, err := cuberecipes.Parse(vaultdata.RecipeBook)
	if err != nil {
		if log != nil {
			log.Warn("vault recipes: not built", "err", err)
		}
		return
	}
	var once sync.Once
	var book *cuberecipes.Book
	svc := &cuberecipes.Service{
		Book: func() *cuberecipes.Book {
			once.Do(func() {
				if db != nil {
					book, _ = cuberecipes.Build(db.Cube, cuberecipes.FromDB(db), cfg)
				}
			})
			return book
		},
		Store: &cuberecipes.Store{Path: func(h string) string {
			if h == "" || vault.ValidHero(h) != nil {
				return ""
			}
			return filepath.Join(vault.HeroDir(home.root, h), "recipes.json")
		}},
		Hero:     hero,
		On:       home.tabsOn,
		Unlocked: func() bool { return recipeUnlocked(cfg.Unlock.ID) },
		Seen:     vaultSeen,
		Pool:     func() []cuberecipes.Item { return recipePool(home.Existing(hero())) },
	}
	if log != nil {
		svc.Log = func(s string) { log.Info(s) }
	}
	desk.OnDone = func(o *vaultcube.Order, taken []vault.Rec) {
		in := make([]cuberecipes.Item, 0, len(taken))
		for _, r := range taken {
			in = append(in, recipeItem(r))
		}
		var out []string
		for _, it := range o.Out {
			out = append(out, it.Code)
		}
		svc.OnCombine(in, out)
	}
	vaultRecipesAPI.Bind(svc)
}

func recipeItem(r vault.Rec) cuberecipes.Item {
	return cuberecipes.Item{ID: r.ID, Code: r.Code, Name: r.Name, Chain: r.Chain, Quality: r.Quality, Sockets: r.Sockets, Eth: r.Eth}
}

// recipePool is what the cube could take now: recorded, unpinned, not held by an order (the cube panel offers the same).
func recipePool(st *vault.Store) []cuberecipes.Item {
	if st == nil {
		return nil
	}
	var out []cuberecipes.Item
	for _, r := range st.Dump() {
		if r.State == vault.Recorded && !r.Pin && r.Hold == "" && !r.RevQ {
			out = append(out, recipeItem(r))
		}
	}
	return out
}
