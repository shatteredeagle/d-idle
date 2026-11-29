package watch

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"d2lod-bot/internal/vaultcube"
)

// The vault cube on the page's API (card cubeback, docs/design/vault-tabs-2026-11-28.md section 12.1). GET
// /api/vault/cube reports the cube-owned flag, why Combine is refused now and the last order; POST /api/vault/cube
// {ids, key, ver?} combines the chosen vault records, on the answer listener's gate. The key makes the POST idempotent:
// the same key answers the same order and never combines twice. The desk is late-bound (the d2bot wiring binds the
// hero's *vaultcube.Desk).
//
// The same POST with op "put" ({op, cver, put:[{id, x?, y?}]}) or "take" ({op, cver, take:[id]}) changes the cube's
// contents (card vaultcubedrawer, vaultcube/slots.go): answer listener only, all or none against the cube version cver,
// one audit line per change in the bot log ("vault cube: put ..." / "vault cube: take ..."). The reply carries the
// cube view (VaultCubeReply.Cube) so the page redraws from the server's answer.

const VaultCubeRoute = "/api/vault/cube"

// VaultCubeDesk is what the routes need (*vaultcube.Desk).
type VaultCubeDesk interface {
	View() vaultcube.View
	Combine(ctx context.Context, r vaultcube.Request) (*vaultcube.Order, error)
}

// VaultCubeSlotter is the optional slot side of a desk (*vaultcube.Desk has it).
type VaultCubeSlotter interface {
	Slots(r vaultcube.Request) (vaultcube.View, error)
}

// VaultCubeAPI holds the desk once it exists.
type VaultCubeAPI struct {
	mu sync.Mutex
	d  VaultCubeDesk
}

func NewVaultCubeAPI() *VaultCubeAPI { return &VaultCubeAPI{} }

func (a *VaultCubeAPI) Bind(d VaultCubeDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

func (a *VaultCubeAPI) desk() VaultCubeDesk { a.mu.Lock(); defer a.mu.Unlock(); return a.d }

// VaultCubeReply is the POST reply: the order as it stands and, on a refusal, the typed code.
type VaultCubeReply struct {
	OK      bool             `json:"ok"`
	Already bool             `json:"already,omitempty"` // the key named an earlier order: nothing new was combined
	Code    string           `json:"code,omitempty"`
	Error   string           `json:"error,omitempty"`
	Order   *vaultcube.Order `json:"order,omitempty"`
	Cube    *vaultcube.View  `json:"cube,omitempty"` // a put or take: the cube as it stands after it (or before it, refused)
}

// cubeStatus maps a refusal code to its HTTP status. A recipe answer (norecipe, cannot_yet) is a normal outcome of
// Combine and answers 200 with ok false.
func cubeStatus(code string) int {
	switch code {
	case vaultcube.ErrNoRecipe.Code, vaultcube.ErrCannotYet.Code:
		return http.StatusOK
	case vaultcube.ErrNoCube.Code:
		return http.StatusForbidden
	case vaultcube.ErrPending.Code:
		return http.StatusAccepted
	case vaultcube.ErrKey.Code, vaultcube.ErrInput.Code, vaultcube.ErrFootprint.Code:
		return http.StatusBadRequest
	case vaultcube.ErrNoEngine.Code, vaultcube.ErrEngine.Code:
		return http.StatusServiceUnavailable
	case "internal":
		return http.StatusInternalServerError
	}
	return http.StatusConflict
}

// Handler serves the viewer GET.
func (a *VaultCubeAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc(VaultCubeRoute, func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the vault cube is not available yet"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, d.View())
	})
	return readOnly(m)
}

// PostHandler serves Combine (same gate as the other answer routes: origin list, token, JSON only, small body).
func (a *VaultCubeAPI) PostHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b vaultcube.Request
		if !policyGate(o, w, r, &b) {
			return
		}
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, VaultCubeReply{Code: "off", Error: "the vault cube is not available yet"})
			return
		}
		if b.Op == vaultcube.OpPut || b.Op == vaultcube.OpTake {
			a.slots(w, d, b)
			return
		}
		order, err := d.Combine(r.Context(), b)
		rep := VaultCubeReply{OK: err == nil, Order: order}
		if order != nil {
			rep.Already = order.Already
		}
		status := http.StatusOK
		if err != nil {
			var e *vaultcube.Error
			if !errors.As(err, &e) {
				e = &vaultcube.Error{Code: "internal", Text: err.Error()}
			}
			rep.Code, rep.Error = e.Code, e.Error()
			status = cubeStatus(e.Code)
		}
		writeJSON(w, status, rep)
	})
}

// slots answers a put or take: 200 with the new cube, or the typed refusal with the cube as it stands.
func (a *VaultCubeAPI) slots(w http.ResponseWriter, d VaultCubeDesk, b vaultcube.Request) {
	sl, ok := d.(VaultCubeSlotter)
	if !ok {
		writeJSON(w, http.StatusServiceUnavailable, VaultCubeReply{Code: "off", Error: "this bot cannot fill the cube"})
		return
	}
	v, err := sl.Slots(b)
	if err == nil {
		writeJSON(w, http.StatusOK, VaultCubeReply{OK: true, Cube: &v})
		return
	}
	var e *vaultcube.Error
	if !errors.As(err, &e) {
		e = &vaultcube.Error{Code: "internal", Text: err.Error()}
	}
	now := d.View()
	writeJSON(w, cubeStatus(e.Code), VaultCubeReply{Code: e.Code, Error: e.Error(), Cube: &now})
}
