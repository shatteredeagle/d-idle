package vaultplace

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Tier is an affinity tier (design 9.1): what shape of the row-by-rarity grid a tab may claim.
type Tier int

const (
	TierNone     Tier = iota
	TierRarity        // A: whole rarity columns
	TierType          // B: whole type rows (or columns)
	TierTypeRare      // C: any cells ("rare gloves")
)

// Affinity is the `aff` object of a tab: ticked cells of the row-by-rarity grid. A one-tick row (gems, runes, the
// other row) is ticked when its list is non-empty.
type Affinity struct {
	V     int                 `json:"v"`
	Cells map[string][]string `json:"cells"`
}

// Filter is the main tab's filter (design 8): the grid (ticked = let in; a row absent from Grid lets everything in),
// the Always and Never name lists (case-insensitive "contains" on the ground label), the gem sub-grid (gem type code
// to ticked grade codes; a type absent lets every grade in) and the one ON/OFF toggle. Fields are only these (B2).
type Filter struct {
	On     bool                `json:"on"`
	Grid   map[string][]string `json:"grid,omitempty"`
	Always []string            `json:"always,omitempty"`
	Never  []string            `json:"never,omitempty"`
	Gems   map[string][]string `json:"gems,omitempty"`
}

// Placer holds the table; it is safe for concurrent use.
type Placer struct{ c *Config }

// New returns a placer for a validated table.
func New(c *Config) *Placer { return &Placer{c: c} }

// Config returns the table.
func (p *Placer) Config() *Config { return p.c }

// RowOf is the grid row of an item: the first row (table order) one of whose types is in the item's chain, else the
// table's other row.
func (p *Placer) RowOf(it Item) string {
	for _, r := range p.c.Rows {
		for _, t := range r.Types {
			if slices.Contains(it.Types, t) {
				return r.ID
			}
		}
	}
	return p.c.OtherRow
}

// RarityOf maps the game quality to a rarity word; "" when unknown.
func (p *Placer) RarityOf(q int) string { return p.c.Rarity[strconv.Itoa(q)] }

func (p *Placer) oneTick(row string) bool {
	if row == p.c.OtherRow {
		return true
	}
	for _, r := range p.c.Rows {
		if r.ID == row {
			return r.NoRarity
		}
	}
	return false
}

// cellTicked reads a row-by-rarity grid. A rarity row with unknown rarity is never ticked here; callers decide what
// unknown means.
func (p *Placer) cellTicked(cells []string, row, rarity string) bool {
	if p.oneTick(row) {
		return len(cells) > 0
	}
	return rarity != "" && slices.Contains(cells, rarity)
}

// NeedTier is the lowest tier whose shape allows the affinity: TierNone for an empty one.
func (p *Placer) NeedTier(a *Affinity) Tier {
	if a == nil {
		return TierNone
	}
	ticked := false
	for _, v := range a.Cells {
		ticked = ticked || len(v) > 0
	}
	if !ticked {
		return TierNone
	}
	oneTickUsed := false
	var cols []string
	sameCols, wholeRows := true, true
	first := true
	for _, r := range p.c.Rows {
		v := a.Cells[r.ID]
		if r.NoRarity {
			oneTickUsed = oneTickUsed || len(v) > 0
			continue
		}
		set := normRarities(v)
		if first {
			cols, first = set, false
		} else if !slices.Equal(cols, set) {
			sameCols = false
		}
		if len(set) != 0 && len(set) != len(rarities) {
			wholeRows = false
		}
	}
	oneTickUsed = oneTickUsed || len(a.Cells[p.c.OtherRow]) > 0
	switch {
	case sameCols && !oneTickUsed:
		return TierRarity
	case wholeRows || sameCols:
		return TierType
	}
	return TierTypeRare
}

func normRarities(v []string) []string {
	var out []string
	for _, r := range rarities {
		if slices.Contains(v, r) {
			out = append(out, r)
		}
	}
	return out
}

// CheckAffinity refuses an affinity with unknown rows or rarity words, or one whose shape needs a higher tier than
// owned. The shop and the API call it; the placer simply ignores an affinity the tab's tier does not cover.
func (p *Placer) CheckAffinity(a *Affinity, owned Tier) error {
	if a == nil {
		return nil
	}
	for row, v := range a.Cells {
		if row != p.c.OtherRow && !slices.ContainsFunc(p.c.Rows, func(r Row) bool { return r.ID == row }) {
			return fmt.Errorf("affinity: unknown row %q", row)
		}
		for _, r := range v {
			if !slices.Contains(rarities, r) {
				return fmt.Errorf("affinity: unknown rarity %q in row %q", r, row)
			}
		}
	}
	if need := p.NeedTier(a); need > owned {
		return fmt.Errorf("affinity needs tier %d, tab owns %d", need, owned)
	}
	return nil
}

// claims reports whether a grid tab's affinity takes the item. Unknown quality matches no rarity cell.
func (p *Placer) claims(t Tab, it Item) bool {
	if t.Kind != KindPlain || t.Aff == nil {
		return false
	}
	if need := p.NeedTier(t.Aff); need == TierNone || need > t.AffTier {
		return false
	}
	row := p.RowOf(it)
	return p.cellTicked(t.Aff.Cells[row], row, p.RarityOf(it.Quality))
}

// GemType and GemGrade return the item's gem type and grade codes from the table, or "".
func (p *Placer) GemType(types []string) string  { return firstIn(types, p.c.Gems.Types) }
func (p *Placer) GemGrade(types []string) string { return firstIn(types, p.c.Gems.Grades) }

func firstIn(types, set []string) string {
	for _, t := range types {
		if slices.Contains(set, t) {
			return t
		}
	}
	return ""
}

// FilterDoor binds a filter to the table. A filter that is off lets everything in.
func (p *Placer) FilterDoor(f Filter) Door { return filterDoor{p: p, f: f} }

type filterDoor struct {
	p *Placer
	f Filter
}

// Admit applies the fixed rule order: Always names, Never names, unticked cells, then let in. Unknown quality passes.
func (d filterDoor) Admit(it Item) bool {
	f := d.f
	if !f.On {
		return true
	}
	name := strings.ToLower(it.Name)
	has := func(list []string) bool {
		return slices.ContainsFunc(list, func(s string) bool {
			return s != "" && strings.Contains(name, strings.ToLower(s))
		})
	}
	if has(f.Always) {
		return true
	}
	if has(f.Never) {
		return false
	}
	row := d.p.RowOf(it)
	if cells, ok := f.Grid[row]; ok {
		rarity := d.p.RarityOf(it.Quality)
		if !d.p.oneTick(row) && rarity == "" {
			return true
		}
		if !d.p.cellTicked(cells, row, rarity) {
			return false
		}
	}
	if gt := d.p.GemType(it.Types); gt != "" {
		if grades, ok := f.Gems[gt]; ok && !slices.Contains(grades, d.p.GemGrade(it.Types)) {
			return false
		}
	}
	return true
}
