package watch

import (
	"context"
	"errors"
	"net/http"

	"d2lod-bot/internal/loadoutwords"
)

// The loadout words on the page's API (card wordsreveal; docs/loadout-words.md; ADR 0029 amended 2026-11-28).
// GET /api/loadout/words (viewer) lists the words the hero has revealed with their meaning, how and price;
// POST /api/loadout/words {word, key, price?} (answer listener, the loadout gates) buys one with the STASH gold. The key
// makes the POST idempotent: the same key answers the same order and never buys twice. The price is only checked
// against what the page showed; the price paid comes from data/loadout/words.json.

const LoadoutWordsRoute = "/api/loadout/words"

// LoadoutWordsDesk is what the routes need (*loadoutwords.Account).
type LoadoutWordsDesk interface {
	View(ctx context.Context) (loadoutwords.View, error)
	Buy(ctx context.Context, r loadoutwords.Request) (*loadoutwords.Order, error)
}

// BindWords binds the account's words.
func (a *LoadoutAPI) BindWords(d LoadoutWordsDesk) { a.mu.Lock(); a.w = d; a.mu.Unlock() }

func (a *LoadoutAPI) words() LoadoutWordsDesk {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.w
}

// LoadoutWordsReply is the POST reply: the order as it stands and, on a refusal, the typed code.
type LoadoutWordsReply struct {
	OK      bool                `json:"ok"`
	Already bool                `json:"already,omitempty"`
	Code    string              `json:"code,omitempty"`
	Error   string              `json:"error,omitempty"`
	Order   *loadoutwords.Order `json:"order,omitempty"`
}

func (a *LoadoutAPI) wordsGet(w http.ResponseWriter, r *http.Request) {
	d := a.words()
	if d == nil {
		writeJSON(w, http.StatusServiceUnavailable, LoadoutWordsReply{Code: "off", Error: "words are not available on this bot"})
		return
	}
	v, err := d.View(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, LoadoutWordsReply{Code: "internal", Error: "the words could not be read"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

func (a *LoadoutAPI) wordsPost(w http.ResponseWriter, r *http.Request, b []byte) {
	var in loadoutwords.Request
	if !loadoutDecode(w, b, &in) {
		return
	}
	d := a.words()
	if d == nil {
		writeJSON(w, http.StatusServiceUnavailable, LoadoutWordsReply{Code: "off", Error: "words are not available on this bot"})
		return
	}
	o, err := d.Buy(r.Context(), in)
	rep := LoadoutWordsReply{OK: err == nil, Order: o}
	if o != nil {
		rep.Already = o.Already
	}
	status := http.StatusOK
	if err != nil {
		var we *loadoutwords.Error
		if !errors.As(err, &we) {
			we = &loadoutwords.Error{Code: "internal", Text: "could not complete that"}
		}
		rep.Code, rep.Error = we.Code, we.Error()
		status = wordsStatus(we.Code)
	}
	writeJSON(w, status, rep)
}

// wordsStatus maps a refusal code to its HTTP status.
func wordsStatus(code string) int {
	switch code {
	case loadoutwords.ErrBroke.Code:
		return http.StatusPaymentRequired
	case loadoutwords.ErrLocked.Code:
		return http.StatusForbidden
	case loadoutwords.ErrUnknown.Code:
		return http.StatusNotFound
	case loadoutwords.ErrKey.Code:
		return http.StatusBadRequest
	case loadoutwords.ErrPending.Code:
		return http.StatusAccepted
	case loadoutwords.ErrNoPay.Code, loadoutwords.ErrPayOff.Code, loadoutwords.ErrNoHero.Code:
		return http.StatusServiceUnavailable
	case "internal":
		return http.StatusInternalServerError
	}
	return http.StatusConflict // owned, reserve, price, busy, measured, pay
}
