package vaultplace

import (
	"cmp"
	"fmt"
	"slices"
)

// Plan runs the DROP chain (design 5.1) for one ground item: claimers in the player's tab order (affinity tabs and
// the currency tab of its kind), then the main tab's door (the filter), then the main tab, then (plainOverflow) the
// plain tabs without affinity in order, else Nowhere. It changes nothing; it is the dry run the recorder evaluates
// before walking, and the store commits the answer with its version.
func (p *Placer) Plan(it Item, fp Footprint, tabs []Tab, occ Occupancy, door Door) Decision {
	if fp.W < 1 || fp.H < 1 {
		return Decision{Outcome: Nowhere, Why: fmt.Sprintf("bad footprint %dx%d", fp.W, fp.H)}
	}
	if d, ok := p.claimers(it, fp, tabs, occ); ok {
		return d
	}
	if door != nil && !door.Admit(it) {
		return Decision{Outcome: Ignore, Why: "filter"}
	}
	if d, ok := p.mainThenPool(it, fp, tabs, occ, p.c.PlainOverflow); ok {
		return d
	}
	return Decision{Outcome: Nowhere, Why: noRoom(fp)}
}

// PlanPlayer runs the PLAYER chain (design 5.2) for an item that enters by the player's own action: never filtered,
// never lost. Claimers, main, plain tabs, any grid tab with room, then the shelf.
func (p *Placer) PlanPlayer(it Item, fp Footprint, tabs []Tab, occ Occupancy) Decision {
	if fp.W >= 1 && fp.H >= 1 {
		if d, ok := p.claimers(it, fp, tabs, occ); ok {
			return d
		}
		if d, ok := p.mainThenPool(it, fp, tabs, occ, true); ok {
			return d
		}
		for _, t := range tabs {
			if p.isGrid(t) {
				if d, ok := p.tryGrid(t, it, fp, occ); ok {
					d.Why = "any " + t.ID
					return d
				}
			}
		}
	}
	return Decision{Outcome: Shelf, Why: noRoom(fp)}
}

func noRoom(fp Footprint) string { return fmt.Sprintf("no room for a %d by %d item", fp.W, fp.H) }

func (p *Placer) claimers(it Item, fp Footprint, tabs []Tab, occ Occupancy) (Decision, bool) {
	for _, t := range tabs {
		var d Decision
		var ok bool
		switch {
		case p.c.currency(t.Kind) != nil:
			d, ok = p.tryCurrency(t, it, occ)
		case p.claims(t, it):
			d, ok = p.tryGrid(t, it, fp, occ)
		default:
			continue
		}
		if ok {
			d.Why = "claim " + t.ID
			return d, true
		}
	}
	return Decision{}, false
}

func (p *Placer) mainThenPool(it Item, fp Footprint, tabs []Tab, occ Occupancy, pool bool) (Decision, bool) {
	for _, t := range tabs {
		if t.Kind == KindMain {
			if d, ok := p.tryGrid(t, it, fp, occ); ok {
				d.Why = "main"
				return d, true
			}
		}
	}
	if !pool {
		return Decision{}, false
	}
	for _, t := range tabs {
		if t.Kind == KindPlain && t.Aff == nil {
			if d, ok := p.tryGrid(t, it, fp, occ); ok {
				d.Why = "overflow " + t.ID
				return d, true
			}
		}
	}
	return Decision{}, false
}

func (p *Placer) isGrid(t Tab) bool { return t.Kind == KindMain || t.Kind == KindPlain }

func (p *Placer) size(t Tab) (int, int) {
	c, r := t.Cols, t.Rows
	if c <= 0 {
		c = p.c.Grid.Cols
	}
	if r <= 0 {
		r = p.c.Grid.Rows
	}
	return c, r
}

func (p *Placer) stackable(types []string) bool {
	return slices.ContainsFunc(p.c.Stackable, func(s string) bool { return slices.Contains(types, s) })
}

// tryGrid: join the first stack (reading order) of the same content with room, else the first free rectangle in
// reading order. Never moves what is placed; no rotation.
func (p *Placer) tryGrid(t Tab, it Item, fp Footprint, occ Occupancy) (Decision, bool) {
	cols, rows := p.size(t)
	units := occ.Units(t.ID)
	if p.stackable(it.Types) && it.Hash != "" {
		if at, ok := p.joinStack(units, it, fp); ok {
			at.Tab = t.ID
			return Decision{Outcome: Place, At: at, Stack: true}, true
		}
	}
	if fp.W > cols || fp.H > rows {
		return Decision{}, false
	}
	used := make([]bool, cols*rows)
	for _, u := range units {
		for y := max(u.At.Y, 0); y < min(u.At.Y+u.At.H, rows); y++ {
			for x := max(u.At.X, 0); x < min(u.At.X+u.At.W, cols); x++ {
				used[y*cols+x] = true
			}
		}
	}
	for y := 0; y+fp.H <= rows; y++ {
		for x := 0; x+fp.W <= cols; x++ {
			if rectFree(used, cols, x, y, fp) {
				return Decision{Outcome: Place, At: At{Tab: t.ID, X: x, Y: y, W: fp.W, H: fp.H}}, true
			}
		}
	}
	return Decision{}, false
}

func rectFree(used []bool, cols, x0, y0 int, fp Footprint) bool {
	for y := y0; y < y0+fp.H; y++ {
		for x := x0; x < x0+fp.W; x++ {
			if used[y*cols+x] {
				return false
			}
		}
	}
	return true
}

func (p *Placer) joinStack(units []Unit, it Item, fp Footprint) (At, bool) {
	type cell struct{ x, y int }
	count := map[cell]int{}
	mixed := map[cell]bool{}
	var order []cell
	for _, u := range units {
		k := cell{u.At.X, u.At.Y}
		if _, seen := count[k]; !seen {
			order = append(order, k)
		}
		count[k]++
		if u.Hash != it.Hash || u.At.W != fp.W || u.At.H != fp.H {
			mixed[k] = true
		}
	}
	slices.SortFunc(order, func(a, b cell) int { return cmp.Or(cmp.Compare(a.y, b.y), cmp.Compare(a.x, b.x)) })
	for _, k := range order {
		if !mixed[k] && count[k] < p.c.StackDepth {
			return At{X: k.x, Y: k.y, W: fp.W, H: fp.H}, true
		}
	}
	return At{}, false
}

// CapKey is the key a currency tab counts an item under: its gem type, or its base code. "" when the tab does not
// accept the item.
func (p *Placer) CapKey(tabKind string, code string, types []string) string {
	d := p.c.currency(tabKind)
	if d == nil || !slices.ContainsFunc(d.Accepts, func(a string) bool { return slices.Contains(types, a) }) {
		return ""
	}
	if d.CapBy == "gemtype" {
		return p.GemType(types)
	}
	return code
}

// Cap is a currency tab's per-type cap at its tier (tier 0 counts as 1; a tier past the table is the last one).
func (p *Placer) Cap(t Tab) int {
	d := p.c.currency(t.Kind)
	if d == nil {
		return 0
	}
	i := min(max(t.CapTier, 1), len(d.Caps)) - 1
	return d.Caps[i]
}

func (p *Placer) tryCurrency(t Tab, it Item, occ Occupancy) (Decision, bool) {
	key := p.CapKey(t.Kind, it.Code, it.Types)
	if key == "" || it.Code == "" {
		return Decision{}, false
	}
	n, slot := 0, false
	for _, u := range occ.Units(t.ID) {
		if p.CapKey(t.Kind, u.Code, u.Types) == key {
			n++
		}
		slot = slot || u.At.Slot == it.Code
	}
	if n >= p.Cap(t) {
		return Decision{}, false
	}
	return Decision{Outcome: Place, At: At{Tab: t.ID, Slot: it.Code}, Stack: slot}, true
}
