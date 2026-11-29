package watch

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"d2lod-bot/internal/vaultkeep"
)

// The vault tab shop on the page's API (card tabshop, docs/design/vault-tabs-2026-11-28.md section 9.3; ADR 0029 amended
// 2026-11-28). GET /api/vault/shop lists the offers with their prices from data/vault/tabs.json (only {locked:true}
// before the reveal ladder row vaultshop opens); POST /api/vault/shop {buy, tab?, currency?, key, confirm?, price?}
// places one order paid from the STASH gold, on the answer listener's gate. The key makes the POST idempotent: the same
// key answers the same order and never buys twice. The page never sends a price to pay: price is only checked against
// what the page showed. The desk is late-bound (the d2bot wiring binds the hero's *vaultkeep.Shop).

const VaultShopRoute = "/api/vault/shop"

// VaultShopDesk is what the routes need (*vaultkeep.Shop).
type VaultShopDesk interface {
	View(ctx context.Context) vaultkeep.ShopView
	Buy(ctx context.Context, r vaultkeep.ShopRequest) (*vaultkeep.ShopOrder, error)
}

// VaultShopAPI holds the desk once it exists.
type VaultShopAPI struct {
	mu sync.Mutex
	d  VaultShopDesk
}

func NewVaultShopAPI() *VaultShopAPI { return &VaultShopAPI{} }

func (a *VaultShopAPI) Bind(d VaultShopDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

func (a *VaultShopAPI) desk() VaultShopDesk { a.mu.Lock(); defer a.mu.Unlock(); return a.d }

// VaultShopReply is the POST reply: the order as it stands and, on a refusal, the typed code.
type VaultShopReply struct {
	OK      bool                 `json:"ok"`
	Already bool                 `json:"already,omitempty"` // the key named an earlier order: nothing new was bought
	Code    string               `json:"code,omitempty"`
	Error   string               `json:"error,omitempty"`
	Order   *vaultkeep.ShopOrder `json:"order,omitempty"`
}

// shopStatus maps a refusal code to its HTTP status.
func shopStatus(code string) int {
	switch code {
	case vaultkeep.ErrShopLocked.Code:
		return http.StatusForbidden
	case vaultkeep.ErrShopPending.Code:
		return http.StatusAccepted
	case vaultkeep.ErrShopUnknown.Code, vaultkeep.ErrShopKey.Code:
		return http.StatusBadRequest
	case vaultkeep.ErrShopUnknownTab.Code:
		return http.StatusNotFound
	case vaultkeep.ErrShopNoPay.Code:
		return http.StatusServiceUnavailable
	}
	return http.StatusConflict
}

// Handler serves the viewer GET.
func (a *VaultShopAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc(VaultShopRoute, func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the vault shop is not available yet"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, d.View(r.Context()))
	})
	return readOnly(m)
}

// PostHandler serves the order (same gate as the other answer routes: origin list, token, JSON only, small body).
func (a *VaultShopAPI) PostHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b vaultkeep.ShopRequest
		if !policyGate(o, w, r, &b) {
			return
		}
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, VaultShopReply{Code: "off", Error: "the vault shop is not available yet"})
			return
		}
		order, err := d.Buy(r.Context(), b)
		rep := VaultShopReply{OK: err == nil, Order: order}
		if order != nil {
			rep.Already = order.Already
		}
		status := http.StatusOK
		if err != nil {
			var se *vaultkeep.ShopError
			if !errors.As(err, &se) {
				se = &vaultkeep.ShopError{Code: "internal", Text: err.Error()}
			}
			rep.Code, rep.Error = se.Code, se.Error()
			status = shopStatus(se.Code)
			if se.Code == "internal" {
				status = http.StatusInternalServerError
			}
		}
		writeJSON(w, status, rep)
	})
}
