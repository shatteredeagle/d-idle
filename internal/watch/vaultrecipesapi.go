package watch

import (
	"errors"
	"net/http"
	"sync"

	"d2lod-bot/internal/cuberecipes"
)

// The cube's recipe book on the page's API (card vaultrecipes). GET /api/vault/recipes answers the hero's book: the
// groups, which recipes the hero has worked out (their ingredients show; the others say ???), and the state of the
// earned Can make now filter. There is no POST: a recipe is discovered on the server when a Combine finishes
// (cuberecipes.Service.OnCombine), never by a client claim. The service is late-bound (cmd/d2bot binds the hero's).

const VaultRecipesRoute = "/api/vault/recipes"

// VaultRecipesScript is the page module of the book (web/vault-recipes.js); window.VaultRecipes.open(ctx) is its entry.
const VaultRecipesScript = "/watch/vault-recipes.js"

// VaultRecipesAsset serves VaultRecipesScript.
func VaultRecipesAsset() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile("web/vault-recipes.js")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		serveAsset(w, r, "vault-recipes.js", b, func(w http.ResponseWriter) { pactHdr(w, "text/javascript; charset=utf-8") })
	})
}

// VaultRecipeBook is what the route needs (*cuberecipes.Service).
type VaultRecipeBook interface {
	View() (cuberecipes.View, error)
}

// VaultRecipesAPI holds the book once it exists.
type VaultRecipesAPI struct {
	mu sync.Mutex
	b  VaultRecipeBook
}

func NewVaultRecipesAPI() *VaultRecipesAPI { return &VaultRecipesAPI{} }

func (a *VaultRecipesAPI) Bind(b VaultRecipeBook) { a.mu.Lock(); a.b = b; a.mu.Unlock() }

func (a *VaultRecipesAPI) book() VaultRecipeBook { a.mu.Lock(); defer a.mu.Unlock(); return a.b }

// VaultRecipesReply is the typed refusal of the GET.
type VaultRecipesReply struct {
	OK    bool   `json:"ok"`
	Code  string `json:"code"`
	Error string `json:"error"`
}

// Handler serves the viewer GET.
func (a *VaultRecipesAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc(VaultRecipesRoute, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		b := a.book()
		if b == nil {
			writeJSON(w, http.StatusServiceUnavailable, VaultRecipesReply{Code: "off", Error: "the recipe book is not available yet"})
			return
		}
		v, err := b.View()
		if err != nil {
			var e *cuberecipes.Error
			if !errors.As(err, &e) {
				e = &cuberecipes.Error{Code: "internal", Text: err.Error()}
			}
			status := http.StatusConflict
			switch e.Code {
			case cuberecipes.ErrNoBook.Code:
				status = http.StatusServiceUnavailable
			case cuberecipes.ErrStore.Code, "internal":
				status = http.StatusInternalServerError
			}
			writeJSON(w, status, VaultRecipesReply{Code: e.Code, Error: e.Error()})
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	return readOnly(m)
}
