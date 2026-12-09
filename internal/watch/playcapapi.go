package watch

import (
	"net/http"
	"strings"
	"sync"
)

// The play-time cap routes (ADR 0036 item 6, internal/playcap): GET /api/playcap on the viewer shows the clock (remaining
// time or parked), POST /api/playcap/resume on the answer listener is the Resume button. Every other successful POST on the
// answer listener is a player action too (Start, an equip, a vault tap, an order): Observe tells the desk, which restarts the
// clock. The desk is late-bound like the pause desk's; without one (a measured run) the routes answer 503 "off" and Observe
// does nothing.

const (
	PlayCapRoute       = "/api/playcap"
	PlayCapResumeRoute = "/api/playcap/resume"
)

// playCapQuiet are the answer routes that are not the player's orders: the checklist ticks and the read-only preview of the
// policy sheet and the acknowledgement of a reveal happen without the player deciding anything for the hero.
var playCapQuiet = []string{OnboardingRoute, PolicyPreviewRoute, RevealsAckRoute}

// PlayCapDesk is what the routes need from the bot side (internal/playcap through cmd/d2bot).
type PlayCapDesk interface {
	View() any
	Act(src string)
}

// PlayCapAPI holds the desk once it exists.
type PlayCapAPI struct {
	mu sync.Mutex
	d  PlayCapDesk
}

func NewPlayCapAPI() *PlayCapAPI { return &PlayCapAPI{} }

func (a *PlayCapAPI) Bind(d PlayCapDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

func (a *PlayCapAPI) desk() PlayCapDesk {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.d
}

// Handler serves the viewer GET.
func (a *PlayCapAPI) Handler() http.Handler {
	return readOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the play-time cap is not available"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, d.View())
	}))
}

// ResumeHandler serves POST /api/playcap/resume (an empty JSON object): the Resume button. Observe counts the action.
func (a *PlayCapAPI) ResumeHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{}
		if !policyGate(o, w, r, &b) {
			return
		}
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the play-time cap is not available"})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "playcap": d.View()})
	})
}

// Observe wraps the answer mux: a POST, PUT or DELETE that the route accepted (status under 400, so a refused or
// unauthorised call counts for nothing) restarts the clock, except the quiet routes above. A nil API or a desk-less one
// passes the request through untouched.
func (a *PlayCapAPI) Observe(next http.Handler) http.Handler {
	if a == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		sw := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(sw, r)
		if sw.code >= 400 {
			return
		}
		for _, q := range playCapQuiet {
			if strings.HasPrefix(r.URL.Path, q) {
				return
			}
		}
		if d := a.desk(); d != nil {
			d.Act(r.Method + " " + r.URL.Path)
		}
	})
}
