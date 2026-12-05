package watch

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"unicode"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/vaulttabs"
)

// Vault tabs on the page's API (card tabapi, docs/design/vault-tabs-2026-11-28.md sections 4, 5.4 and 12), all behind
// loot.vaultTabs as the store reads it: with the knob at 0 GET /api/vault is byte for byte the reply it was before
// (golden test) and both POST routes answer 409 tabs_off. The player is free to rearrange; the bot auto-places (card
// tabwire). Nothing here reads the loot filter or says what a filter would do with the vault's contents.

const (
	// VaultMoveRoute: POST {ver, moves:[{id, at:{tab, x, y}}]}: one batch, all or none, planned against version ver. An
	// at without x and y is "first fit in that tab" (the drop onto a tab label); a currency tab takes the item's slot.
	VaultMoveRoute = "/api/vault/move"
	// VaultTabsRoute: POST {ver, order:[every tab id]} (the claim order), {ver, rename:{id, name}} or {ver, affinity:{id, aff}}
	// (vaultapi_aff.go).
	VaultTabsRoute = "/api/vault/tabs"

	vaultMaxMoves   = 40 // moves in one batch (the answer body is capped at 4 KiB)
	vaultTabNameMax = 40
)

// Typed refusals of the tab routes (the `code` of the 4xx reply).
const (
	VaultCodeTabsOff    = "tabs_off"    // loot.vaultTabs is 0
	VaultCodeStale      = "stale"       // the vault changed since ver: redraw and plan again
	VaultCodeOverlap    = "overlap"     // the target touches another item, or a stack it cannot join (another item, one that does not stack, full)
	VaultCodeOutside    = "outside"     // outside the tab's grid, or a size that is not the item's
	VaultCodeUnknownTab = "unknown_tab" // no such tab
	VaultCodeTabFull    = "tab_full"    // first fit: the tab has no room for the item (or does not take it)
	VaultCodeSlot       = "slot"        // a currency tab and an item that is not of its kind
	VaultCodeShelf      = "shelf"       // the shelf only gives: nothing moves onto it
	VaultCodeFootprint  = "footprint"   // the item's size is unknown here: send w and h
)

// VaultTabsView is the `tabs` block of GET /api/vault with loot.vaultTabs on (absent with it off).
type VaultTabsView struct {
	Version   uint64         `json:"version"` // send it back with a move: a change in between refuses the move as stale
	Tabs      []VaultTabView `json:"tabs"`    // in the player's order, which is the claim order
	Shelf     int            `json:"shelf"`   // live records without a position ("Old vault"); list them with ?tab=shelf
	Misplaced int            `json:"misplaced,omitempty"`
	Affinity  *VaultAffGrid  `json:"affinity,omitempty"` // the affinity editor's grid (card shopui)
}

// VaultTabView is one tab: its grid (or named slots), how full it is and what lies where.
type VaultTabView struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"` // main, plain, or a currency tab's id (gems, runes)
	Name    string          `json:"name,omitempty"`
	Order   int             `json:"order"`
	Grid    bool            `json:"grid"`
	Cols    int             `json:"cols,omitempty"`
	Rows    int             `json:"rows,omitempty"`
	Aff     json.RawMessage `json:"aff,omitempty"`
	AffTier int             `json:"afftier,omitempty"`
	CapTier int             `json:"captier,omitempty"`
	Cap     int             `json:"cap,omitempty"`   // a currency tab: units per cap key at its cap tier (card shopui)
	Used    int             `json:"used"`            // cells covered (a stack once) on a grid, units on a currency tab
	Cells   int             `json:"cells,omitempty"` // cols by rows
	Places  []VaultPlace    `json:"places"`
}

// VaultPlace is one occupied position: one item, a stack (several ids) or a currency slot.
type VaultPlace struct {
	At   vault.At `json:"at"`
	Code string   `json:"code"`
	IDs  []string `json:"ids"`           // oldest first
	Key  string   `json:"key,omitempty"` // a currency slot: what the cap counts it under (its gem type, or its code)
	// Name, Art and Tint are the first item's, so a place the page left out of its filtered list (drawn dim) still shows the
	// item picture and its name, never the 3-letter code.
	Name string `json:"name,omitempty"`
	Art  string `json:"art,omitempty"`
	Tint string `json:"tint,omitempty"`
}

func (d *VaultDesk) tabsView(st *vault.Store) *VaultTabsView {
	v := &VaultTabsView{Version: st.Version(), Tabs: []VaultTabView{}}
	for _, t := range st.Tabs() {
		tv := VaultTabView{ID: t.ID, Kind: t.Kind, Name: t.Name, Order: t.Order, Grid: t.Grid(), Cols: t.Cols, Rows: t.Rows,
			Aff: t.Aff, AffTier: t.AffTier, CapTier: t.CapTier, Cells: t.Cols * t.Rows, Places: []VaultPlace{}}
		if o, err := st.Occupancy(t.ID); err == nil {
			tv.Used = o.Used()
			for _, u := range o.Items {
				if n := len(tv.Places); n > 0 && tv.Places[n-1].At == u.At {
					tv.Places[n-1].IDs = append(tv.Places[n-1].IDs, u.ID)
					continue
				}
				p := VaultPlace{At: u.At, Code: u.Code, IDs: []string{u.ID}}
				if r, ok := st.Get(u.ID); ok {
					row := vaultRow(&r, d.Tip)
					p.Name, p.Art, p.Tint = row.Name, row.Art, row.Tint
				}
				tv.Places = append(tv.Places, p)
			}
		}
		v.Tabs = append(v.Tabs, tv)
	}
	s := st.Status()
	v.Shelf, v.Misplaced = s.Unplaced, s.Misplaced
	v.Affinity = d.affGrid()
	d.currencyView(st, v)
	return v
}

// footprint is the item's size: the game's table at runtime, else the size its position stores.
func (d *VaultDesk) footprint(r *vault.Rec) (int, int, bool) {
	if d.Footprint != nil {
		if w, h, ok := d.Footprint(r.Code); ok {
			return w, h, true
		}
	}
	if r.At != nil && r.At.Slot == "" && r.At.W > 0 {
		return r.At.W, r.At.H, true
	}
	return 0, 0, false
}

// placeRow adds the position and the footprint to a row (loot.vaultTabs on only).
func (d *VaultDesk) placeRow(row *VaultItem, r *vault.Rec) {
	if r.At != nil {
		a := *r.At
		row.At = &a
	}
	if w, h, ok := d.footprint(r); ok {
		row.W, row.H = w, h
	}
}

type vaultMoveBody struct {
	Ver   *uint64       `json:"ver"`
	Moves []vaultMoveIn `json:"moves"`
}

type vaultMoveIn struct {
	ID string      `json:"id"`
	At vaultMoveAt `json:"at"`
}

type vaultMoveAt struct {
	Tab  string `json:"tab"`
	X    *int   `json:"x,omitempty"`
	Y    *int   `json:"y,omitempty"`
	W    int    `json:"w,omitempty"` // used only when the item's size is unknown here
	H    int    `json:"h,omitempty"`
	Slot string `json:"slot,omitempty"` // ignored: a currency tab always takes the item's own slot
}

type vaultTabRename struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type vaultTabsBody struct {
	Ver      *uint64           `json:"ver"`
	Order    []string          `json:"order,omitempty"`
	Rename   *vaultTabRename   `json:"rename,omitempty"`
	Affinity *vaultTabAffinity `json:"affinity,omitempty"`
}

// VaultTabsReply is the reply of both tab routes.
type VaultTabsReply struct {
	OK      bool         `json:"ok"`
	Version uint64       `json:"version"` // the vault's version now (also on a refusal, to plan the next try)
	Code    string       `json:"code,omitempty"`
	Error   string       `json:"error,omitempty"`
	ID      string       `json:"id,omitempty"`    // the record a refusal is about, when it is known
	Moved   []vault.Move `json:"moved,omitempty"` // the positions the batch took (a first fit resolved)
}

type tabRefusal struct {
	status     int
	code, text string
	id         string
}

func (e *tabRefusal) Error() string { return e.text }

func refuse(status int, code, id, text string) *tabRefusal {
	return &tabRefusal{status: status, code: code, id: id, text: text}
}

// tabStoreErr maps a store error to a typed refusal.
func tabStoreErr(err error) *tabRefusal {
	var tr *tabRefusal
	switch {
	case errors.As(err, &tr):
		return tr
	case errors.Is(err, vault.ErrStale):
		return refuse(http.StatusConflict, VaultCodeStale, "", "the vault changed since it was read: redraw and try again")
	case errors.Is(err, vault.ErrTabsOff):
		return refuse(http.StatusConflict, VaultCodeTabsOff, "", err.Error())
	case errors.Is(err, vault.ErrNotFound):
		return refuse(http.StatusNotFound, "missing", "", "no such item")
	case errors.Is(err, vault.ErrState):
		return refuse(http.StatusConflict, "state", "", err.Error())
	case errors.Is(err, vault.ErrPlace):
		code := map[string]string{vault.PosOverlap: VaultCodeOverlap, vault.PosStack: VaultCodeOverlap, vault.PosOutside: VaultCodeOutside,
			vault.PosSlot: VaultCodeSlot, vault.PosUnknownTab: VaultCodeUnknownTab}[vault.PlaceKind(err)]
		if code == "" {
			code = VaultCodeOverlap
		}
		return refuse(http.StatusConflict, code, "", err.Error())
	case errors.Is(err, vault.ErrTab), errors.Is(err, vault.ErrInvalid):
		return refuse(http.StatusBadRequest, "tab", "", err.Error())
	}
	return refuse(http.StatusInternalServerError, "internal", "", err.Error())
}

// tabsPost serves the two tab routes (registered through VaultPostRoutes, same gate as the other answer routes).
func (a *VaultAPI) tabsPost(o AnswerOptions, route string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var mb vaultMoveBody
		var tb vaultTabsBody
		var dst any = &mb
		if route == VaultTabsRoute {
			dst = &tb
		}
		if !policyGate(o, w, r, dst) {
			return
		}
		d := a.desk()
		var st *vault.Store
		if d != nil && d.on() {
			st = d.store()
		}
		if st == nil {
			writeJSON(w, http.StatusConflict, policyReply{Code: "off", Error: "the vault is read only (it is switched off in this setup or there is no vault yet)"})
			return
		}
		var moved []vault.Move
		var err error
		if route == VaultMoveRoute {
			moved, err = d.moveBatch(st, mb)
		} else {
			err = d.tabsChange(st, tb)
		}
		rep := VaultTabsReply{OK: err == nil, Moved: moved}
		status := http.StatusOK
		if err != nil {
			tr := tabStoreErr(err)
			status, rep.Code, rep.Error, rep.ID = tr.status, tr.code, tr.text, tr.id
		}
		rep.Version = st.Version()
		writeJSON(w, status, rep)
	})
}

// gateTabs is the knob and the version check every tab POST starts with.
func gateTabs(st *vault.Store, ver *uint64) error {
	if !st.TabsOn() {
		return refuse(http.StatusConflict, VaultCodeTabsOff, "", "vault tabs are off in this setup")
	}
	if ver == nil {
		return refuse(http.StatusBadRequest, "ver", "", "send ver: the version the page planned against")
	}
	if *ver != st.Version() {
		return vault.ErrStale
	}
	return nil
}

// moveBatch resolves the page's moves (sizes from the game's table, first fit, currency slots) and hands them to the
// store as one batch: the store checks them again and takes all or none.
func (d *VaultDesk) moveBatch(st *vault.Store, b vaultMoveBody) ([]vault.Move, error) {
	if err := gateTabs(st, b.Ver); err != nil {
		return nil, err
	}
	if len(b.Moves) == 0 || len(b.Moves) > vaultMaxMoves {
		return nil, refuse(http.StatusBadRequest, "moves", "", "send 1 to 40 moves")
	}
	_, tabs, lay := vaulttabs.Input(st)
	byID := map[string]vaultplace.Tab{}
	for _, t := range tabs {
		byID[t.ID] = t
	}
	seen := map[string]bool{}
	out := make([]vault.Move, 0, len(b.Moves))
	for _, m := range b.Moves {
		rec, ok := st.Get(m.ID)
		switch {
		case !ok:
			return nil, refuse(http.StatusNotFound, "missing", m.ID, "no such item")
		case !rec.State.Live() || seen[m.ID]:
			return nil, refuse(http.StatusConflict, "state", m.ID, "the item cannot move now ("+string(rec.State)+")")
		case m.At.Tab == vault.ShelfTab:
			return nil, refuse(http.StatusConflict, VaultCodeShelf, m.ID, "Items on the Old vault shelf can only be moved to a tab")
		}
		seen[m.ID] = true
		t, ok := byID[m.At.Tab]
		if !ok {
			return nil, refuse(http.StatusConflict, VaultCodeUnknownTab, m.ID, "there is no tab "+m.At.Tab)
		}
		for tab, us := range lay { // the record leaves its old place first (a move inside one tab, a stack it leaves)
			lay[tab] = slices.DeleteFunc(slices.Clone(us), func(u vaultplace.Unit) bool { return u.ID == m.ID })
		}
		grid := t.Kind == vaultplace.KindMain || t.Kind == vaultplace.KindPlain
		fw, fh, known := d.footprint(&rec)
		if !known && m.At.W > 0 && m.At.H > 0 {
			fw, fh, known = m.At.W, m.At.H, true
		}
		var at vault.At
		switch {
		case grid && !known:
			return nil, refuse(http.StatusBadRequest, VaultCodeFootprint, m.ID, "the size of "+rec.Code+" is unknown here: send w and h")
		case (m.At.X == nil) != (m.At.Y == nil):
			return nil, refuse(http.StatusBadRequest, "at", m.ID, "send both x and y, or neither for the first free place")
		case grid && m.At.X != nil:
			at = vault.At{Tab: t.ID, X: *m.At.X, Y: *m.At.Y, W: fw, H: fh}
		case d.Placer != nil:
			fit, ok := vaulttabs.Fit(d.Placer, t, lay, vaulttabs.Item(rec.Item), vaultplace.Footprint{W: fw, H: fh})
			if !ok {
				if !grid && d.Placer.CapKey(t.Kind, rec.Code, rec.Chain) == "" {
					return nil, refuse(http.StatusConflict, VaultCodeSlot, m.ID, "the "+t.ID+" tab takes only its own kind of item")
				}
				return nil, refuse(http.StatusConflict, VaultCodeTabFull, m.ID, "the "+tabLabel(t)+" tab has no room for this item")
			}
			at = fit
		case !grid:
			at = vault.At{Tab: t.ID, Slot: rec.Code}
		default:
			return nil, refuse(http.StatusConflict, VaultCodeTabFull, m.ID, "this bot cannot pick a free place: send x and y")
		}
		lay[at.Tab] = append(lay[at.Tab], vaultplace.Unit{ID: rec.ID, At: vaulttabs.PlaceAt(at), Hash: rec.Hash, Code: rec.Code, Types: rec.Chain})
		out = append(out, vault.Move{ID: rec.ID, At: at})
	}
	if err := st.Move(out, *b.Ver); err != nil {
		tr := tabStoreErr(err)
		if tr.id == "" && len(out) == 1 {
			tr.id = out[0].ID
		}
		return nil, tr
	}
	return out, nil
}

func tabLabel(t vaultplace.Tab) string {
	if t.Name != "" {
		return t.Name
	}
	return t.ID
}

// tabsChange is the claim order or a rename.
func (d *VaultDesk) tabsChange(st *vault.Store, b vaultTabsBody) error {
	if err := gateTabs(st, b.Ver); err != nil {
		return err
	}
	if n := btoi(len(b.Order) > 0) + btoi(b.Rename != nil) + btoi(b.Affinity != nil); n != 1 {
		return refuse(http.StatusBadRequest, "body", "", "send order, rename or affinity")
	}
	tabs := st.Tabs()
	find := func(id string) (vault.Tab, bool) {
		i := slices.IndexFunc(tabs, func(t vault.Tab) bool { return t.ID == id })
		if i < 0 {
			return vault.Tab{}, false
		}
		return tabs[i], true
	}
	if b.Affinity != nil {
		t, ok := find(b.Affinity.ID)
		if !ok {
			return refuse(http.StatusConflict, VaultCodeUnknownTab, "", "there is no tab "+b.Affinity.ID)
		}
		return d.setAffinity(st, t, b.Affinity.Aff)
	}
	if b.Rename != nil {
		t, ok := find(b.Rename.ID)
		if !ok {
			return refuse(http.StatusConflict, VaultCodeUnknownTab, "", "there is no tab "+b.Rename.ID)
		}
		n := []rune(b.Rename.Name)
		if len(b.Rename.Name) > vaultTabNameMax || slices.ContainsFunc(n, func(c rune) bool { return !unicode.IsPrint(c) }) {
			return refuse(http.StatusBadRequest, "name", "", "a tab name is at most 40 printable characters")
		}
		t.Name = b.Rename.Name
		return st.SetTab(t, "rename")
	}
	for _, id := range b.Order {
		if _, ok := find(id); !ok {
			return refuse(http.StatusConflict, VaultCodeUnknownTab, "", "there is no tab "+id)
		}
	}
	if len(b.Order) != len(tabs) {
		return refuse(http.StatusBadRequest, "order", "", "name every tab once")
	}
	return st.OrderTabs(b.Order, *b.Ver)
}
