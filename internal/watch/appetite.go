package watch

import (
	"net/http"
	"sync"

	"d2lod-bot/internal/appetite"
)

// GET /api/appetite: the bot's pickup appetite as a status light ({state, label, since}). Read-only on purpose: the
// appetite is not a player control and no number or threshold is shown (design 2026-11-28, D5). The desk is late-bound
// like the other bot-side desks; the d2bot wiring comes with the Porter cards.

const AppetiteRoute = "/api/appetite"

// AppetiteDesk is what the route needs from the bot side (an adapter over appetite.Band).
type AppetiteDesk interface {
	View() appetite.View
}

// AppetiteAPI holds the desk once it exists.
type AppetiteAPI struct {
	mu sync.Mutex
	d  AppetiteDesk
}

func NewAppetiteAPI() *AppetiteAPI { return &AppetiteAPI{} }

func (a *AppetiteAPI) Bind(d AppetiteDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

func (a *AppetiteAPI) desk() AppetiteDesk { a.mu.Lock(); defer a.mu.Unlock(); return a.d }

// Handler serves the viewer GET.
func (a *AppetiteAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc(AppetiteRoute, func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the loot appetite is not available yet"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, d.View())
	})
	return readOnly(m)
}
