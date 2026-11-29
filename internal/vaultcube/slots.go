package vaultcube

import (
	"fmt"
	"slices"

	"d2lod-bot/internal/vault"
)

// The cube's contents (card vaultcubedrawer). What the player drags into the cube stays there across reloads and
// restarts: the journal keeps one Slot per record with its cell in the cube's grid, and a cube version (CVer) that every
// change bumps so a page that drew an older cube is refused as stale. A record in the cube keeps its vault position:
// the vault store knows nothing of the cube (a position is vault-side only), so its tab cell stays taken and the page
// draws it there as "in the cube". Combine settles the slots: the inputs it consumed leave, the outputs come in at the
// first free cells (a result the cube has no room for stays where the player chain put it).

// Cols and Rows are the cube's grid. S: the Horadric Cube's 3 by 4 inventory (the game's layout table, read for the
// stash and the pack in internal/data/layout.go; the cube page entry itself not re-read here).
const (
	Cols = 3
	Rows = 4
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

// Typed refusals of the slot changes (besides ErrOff, ErrNoCube, ErrMeasured, ErrInput and ErrStale).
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

// liveSlots drops the slots whose record is gone or no longer live (sold, kept, discarded by another path).
func liveSlots(st *vault.Store, in []Slot) []Slot {
	out := make([]Slot, 0, len(in))
	for _, s := range in {
		if r, ok := st.Get(s.ID); ok && r.State.Live() {
			out = append(out, s)
		}
	}
	return out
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

// Slots changes the cube's contents: op put places records (all or none), op take removes them. cver is the cube
// version the page drew; a change in between refuses as stale and nothing is written. Every change is one journal
// write and one log line ("vault cube: put ..." / "vault cube: take ...").
func (d *Desk) Slots(r Request) (View, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	st, err := d.slotGate()
	if err != nil {
		return View{}, err
	}
	j, err := d.journal()
	if err != nil {
		return View{}, err
	}
	if a, _ := d.find((*Order).active); a != nil {
		return View{}, cubeErr(ErrBusy, "the cube is combining: wait a moment")
	}
	if r.CVer != j.CVer {
		return View{}, cubeErr(ErrStale, "the cube changed: look again")
	}
	slots := liveSlots(st, j.Slots)
	var line string
	switch r.Op {
	case OpTake:
		if len(r.Take) == 0 {
			return View{}, cubeErr(ErrInput, "name the items to take out of the cube")
		}
		for _, id := range r.Take {
			i := slices.IndexFunc(slots, func(s Slot) bool { return s.ID == id })
			if i < 0 {
				return View{}, cubeErr(ErrInput, "%s is not in the cube", id)
			}
			slots = slices.Delete(slots, i, i+1)
		}
		line = fmt.Sprintf("take %v", r.Take)
	case OpPut:
		if slots, line, err = d.put1(st, slots, r.Put); err != nil {
			return View{}, err
		}
	default:
		return View{}, cubeErr(ErrInput, "op is put or take")
	}
	next := *j
	next.Slots, next.CVer = slots, j.CVer+1
	if err := d.save(&next); err != nil {
		return View{}, cubeErr(ErrJournal, "the cube could not be saved (%v): nothing moved", err)
	}
	d.log("%s (cube version %d)", line, next.CVer)
	return d.viewLocked(), nil
}

// put1 places every put or none. A record already in the cube moves inside it.
func (d *Desk) put1(st *vault.Store, slots []Slot, puts []Put) ([]Slot, string, error) {
	if len(puts) == 0 {
		return nil, "", cubeErr(ErrInput, "name the items to put into the cube")
	}
	moving := make([]string, 0, len(puts))
	for _, p := range puts {
		if slices.Contains(moving, p.ID) {
			return nil, "", cubeErr(ErrInput, "%s is put twice", p.ID)
		}
		moving = append(moving, p.ID)
	}
	occ := slices.DeleteFunc(slices.Clone(slots), func(s Slot) bool { return slices.Contains(moving, s.ID) })
	line := "put"
	for _, p := range puts {
		rec, ok := st.Get(p.ID)
		switch {
		case !ok || !rec.State.Live():
			return nil, "", cubeErr(ErrInput, "%s is not in the vault", p.ID)
		case rec.State != vault.Recorded || rec.Hold != "" || rec.Stage != "" || rec.InFlight || rec.RevQ:
			return nil, "", cubeErr(ErrInput, "the %s is busy (%s): let it finish first", label(rec), rec.Status())
		case rec.Pin:
			return nil, "", cubeErr(ErrInput, "the %s is pinned: unpin it to cube it", label(rec))
		}
		w, h, ok := d.size(rec.Code)
		if !ok || w < 1 || h < 1 {
			return nil, "", cubeErr(ErrFootprint, "the size of the %s is not known here", label(rec))
		}
		var x, y int
		if p.X == nil || p.Y == nil {
			if x, y, ok = FirstFit(occ, w, h); !ok {
				return nil, "", cubeErr(ErrFull, "the cube has no room for the %s: take something out first", label(rec))
			}
		} else {
			x, y = *p.X, *p.Y
			if e := fits(occ, x, y, w, h); e != nil {
				if e == ErrOutside {
					return nil, "", cubeErr(ErrOutside, "the %s does not fit there: it is %d by %d", label(rec), w, h)
				}
				return nil, "", cubeErr(ErrOverlap, "that place in the cube is taken")
			}
		}
		if len(occ) >= Cols*Rows {
			return nil, "", cubeErr(ErrFull, "the cube is full")
		}
		occ = append(occ, Slot{ID: p.ID, X: x, Y: y, W: w, H: h})
		line += fmt.Sprintf(" %s at %d,%d", p.ID, x, y)
	}
	return occ, line, nil
}

// settleSlots is the cube after a finished order (callers hold mu): the consumed inputs leave, the outputs come in at
// the first free cells while there is room. A failed order leaves the cube as it was.
func (d *Desk) settleSlots(st *vault.Store, o *Order) {
	j, err := d.journal()
	if err != nil {
		return
	}
	gone := make([]string, 0, len(o.Consumed))
	for _, i := range o.Consumed {
		gone = append(gone, o.Inputs[i])
	}
	slots := slices.DeleteFunc(liveSlots(st, j.Slots), func(s Slot) bool { return slices.Contains(gone, s.ID) })
	for _, id := range o.Made {
		r, ok := st.Get(id)
		if !ok || slices.ContainsFunc(slots, func(s Slot) bool { return s.ID == id }) {
			continue
		}
		w, h, ok := d.size(r.Code)
		if !ok {
			continue
		}
		if x, y, ok := FirstFit(slots, w, h); ok {
			slots = append(slots, Slot{ID: id, X: x, Y: y, W: w, H: h})
		}
	}
	next := *j
	next.Slots, next.CVer = slots, j.CVer+1
	if err := d.save(&next); err != nil {
		d.log("order %s: the cube contents could not be written (%v)", o.ID, err)
	}
}

// slotViews is the cube's contents for the page (live records only).
func slotViews(st *vault.Store, slots []Slot) []SlotView {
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
