package watch

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"

	"d2lod-bot/internal/lootrules"
)

// GET and PUT /api/lootfilter: the player's loot filter, the door of the main vault tab (docs/lootrules.md "Scope vault",
// docs/design/vault-tabs-2026-11-28.md section 8). It edits the filter object of the hero's own rule set through the same
// store and the same gates as /api/lootrules; nothing here reads vault contents, so the answer carries no count, no
// preview and no hint about which items a tick would have kept out. The filter is hidden until the reveal: while locked
// GET answers only {locked: true} and PUT is refused (403), so a page that has not been revealed learns nothing.

var (
	LootFilterRoutes    = []string{"/api/lootfilter"}
	LootFilterPutRoutes = []string{"/api/lootfilter"}
)

// LootFilterSchema is the version of the GET answer.
// A bot that has no item tables sends no "bases" and the page then shows no base list (the page also copes with an older
// bot that never sent one). Version 2 (card vaultfilterbase) adds "bases" and the filter's base states.
const LootFilterSchema = "watch.lootfilter/2"

// LootFilterDesk is what the routes need from the bot side: the hero's lootrules.Store satisfies it.
type LootFilterDesk interface {
	Active() *lootrules.RuleSet
	Filter() lootrules.VaultFilter
	PutFilter(f lootrules.VaultFilter, seq int) (*lootrules.RuleSet, error)
}

// LootFilterAPI holds the desk and the reveal flag. Until SetRevealed gives a function that answers true the filter is
// locked: the default is hidden.
type LootFilterAPI struct {
	mu       sync.Mutex
	d        LootFilterDesk
	revealed func() bool
	catalog  *lootrules.Catalog
	gate     *LootRulesAPI // only its request gates and error mapping are used
}

func NewLootFilterAPI() *LootFilterAPI { return &LootFilterAPI{gate: NewLootRulesAPI()} }

func (a *LootFilterAPI) Bind(d LootFilterDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

// SetRevealed binds the reveal flag (the unlock ladder's lootfilter entry, another card). nil keeps it locked.
func (a *LootFilterAPI) SetRevealed(f func() bool) { a.mu.Lock(); a.revealed = f; a.mu.Unlock() }

// SetCatalog gives the base item list (loot.BaseCatalog over the bot's item tables). nil or empty: no list is served and
// the PUT checks the shape of a base code only.
func (a *LootFilterAPI) SetCatalog(c *lootrules.Catalog) {
	a.mu.Lock()
	if c != nil && len(c.Slots) == 0 {
		c = nil
	}
	a.catalog = c
	a.mu.Unlock()
}

func (a *LootFilterAPI) bases() *lootrules.Catalog {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.catalog
}

func (a *LootFilterAPI) state() (LootFilterDesk, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.d, a.revealed != nil && a.revealed()
}

type lootFilterView struct {
	Schema    string `json:"schema"`
	Locked    bool   `json:"locked"`
	Seq       int    `json:"seq,omitempty"`
	Filter    any    `json:"filter,omitempty"`
	Rows      any    `json:"rows,omitempty"`
	Gems      any    `json:"gems,omitempty"`
	GemGrades any    `json:"gemGrades,omitempty"`
	Allowlist any    `json:"allowlist,omitempty"`
	Bases     any    `json:"bases,omitempty"` // the base item list (slot, family, type, tier, base); absent when the bot has none
}

// Handler serves the viewer GET route.
func (a *LootFilterAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/api/lootfilter", func(w http.ResponseWriter, r *http.Request) {
		d, open := a.state()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the loot filter is not available yet"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if !open {
			writeJSON(w, 200, lootFilterView{Schema: LootFilterSchema, Locked: true})
			return
		}
		v := lootFilterView{Schema: LootFilterSchema, Seq: d.Active().Seq, Filter: d.Filter().Normalized(),
			Rows: lootrules.FilterRows(), Gems: lootrules.GemRows(), GemGrades: lootrules.GemGrades, Allowlist: lootrules.Allowlist}
		if c := a.bases(); c != nil {
			v.Bases = c
		}
		writeJSON(w, 200, v)
	})
	return readOnly(m)
}

// PutHandler serves PUT /api/lootfilter on the answer listener with the gates of the other control writes. Body:
// {"seq": N, "filter": {...}}; 200 {ok, seq}, 400 {errors}, 403 {code: locked}, 409 {seq}.
func (a *LootFilterAPI) PutHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := a.gate.gate(o, http.MethodPut, w, r)
		if !ok {
			return
		}
		d, open := a.state()
		switch {
		case d == nil:
			writeJSON(w, http.StatusServiceUnavailable, lootRulesReply{Code: "off", Error: "the loot filter is not available yet"})
			return
		case !open:
			writeJSON(w, http.StatusForbidden, lootRulesReply{Code: "locked", Error: "the loot filter is not unlocked yet"})
			return
		}
		var in struct {
			Seq    int                    `json:"seq"`
			Filter *lootrules.VaultFilter `json:"filter"`
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields() // a rule or a field name must not ride along
		if err := dec.Decode(&in); err != nil || in.Filter == nil {
			writeJSON(w, http.StatusBadRequest, lootRulesReply{Code: "invalid", Error: "send {\"seq\": N, \"filter\": {...}}"})
			return
		}
		// a base code the item tables do not have is refused before the store sees it (400, typed errors by path)
		if es := in.Filter.CheckBases(a.bases()); len(es) > 0 {
			writeJSON(w, http.StatusBadRequest, lootRulesReply{Code: "invalid", Error: "the filter names a base item that does not exist", Errors: es})
			return
		}
		rs, err := d.PutFilter(*in.Filter, in.Seq)
		a.gate.reply(w, rs, err, seqOf)
	})
}
