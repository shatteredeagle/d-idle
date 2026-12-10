package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"

	"d2lod-bot/internal/data"
)

// Vault tabs (card tabstore, docs/design/vault-tabs-2026-11-28.md sections 4 to 7). A record may carry a position: a
// rectangle of a grid tab or a named slot of a currency tab. A live record WITHOUT a position is legal and sits on the
// remove-only shelf ("Old vault"); that one rule is the migration (old records have none), the crash net and the
// rollback (an older binary ignores the field). Positions are vault-side only: never part of the bytes, the hash, the
// create key or any compare. The store keeps the structural invariants (inside the grid, no overlap, stacks of one
// content and at most StackDepth units, known tab); where a drop SHOULD go is the placer's (card tabplace).

// Tab kinds, as the placer (internal/vaultplace) reads them: main and plain are grids; an affinity tab is a plain tab with
// an affinity (Aff, AffTier); any other kind is a currency tab named by its currency id in data/vault/tabs.json ("gems",
// "runes"), drawn as named slots.
const (
	KindMain  = "main"
	KindPlain = "plain"
)

const (
	MainTab    = "main"  // the id of the one main tab
	ShelfTab   = "shelf" // Filter.Tab value for the unplaced records; never a real tab id
	StackDepth = 5       // units per grid cell (gems and runes only; user decision B3)
	// DefaultCols and DefaultRows are the placeholder geometry of a grid tab (design 4.2, U: the user owns the numbers);
	// data/vault/tabs.json of card tabplace passes the real ones through Options.StarterTabs and the tab events.
	DefaultCols = 8
	DefaultRows = 12
	maxGrid     = 32
	maxTabs     = 64
	maxAff      = 4096
)

// DefaultStackTypes are the base type codes (Item.Chain, read from the game's type tree at record time) whose items may
// share a grid cell. S: the type tree has the parents "gem" and "rune" (internal/bot/catalog.go uses them); U: not read
// against the tables for every gem grade. Options.StackTypes replaces the list.
var DefaultStackTypes = []string{"gem", "rune"}

// The Horadric Cube is a place the vault knows (card vaultglue, user decision 2026-11-29: an item put in the cube frees
// its vault cell, as in the game). A record in the cube has the position At{Tab: CubeTab, X, Y, W, H} in a fixed
// CubeCols by CubeRows grid that no stack shares. The cube is not a tab: it is not in Tabs(), the tab order, the placer
// or the shop, its id is reserved, and the one move that may leave a record without a position is "from the cube to
// the shelf" (a take with no room anywhere). An older binary reads the cube position as an unknown tab and puts the
// record on the shelf with a finding: nothing is lost. S: 3 by 4 is the game's cube inventory (internal/vaultcube).
const (
	CubeTab  = "cube"
	KindCube = "cube"
	CubeCols = 3
	CubeRows = 4
)

func cubeTabDef() Tab {
	return Tab{ID: CubeTab, Kind: KindCube, Name: "Horadric Cube", Order: -1, Cols: CubeCols, Rows: CubeRows}
}

var (
	ErrTabsOff = errors.New("vault: tabs are off (loot.vaultTabs 0)")
	ErrPlace   = errors.New("vault: position not free")
	ErrTab     = errors.New("vault: bad tab")
)

// Tab is one tab of the hero's vault. Order is its index in the player's order (the claim order), filled on read.
type Tab struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Name    string          `json:"name"`
	Order   int             `json:"order"`
	Aff     json.RawMessage `json:"aff"` // the affinity object, opaque here (card tabplace reads it); null when none
	AffTier int             `json:"afftier"`
	CapTier int             `json:"captier"`
	Cols    int             `json:"cols,omitempty"` // grid tabs; 0 on a replayed line means the default geometry
	Rows    int             `json:"rows,omitempty"`
}

// Grid reports whether the tab is a grid of cells (main, plain, affinity) rather than named slots.
func (t Tab) Grid() bool { return t.Kind == KindMain || t.Kind == KindPlain || t.Kind == KindCube }

// At is a position: Tab plus a rectangle (X, Y from the top left, W by H the item's footprint, stored so occupancy is
// rebuilt without the game tables) on a grid tab, or Tab plus Slot (the item's base code) on a currency tab.
type At struct {
	Tab  string `json:"tab"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Slot string `json:"slot,omitempty"`
}

func (a At) MarshalJSON() ([]byte, error) {
	if a.Slot != "" {
		return json.Marshal(struct {
			Tab  string `json:"tab"`
			Slot string `json:"slot"`
		}{a.Tab, a.Slot})
	}
	type plain At
	return json.Marshal(plain(a))
}

func (a At) String() string {
	if a.Slot != "" {
		return a.Tab + "/" + a.Slot
	}
	return fmt.Sprintf("%s %d,%d %dx%d", a.Tab, a.X, a.Y, a.W, a.H)
}

// Move sends one live record to a position.
type Move struct {
	ID string `json:"id"`
	At At     `json:"at"`
}

// Placed is one unit in a tab.
type Placed struct {
	ID   string `json:"id"`
	Hash string `json:"hash"`
	Code string `json:"code"`
	At   At     `json:"at"`
}

// Occupancy is what a tab holds: its units in reading order (rows top to bottom, cells left to right; the units of a
// stack next to each other, oldest first).
type Occupancy struct {
	Tab   Tab      `json:"tab"`
	Items []Placed `json:"items"`
}

// Used counts the occupied cells of a grid tab (a stack counts its footprint once) or the units of a currency tab.
func (o Occupancy) Used() int {
	if !o.Tab.Grid() {
		return len(o.Items)
	}
	seen := map[[2]int]bool{}
	n := 0
	for _, p := range o.Items {
		k := [2]int{p.At.X, p.At.Y}
		if !seen[k] {
			seen[k] = true
			n += p.At.W * p.At.H
		}
	}
	return n
}

// Free reports whether a w by h rectangle at x, y lies inside the grid and touches no unit.
func (o Occupancy) Free(x, y, w, h int) bool {
	cols, rows := o.Tab.Cols, o.Tab.Rows
	if !o.Tab.Grid() || x < 0 || y < 0 || w < 1 || h < 1 || x+w > cols || y+h > rows {
		return false
	}
	for _, p := range o.Items {
		a := p.At
		if x < a.X+a.W && a.X < x+w && y < a.Y+a.H && a.Y < y+h {
			return false
		}
	}
	return true
}

// DefaultStarterTabs is the set a hero starts with: the main tab and three plain tabs (design 4.2, placeholder U).
func DefaultStarterTabs() []Tab {
	out := []Tab{{ID: MainTab, Kind: KindMain, Name: "Main", Cols: DefaultCols, Rows: DefaultRows}}
	for i := 1; i <= 3; i++ {
		out = append(out, Tab{ID: fmt.Sprintf("t%d", i), Kind: KindPlain, Cols: DefaultCols, Rows: DefaultRows})
	}
	return out
}

// ItemSizer is the game's item table as internal/data reads it at runtime (*data.DB). Nothing of it is in the repo.
type ItemSizer interface {
	ItemByCode(code string) *data.ItemBase
}

// DataFootprint is an Options.Footprint over the game's item table (invwidth, invheight). Unknown codes answer ok=false
// and the store then trusts the caller's size.
func DataFootprint(db ItemSizer) func(code string) (w, h int, ok bool) {
	return func(code string) (int, int, bool) {
		if db == nil {
			return 0, 0, false
		}
		b := db.ItemByCode(code)
		if b == nil || b.Width < 1 || b.Height < 1 {
			return 0, 0, false
		}
		return b.Width, b.Height, true
	}
}

// ContentHash is the store's identity of item bytes (hex): units with the same hash may share a stack.
func ContentHash(raw string) string { return hashOf(raw) }

// ---- the occupancy index ----

// group is the units sharing one position: one unit, a stack of up to StackDepth in a grid cell, or a currency slot.
type group struct {
	at    At
	hash  string
	units []*Rec
}

type tabOcc struct {
	cells map[int]*group    // grid: y*cols+x of every covered cell
	slots map[string]*group // currency: by slot
}

// PosFinding is one position problem seen on replay (the record went to the shelf) or an id clash.
type PosFinding struct {
	Kind string `json:"kind"` // outside, overlap, stack, slot, unknown-tab, idclash, move
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Position finding kinds (also the `d2bot ops vault check` kinds).
const (
	PosOutside    = "outside"
	PosOverlap    = "overlap"
	PosStack      = "stack"
	PosSlot       = "slot"
	PosUnknownTab = "unknown-tab"
	PosIDClash    = "idclash"
	PosMove       = "move"
	PosShelf      = "shelf" // a move to the shelf of a record that is not in the cube
)

const maxFindings = 200

type placeErr struct{ kind, text string }

func (e *placeErr) Error() string { return fmt.Sprintf("%s: %s: %s", ErrPlace, e.kind, e.text) }
func (e *placeErr) Unwrap() error { return ErrPlace }

func posErr(kind, format string, a ...any) error {
	return &placeErr{kind: kind, text: fmt.Sprintf(format, a...)}
}

// PlaceKind is the finding kind of a position error ("" when err is not one).
func PlaceKind(err error) string {
	var pe *placeErr
	if errors.As(err, &pe) {
		return pe.kind
	}
	return ""
}

func (s *Store) tabByID(id string) *Tab {
	if id == CubeTab {
		t := cubeTabDef()
		return &t
	}
	for i := range s.tabs {
		if s.tabs[i].ID == id {
			return &s.tabs[i]
		}
	}
	return nil
}

func (s *Store) stackable(r *Rec) bool {
	types := s.opt.StackTypes
	if types == nil {
		types = DefaultStackTypes
	}
	for _, t := range types {
		if r.Code == t || slices.Contains(r.Chain, t) {
			return true
		}
	}
	return false
}

// fit says whether r may take at given the index as it is (r itself must not be in the index).
func (s *Store) fit(r *Rec, at At) error {
	t := s.tabByID(at.Tab)
	if t == nil {
		return posErr(PosUnknownTab, "%s: no tab %q", r.ID, at.Tab)
	}
	o := s.occOf(t.ID)
	if !t.Grid() {
		if at.Slot == "" || at.Slot != r.Code {
			return posErr(PosSlot, "%s (%s) in slot %q of %s", r.ID, r.Code, at.Slot, t.ID)
		}
		return nil
	}
	if at.Slot != "" || at.W < 1 || at.H < 1 || at.X < 0 || at.Y < 0 || at.X+at.W > t.Cols || at.Y+at.H > t.Rows {
		return posErr(PosOutside, "%s at %s outside the %dx%d grid", r.ID, at, t.Cols, t.Rows)
	}
	var join *group
	for y := at.Y; y < at.Y+at.H; y++ {
		for x := at.X; x < at.X+at.W; x++ {
			g := o.cells[y*t.Cols+x]
			if g == nil {
				if join != nil {
					return posErr(PosOverlap, "%s at %s partly covers %s", r.ID, at, join.at)
				}
				continue
			}
			if join == nil {
				if x != at.X || y != at.Y {
					return posErr(PosOverlap, "%s at %s overlaps %s", r.ID, at, g.at)
				}
				join = g
			} else if g != join {
				return posErr(PosOverlap, "%s at %s overlaps %s", r.ID, at, g.at)
			}
		}
	}
	if join == nil {
		return nil
	}
	switch {
	case t.Kind == KindCube:
		return posErr(PosOverlap, "%s at %s overlaps %s in the cube", r.ID, at, join.at)
	case join.at != at:
		return posErr(PosOverlap, "%s at %s overlaps %s", r.ID, at, join.at)
	case join.hash != r.Hash || !s.stackable(r):
		return posErr(PosStack, "%s cannot stack with %s at %s (another item or not stackable)", r.ID, join.units[0].ID, at)
	case len(join.units) >= StackDepth:
		return posErr(PosStack, "%s: the stack at %s holds %d already", r.ID, at, StackDepth)
	}
	return nil
}

// occOf is the index of one tab, made on first use (the cube has no tab line).
func (s *Store) occOf(id string) *tabOcc {
	o := s.occ[id]
	if o == nil {
		o = &tabOcc{cells: map[int]*group{}, slots: map[string]*group{}}
		s.occ[id] = o
	}
	return o
}

// occupy puts r at at; fit must have passed.
func (s *Store) occupy(r *Rec, at At) {
	t := s.tabByID(at.Tab)
	o := s.occOf(t.ID)
	a := at
	r.At = &a
	if !t.Grid() {
		g := o.slots[at.Slot]
		if g == nil {
			g = &group{at: at, hash: r.Hash}
			o.slots[at.Slot] = g
		}
		g.units = append(g.units, r)
		return
	}
	if g := o.cells[at.Y*t.Cols+at.X]; g != nil {
		g.units = append(g.units, r)
		return
	}
	g := &group{at: at, hash: r.Hash, units: []*Rec{r}}
	for y := at.Y; y < at.Y+at.H; y++ {
		for x := at.X; x < at.X+at.W; x++ {
			o.cells[y*t.Cols+x] = g
		}
	}
}

// vacate takes r out of the index and clears its position.
func (s *Store) vacate(r *Rec) {
	if r.At == nil {
		return
	}
	at := *r.At
	r.At = nil
	t := s.tabByID(at.Tab)
	if t == nil {
		return
	}
	o := s.occOf(t.ID)
	var g *group
	if !t.Grid() {
		g = o.slots[at.Slot]
	} else {
		g = o.cells[at.Y*t.Cols+at.X]
	}
	if g == nil {
		return
	}
	g.units = slices.DeleteFunc(g.units, func(u *Rec) bool { return u == r })
	if len(g.units) > 0 {
		return
	}
	if !t.Grid() {
		delete(o.slots, at.Slot)
		return
	}
	for y := at.Y; y < at.Y+at.H; y++ {
		for x := at.X; x < at.X+at.W; x++ {
			delete(o.cells, y*t.Cols+x)
		}
	}
}

func (s *Store) finding(kind, id, text string) {
	s.misplaced++
	s.note(kind, id, text)
}

func (s *Store) note(kind, id, text string) {
	if len(s.findings) < maxFindings {
		s.findings = append(s.findings, PosFinding{Kind: kind, ID: id, Text: text})
	}
}

// placeOrShelf is the replay rule: a position that does not fit leaves the record unplaced and is counted.
func (s *Store) placeOrShelf(r *Rec, at At) {
	if err := s.fit(r, at); err != nil {
		s.finding(PlaceKind(err), r.ID, err.Error())
		return
	}
	s.occupy(r, at)
}

// applyMoves moves every record of the batch or none: all leave their cells first (so two may swap places), then each
// takes its new one in order.
func (s *Store) applyMoves(moves []Move) error {
	if len(moves) == 0 {
		return fmt.Errorf("%w: empty move", ErrInvalid)
	}
	recs := make([]*Rec, len(moves))
	seen := map[string]bool{}
	for i, m := range moves {
		r := s.byID[m.ID]
		if r == nil {
			return ErrNotFound
		}
		if !r.State.Live() || seen[m.ID] {
			return fmt.Errorf("%w: %s cannot move (%s)", ErrState, m.ID, r.State)
		}
		seen[m.ID] = true
		recs[i] = r
	}
	old := make([]*At, len(recs))
	for i, r := range recs {
		old[i] = r.At
		s.vacate(r)
	}
	undo := func(err error) error {
		for _, d := range recs {
			s.vacate(d)
		}
		for j, d := range recs {
			if old[j] != nil {
				s.occupy(d, *old[j])
			}
		}
		return err
	}
	for i, r := range recs {
		if moves[i].At.Tab == ShelfTab {
			if old[i] != nil && old[i].Tab == CubeTab {
				continue // out of the cube with no room anywhere: unplaced, on the shelf
			}
			return undo(posErr(PosShelf, "%s: only an item in the cube may go to the shelf", r.ID))
		}
		if err := s.fit(r, moves[i].At); err != nil {
			return undo(err)
		}
		s.occupy(r, moves[i].At)
	}
	return nil
}

// InTab reports whether the record lies in the tab (ShelfTab: unplaced). A per-tab Order and the tab filter share it.
func (r *Rec) InTab(tab string) bool { return inTab(r, tab) }

func inTab(r *Rec, tab string) bool {
	if tab == ShelfTab {
		return r.At == nil
	}
	return r.At != nil && r.At.Tab == tab
}

func validTabID(id string) bool {
	if id == "" || len(id) > 16 || id == ShelfTab || id == CubeTab {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// applyTab creates or updates a tab. The id, the kind and the geometry never change (an affinity is Aff and AffTier on a
// plain tab); there is exactly one main tab.
func (s *Store) applyTab(t *Tab) error {
	if t == nil || !validTabID(t.ID) || len(t.Name) > 40 || len(t.Aff) > maxAff || t.AffTier < 0 || t.CapTier < 0 {
		return fmt.Errorf("%w: bad tab line", ErrTab)
	}
	if !validTabID(t.Kind) || t.Kind == KindCube {
		return fmt.Errorf("%w: kind %q", ErrTab, t.Kind)
	}
	if len(t.Aff) > 0 && !json.Valid(t.Aff) {
		return fmt.Errorf("%w: affinity is not JSON", ErrTab)
	}
	if (t.Kind == KindMain) != (t.ID == MainTab) {
		return fmt.Errorf("%w: only %q is the main tab", ErrTab, MainTab)
	}
	nt := *t
	if string(nt.Aff) == "null" {
		nt.Aff = nil
	}
	cur := s.tabByID(t.ID)
	if nt.Grid() {
		if nt.Cols == 0 && nt.Rows == 0 {
			nt.Cols, nt.Rows = DefaultCols, DefaultRows
			if cur != nil { // a rename or an affinity line need not repeat the grid
				nt.Cols, nt.Rows = cur.Cols, cur.Rows
			}
		}
		if nt.Cols < 1 || nt.Rows < 1 || nt.Cols > maxGrid || nt.Rows > maxGrid {
			return fmt.Errorf("%w: grid %dx%d", ErrTab, nt.Cols, nt.Rows)
		}
	} else {
		nt.Cols, nt.Rows = 0, 0
	}
	if cur != nil {
		if cur.Kind != nt.Kind {
			return fmt.Errorf("%w: %s is %s, not %s", ErrTab, cur.ID, cur.Kind, nt.Kind)
		}
		if cur.Cols != nt.Cols || cur.Rows != nt.Rows {
			return fmt.Errorf("%w: %s keeps its %dx%d grid", ErrTab, cur.ID, cur.Cols, cur.Rows)
		}
		nt.Order = cur.Order
		*cur = nt
		return nil
	}
	if len(s.tabs) >= maxTabs {
		return fmt.Errorf("%w: at most %d tabs", ErrTab, maxTabs)
	}
	nt.Order = len(s.tabs)
	s.tabs = append(s.tabs, nt)
	s.occ[nt.ID] = &tabOcc{cells: map[int]*group{}, slots: map[string]*group{}}
	return nil
}

// applyOrder sets the player's tab order: a permutation of every tab id.
func (s *Store) applyOrder(order []string) error {
	if len(order) != len(s.tabs) {
		return fmt.Errorf("%w: order names %d of %d tabs", ErrTab, len(order), len(s.tabs))
	}
	pos := map[string]int{}
	for i, id := range order {
		if s.tabByID(id) == nil {
			return fmt.Errorf("%w: no tab %q", ErrTab, id)
		}
		if _, dup := pos[id]; dup {
			return fmt.Errorf("%w: %q twice", ErrTab, id)
		}
		pos[id] = i
	}
	sort.SliceStable(s.tabs, func(i, j int) bool { return pos[s.tabs[i].ID] < pos[s.tabs[j].ID] })
	for i := range s.tabs {
		s.tabs[i].Order = i
	}
	return nil
}

// rebuildOcc rebuilds the index from the records' positions (snapshot load). A position that no longer fits goes to the
// shelf with a finding, as on replay.
func (s *Store) rebuildOcc() {
	s.occ = map[string]*tabOcc{}
	for i, t := range s.tabs {
		if string(t.Aff) == "null" {
			s.tabs[i].Aff = nil
		}
		s.occ[t.ID] = &tabOcc{cells: map[int]*group{}, slots: map[string]*group{}}
	}
	for _, r := range s.recs {
		if r.At == nil {
			continue
		}
		at := *r.At
		r.At = nil
		if r.State.Live() {
			s.placeOrShelf(r, at)
		}
	}
}

// ---- public operations ----

// TabsOn reports the knob loot.vaultTabs as the store reads it.
func (s *Store) TabsOn() bool { return s.opt.Tabs != nil && s.opt.Tabs() }

// Tabs is the hero's tabs in the player's order. Before the first tab operation it is the starter set (not yet written).
func (s *Store) Tabs() []Tab {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tabs) == 0 {
		st := s.starters()
		for i := range st {
			st[i].Order = i
		}
		return st
	}
	return slices.Clone(s.tabs)
}

func (s *Store) starters() []Tab {
	if len(s.opt.StarterTabs) > 0 {
		return slices.Clone(s.opt.StarterTabs)
	}
	return DefaultStarterTabs()
}

// Occupancy is what tab holds now. An unknown tab is ErrTab.
func (s *Store) Occupancy(tab string) (Occupancy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tabs) == 0 {
		for _, t := range s.starters() {
			if t.ID == tab {
				if t.Grid() && t.Cols == 0 {
					t.Cols, t.Rows = DefaultCols, DefaultRows
				}
				return Occupancy{Tab: t}, nil
			}
		}
	}
	t := s.tabByID(tab)
	if t == nil {
		return Occupancy{}, fmt.Errorf("%w: no tab %q", ErrTab, tab)
	}
	o := Occupancy{Tab: *t}
	for _, r := range s.recs {
		if r.At != nil && r.At.Tab == tab {
			o.Items = append(o.Items, Placed{ID: r.ID, Hash: r.Hash, Code: r.Code, At: *r.At})
		}
	}
	sort.SliceStable(o.Items, func(i, j int) bool {
		a, b := o.Items[i].At, o.Items[j].At
		if a.Slot != b.Slot {
			return a.Slot < b.Slot
		}
		if a.Y != b.Y {
			return a.Y < b.Y
		}
		return a.X < b.X
	})
	return o, nil
}

// ensureTabsLocked writes the starter tabs before the first tab operation.
func (s *Store) ensureTabsLocked() error {
	if len(s.tabs) > 0 {
		return nil
	}
	var evs []*event
	for _, t := range s.starters() {
		t := t
		evs = append(evs, &event{Ev: "tab", Tab: &t, Reason: "starter"})
	}
	return s.commitBatch(evs)
}

func (s *Store) tabsGate(ver uint64) error {
	if !s.TabsOn() {
		return ErrTabsOff
	}
	if ver != 0 && ver != s.ver {
		return ErrStale
	}
	return s.ensureTabsLocked()
}

// checkFootprint compares a grid position's size with the game's footprint for the item, when the store has the table.
func (s *Store) checkFootprint(r *Rec, at At) error {
	if s.opt.Footprint == nil || at.Slot != "" || at.Tab == ShelfTab {
		return nil
	}
	if w, h, ok := s.opt.Footprint(r.Code); ok && (w != at.W || h != at.H) {
		return posErr(PosOutside, "%s (%s) is %dx%d, not %dx%d", r.ID, r.Code, w, h, at.W, at.H)
	}
	return nil
}

// Place puts one live record at a position (a shelf record into a tab, or a move of a placed one). ver is the Version the
// caller planned against (0: no check; changed since: ErrStale). One `move` line.
func (s *Store) Place(id string, at At, ver uint64) error {
	return s.Move([]Move{{ID: id, At: at}}, ver)
}

// Move moves live records as one batch: all or none, one `move` line. A position that is not free, outside its grid, a
// stack of another content or over StackDepth, or an unknown tab refuses the whole batch with ErrPlace (PlaceKind names
// why). Moving to the shelf is refused (PosShelf) except for a record in the cube: a take with no room anywhere.
func (s *Store) Move(moves []Move, ver uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.tabsGate(ver); err != nil {
		return err
	}
	for _, m := range moves {
		if r := s.byID[m.ID]; r != nil {
			if err := s.checkFootprint(r, m.At); err != nil {
				return err
			}
		}
	}
	// Dry run on the live index, then put everything back: the same batch then applies through the log line.
	old := map[string]At{}
	for _, m := range moves {
		if r := s.byID[m.ID]; r != nil && r.At != nil {
			old[m.ID] = *r.At
		}
	}
	if err := s.applyMoves(moves); err != nil {
		return err
	}
	for _, m := range moves {
		s.vacate(s.byID[m.ID])
	}
	for _, m := range moves {
		if a, ok := old[m.ID]; ok {
			s.occupy(s.byID[m.ID], a)
		}
	}
	return s.commit(&event{Ev: "move", Moves: slices.Clone(moves)})
}

// AddAt records a new drop at a position in one `add` line (the log line that creates a record also places it). With
// at nil it is Add. A position needs tabs on; ver as Place.
func (s *Store) AddAt(it Item, at *At, ver uint64) (*Rec, error) { return s.add(it, at, ver, false) }

// SetTab creates a tab or changes one (name, affinity, tiers; the kind only between plain and affinity). reason is the
// order that paid for it, or a word ("rename"). One `tab` line.
func (s *Store) SetTab(t Tab, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.tabsGate(0); err != nil {
		return err
	}
	// Validate on a copy of the tab list.
	saveTabs, saveOcc := slices.Clone(s.tabs), s.occ
	s.occ = maps.Clone(saveOcc)
	err := s.applyTab(&t)
	s.tabs, s.occ = saveTabs, saveOcc
	if err != nil {
		return err
	}
	return s.commit(&event{Ev: "tab", Tab: &t, Reason: reason})
}

// OrderTabs sets the player's tab order (every tab id once). ver as Place. One `tabs` line.
func (s *Store) OrderTabs(order []string, ver uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.tabsGate(ver); err != nil {
		return err
	}
	save := slices.Clone(s.tabs)
	err := s.applyOrder(order)
	s.tabs = save
	if err != nil {
		return err
	}
	return s.commit(&event{Ev: "tabs", Order: slices.Clone(order)})
}

// Unplaced is the shelf: live records without a position, oldest first.
func (s *Store) Unplaced() []Rec {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Rec
	for _, r := range s.recs {
		if r.State.Live() && r.At == nil {
			out = append(out, *r)
		}
	}
	return out
}

// PosFindings is the position problems seen on replay (the records named went to the shelf) and id clashes.
func (s *Store) PosFindings() []PosFinding {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.findings)
}
