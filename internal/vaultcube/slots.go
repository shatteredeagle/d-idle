package vaultcube

import (
	"errors"
	"fmt"
	"hash/fnv"
	"slices"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/vaulttabs"
)

// The cube's contents (card vaultcubedrawer; since card vaultglue they live in the vault store). The cube is a place the
// vault knows (vault.CubeTab): a record put in the cube moves there and FREES its tab cell, as in the game; out of the
// cube it takes a free place again, through the player chain, else the shelf. Nothing about the cube's contents is kept
// in the journal. The cube version (CVer) is a fingerprint of what the cube holds and where, so a page that drew another
// cube is refused as stale while a change elsewhere in the vault (a drop recorded) is not. Combine puts its outputs into
// the first free cube cells (addOutput).

// Cols and Rows are the cube's grid (vault.CubeCols by vault.CubeRows).
const (
	Cols = vault.CubeCols
	Rows = vault.CubeRows
)

// Slot is one record in the cube at its top-left cell; W and H are its footprint from the game's item table.
type Slot struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
	W  int    `json:"w"`
	H  int    `json:"h"`
}

// SlotView is a slot as the page reads it, with what it needs to draw the cell.
type SlotView struct {
	Slot
	Code    string `json:"code"`
	Name    string `json:"name"`
	Quality int    `json:"q"`
}

// Put is one record into the cube: X and Y nil is "the first free cell" (a drop on the Cube button, a tap).
type Put struct {
	ID string `json:"id"`
	X  *int   `json:"x,omitempty"`
	Y  *int   `json:"y,omitempty"`
}

// Typed refusals of the slot changes (besides ErrOff, ErrNoCube, ErrMeasured, ErrInput, ErrBusy and ErrStale).
var (
	ErrOverlap   = &Error{Code: "overlap"}   // the cell is taken by another item in the cube
	ErrOutside   = &Error{Code: "outside"}   // the item would stick out of the cube's grid
	ErrFull      = &Error{Code: "full"}      // first fit: no free place of the item's size
	ErrFootprint = &Error{Code: "footprint"} // the item's size is unknown here
)

// Ops of Request.Op.
const (
	OpCombine = "combine" // the default
	OpPut     = "put"
	OpTake    = "take"
)

// WhereCube is the Order.Where of an output that went into the cube.
const WhereCube = vault.CubeTab

// slotGate is the gate of a slot change: tabs on, the cube owned, not a measured run. The cube verb is not needed to
// fill the cube.
func (d *Desk) slotGate() (*vault.Store, error) {
	var st *vault.Store
	if d.Store != nil {
		st = d.Store()
	}
	switch {
	case st == nil || !st.TabsOn():
		return nil, cubeErr(ErrOff, "the vault cube needs vault tabs (loot.vaultTabs 0)")
	case !d.ownedLocked():
		return nil, cubeErr(ErrNoCube, "the cube unlocks when your hero finds the Horadric Cube")
	case d.Measured != nil && d.Measured():
		return nil, cubeErr(ErrMeasured, "the vault cube is off in a measured run")
	}
	return st, nil
}

// cubeSlots is what the cube holds now, in reading order.
func cubeSlots(st *vault.Store) []Slot {
	o, err := st.Occupancy(vault.CubeTab)
	if err != nil {
		return nil
	}
	out := make([]Slot, 0, len(o.Items))
	for _, p := range o.Items {
		out = append(out, Slot{ID: p.ID, X: p.At.X, Y: p.At.Y, W: p.At.W, H: p.At.H})
	}
	return out
}

// cubeVer is the fingerprint of the cube's contents; 0 is the empty cube.
func cubeVer(slots []SlotView) uint64 {
	if len(slots) == 0 {
		return 0
	}
	h := fnv.New64a()
	for _, s := range slots {
		fmt.Fprintf(h, "%s@%d,%d;", s.ID, s.X, s.Y)
	}
	if v := h.Sum64(); v != 0 {
		return v
	}
	return 1
}

func overlaps(a Slot, x, y, w, h int) bool {
	return x < a.X+a.W && a.X < x+w && y < a.Y+a.H && a.Y < y+h
}

// fits reports whether a w by h item at x, y is inside the grid and free of every slot in occ.
func fits(occ []Slot, x, y, w, h int) error {
	if x < 0 || y < 0 || x+w > Cols || y+h > Rows {
		return ErrOutside
	}
	for _, s := range occ {
		if overlaps(s, x, y, w, h) {
			return ErrOverlap
		}
	}
	return nil
}

// FirstFit is the first free top-left cell for a w by h item in reading order.
func FirstFit(occ []Slot, w, h int) (int, int, bool) {
	for y := 0; y+h <= Rows; y++ {
		for x := 0; x+w <= Cols; x++ {
			if fits(occ, x, y, w, h) == nil {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func (d *Desk) size(code string) (int, int, bool) {
	if d.Size == nil {
		return 0, 0, false
	}
	return d.Size(code)
}

// Slots changes the cube's contents: op put places records (all or none), op take sends them back to the vault. cver is
// the cube version the page drew; a change of the cube in between refuses as stale and nothing moves. Every change is one
// vault `move` line and one log line ("vault cube: put ..." / "vault cube: take ...").
func (d *Desk) Slots(r Request) (View, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	st, err := d.slotGate()
	if err != nil {
		return View{}, err
	}
	if a, _ := d.find((*Order).active); a != nil {
		return View{}, cubeErr(ErrBusy, "the cube is combining: wait a moment")
	}
	if r.CVer != cubeVer(slotViews(st)) {
		return View{}, cubeErr(ErrStale, "the cube changed: look again")
	}
	slots := cubeSlots(st)
	var line string
	switch r.Op {
	case OpTake:
		line, err = d.take(st, slots, r.Take)
	case OpPut:
		line, err = d.putSlots(st, slots, r.Put)
	default:
		err = cubeErr(ErrInput, "op is put or take")
	}
	if err != nil {
		return View{}, err
	}
	v := d.viewLocked()
	d.log("%s (cube version %d)", line, v.CVer)
	return v, nil
}

// putSlots places every put or none. A record already in the cube moves inside it; a record from a tab frees its cell.
func (d *Desk) putSlots(st *vault.Store, slots []Slot, puts []Put) (string, error) {
	if len(puts) == 0 {
		return "", cubeErr(ErrInput, "name the items to put into the cube")
	}
	moving := make([]string, 0, len(puts))
	for _, p := range puts {
		if slices.Contains(moving, p.ID) {
			return "", cubeErr(ErrInput, "%s is put twice", p.ID)
		}
		moving = append(moving, p.ID)
	}
	occ := slices.DeleteFunc(slices.Clone(slots), func(s Slot) bool { return slices.Contains(moving, s.ID) })
	line := "put"
	moves := make([]vault.Move, 0, len(puts))
	for _, p := range puts {
		rec, ok := st.Get(p.ID)
		switch {
		case !ok || !rec.State.Live():
			return "", cubeErr(ErrInput, "%s is not in the vault", p.ID)
		case rec.State != vault.Recorded || rec.Hold != "" || rec.Stage != "" || rec.InFlight || rec.RevQ:
			return "", cubeErr(ErrInput, "the %s is busy (%s): let it finish first", label(rec), rec.Status())
		case rec.Pin:
			return "", cubeErr(ErrInput, "the %s is pinned: unpin it to cube it", label(rec))
		}
		w, h, ok := d.size(rec.Code)
		if !ok || w < 1 || h < 1 {
			return "", cubeErr(ErrFootprint, "the size of the %s is not known here", label(rec))
		}
		var x, y int
		if p.X == nil || p.Y == nil {
			if x, y, ok = FirstFit(occ, w, h); !ok {
				return "", cubeErr(ErrFull, "the cube has no room for the %s: take something out first", label(rec))
			}
		} else {
			x, y = *p.X, *p.Y
			if e := fits(occ, x, y, w, h); e != nil {
				if e == ErrOutside {
					return "", cubeErr(ErrOutside, "the %s does not fit there: it is %d by %d", label(rec), w, h)
				}
				return "", cubeErr(ErrOverlap, "that place in the cube is taken")
			}
		}
		occ = append(occ, Slot{ID: p.ID, X: x, Y: y, W: w, H: h})
		moves = append(moves, vault.Move{ID: p.ID, At: vault.At{Tab: vault.CubeTab, X: x, Y: y, W: w, H: h}})
		line += fmt.Sprintf(" %s at %d,%d", p.ID, x, y)
	}
	if err := st.Move(moves, 0); err != nil {
		return "", storeErr(err)
	}
	return line, nil
}

// take sends records out of the cube through the player chain (claimers, main, plain tabs, any grid tab with room); a
// record with no room anywhere goes to the shelf (never lost). All or none; a plan gone stale is planned once more.
func (d *Desk) take(st *vault.Store, slots []Slot, ids []string) (string, error) {
	if len(ids) == 0 {
		return "", cubeErr(ErrInput, "name the items to take out of the cube")
	}
	for i, id := range ids {
		if !slices.ContainsFunc(slots, func(s Slot) bool { return s.ID == id }) || slices.Contains(ids[:i], id) {
			return "", cubeErr(ErrInput, "%s is not in the cube", id)
		}
	}
	var err error
	for try := 0; try < 2; try++ {
		ver, moves := d.planTake(st, ids)
		if err = st.Move(moves, ver); err == nil {
			line := "take"
			for _, m := range moves {
				line += fmt.Sprintf(" %s to %s", m.ID, m.At.Tab)
			}
			return line, nil
		}
		if !errors.Is(err, vault.ErrStale) {
			break
		}
	}
	return "", storeErr(err)
}

// planTake places each record as the player chain would, one after the other (each takes room the next cannot have).
func (d *Desk) planTake(st *vault.Store, ids []string) (uint64, []vault.Move) {
	ver, tabs, lay := vaulttabs.Input(st)
	moves := make([]vault.Move, 0, len(ids))
	for _, id := range ids {
		rec, _ := st.Get(id)
		at := vault.At{Tab: vault.ShelfTab}
		if w, h, ok := d.size(rec.Code); ok && d.Placer != nil {
			if dec := d.Placer.PlanPlayer(vaulttabs.Item(rec.Item), vaultplace.Footprint{W: w, H: h}, tabs, lay); dec.Outcome == vaultplace.Place {
				at = vaulttabs.StoreAt(dec.At)
				lay[at.Tab] = append(lay[at.Tab], vaultplace.Unit{ID: id, At: dec.At, Hash: rec.Hash, Code: rec.Code, Types: rec.Chain})
			}
		}
		moves = append(moves, vault.Move{ID: id, At: at})
	}
	return ver, moves
}

// storeErr maps a refused vault move to a typed cube refusal.
func storeErr(err error) error {
	switch {
	case errors.Is(err, vault.ErrStale):
		return cubeErr(ErrStale, "the vault changed: look again")
	case errors.Is(err, vault.ErrPlace):
		if vault.PlaceKind(err) == vault.PosOutside {
			return cubeErr(ErrOutside, "%v", err)
		}
		return cubeErr(ErrOverlap, "that place is taken: look again")
	case errors.Is(err, vault.ErrTabsOff):
		return cubeErr(ErrOff, "the vault cube needs vault tabs (loot.vaultTabs 0)")
	}
	return cubeErr(ErrInput, "%v", err)
}

// addOutput records one Combine output: into the first free cube cells when the vault has tabs and the size is known,
// else (and when the cube has no room) through the player chain.
func (d *Desk) addOutput(st *vault.Store, it vault.Item) (*vault.Rec, string, error) {
	if st.TabsOn() {
		if w, h, ok := d.size(it.Code); ok {
			if x, y, ok := FirstFit(cubeSlots(st), w, h); ok {
				if rec, err := st.AddAt(it, &vault.At{Tab: vault.CubeTab, X: x, Y: y, W: w, H: h}, 0); err == nil {
					return rec, WhereCube, nil
				}
			}
		}
	}
	return vaulttabs.AddPlayer(d.Placer, d.Size, st, it)
}

// slotViews is the cube's contents for the page.
func slotViews(st *vault.Store) []SlotView {
	slots := cubeSlots(st)
	out := make([]SlotView, 0, len(slots))
	for _, s := range slots {
		r, ok := st.Get(s.ID)
		if !ok || !r.State.Live() {
			continue
		}
		out = append(out, SlotView{Slot: s, Code: r.Code, Name: label(r), Quality: r.Quality})
	}
	return out
}
