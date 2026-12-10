package vaulttabs

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// Tidy (card vaulttab, owner decision 2026-12-09): one plan that sends every live record to the tab the record-time chain
// would give it and resorts each tab, as ONE batch of moves. It changes nothing by itself (PlanTidy is a dry run); Apply is a
// single Store.Move against the version the plan was made on, so it is all or none: a stale vault moves nothing, a refused
// batch leaves every item where it was. It never sells, discards or recolours a record, and a record that cannot be placed
// stays where it is and is listed in Left. The plan depends only on the set of records (not on where they lie now), so a
// second run finds everything in place and plans no move.
//
// The tab rule is the placer's PLAYER chain (vaultplace.PlanPlayer: claimers, main, plain tabs, any grid tab, else stay) run
// on an empty layout in sort order; it is the same chain AddPlayer uses for an item the player brings in. The sort key is
// the type row of data/vault/tabs.json, rarity (unique first), item level (high first), name; ties break by code, content
// and id so the result is deterministic.

// TidyMove is one record that changes place. From is the zero At for a record on the shelf.
type TidyMove struct {
	ID   string
	Name string
	From vault.At
	To   vault.At
}

// TidyLeft is a record the plan leaves where it is, with the plain reason.
type TidyLeft struct {
	ID   string
	Name string
	Why  string
}

// TidyPlan is the dry run. Ver is the store version it was made on. Same counts the records already in place.
type TidyPlan struct {
	Ver   uint64
	Moves []TidyMove
	Same  int
	Left  []TidyLeft
}

// ByTab counts the moves per destination tab id.
func (p TidyPlan) ByTab() map[string]int {
	m := map[string]int{}
	for _, mv := range p.Moves {
		m[mv.To.Tab]++
	}
	return m
}

const tidyPasses = 8

// PlanTidy plans the tidy of every live record of the store. skip may be nil; a record it names is left in place (a hold of
// another order). Without tabs on, a placer or a size table it plans nothing and says why in Left of the plan.
func PlanTidy(p *vaultplace.Placer, size Sizer, st *vault.Store, skip func(vault.Rec) bool) TidyPlan {
	var plan TidyPlan
	if p == nil || size == nil || !st.TabsOn() {
		return plan
	}
	ver, tabs, _ := Input(st)
	plan.Ver = ver
	type cand struct {
		rec vault.Rec
		it  vaultplace.Item
		fp  vaultplace.Footprint
	}
	var cands []cand
	fixed := map[string]vault.Rec{} // left in place: an obstacle for the plan when it lies in a tab
	for _, r := range st.Dump() {
		w, h, known := size(r.Code)
		switch {
		case !r.State.Live() || (r.At != nil && r.At.Tab == vault.CubeTab):
			continue
		case r.InFlight || r.Stage != "" || r.Hold != "" || (skip != nil && skip(r)):
			fixed[r.ID] = r
			plan.Left = append(plan.Left, TidyLeft{ID: r.ID, Name: r.Name, Why: "an order is working on it"})
		case !known:
			fixed[r.ID] = r
			plan.Left = append(plan.Left, TidyLeft{ID: r.ID, Name: r.Name, Why: "its size is unknown here"})
		default:
			it := Item(r.Item)
			it.Hash = r.Hash
			cands = append(cands, cand{rec: r, it: it, fp: vaultplace.Footprint{W: w, H: h}})
		}
	}
	rows := map[string]int{}
	for i, row := range p.Config().Rows {
		rows[row.ID] = i
	}
	rank := map[string]int{vaultplace.Unique: 0, vaultplace.Set: 1, vaultplace.Rare: 2, vaultplace.Magic: 3, vaultplace.Plain: 4}
	slices.SortFunc(cands, func(a, b cand) int {
		ar, br := rows[p.RowOf(a.it)], rows[p.RowOf(b.it)]
		aq, bq := rank[p.RarityOf(a.rec.Quality)], rank[p.RarityOf(b.rec.Quality)]
		if p.RarityOf(a.rec.Quality) == "" {
			aq = len(rank)
		}
		if p.RarityOf(b.rec.Quality) == "" {
			bq = len(rank)
		}
		return cmp.Or(cmp.Compare(ar, br), cmp.Compare(aq, bq), cmp.Compare(b.rec.Ilvl, a.rec.Ilvl),
			strings.Compare(strings.ToLower(a.rec.Name), strings.ToLower(b.rec.Name)),
			strings.Compare(a.rec.Code, b.rec.Code), strings.Compare(a.rec.Hash, b.rec.Hash), strings.Compare(a.rec.ID, b.rec.ID))
	})
	unit := func(r vault.Rec) vaultplace.Unit {
		return vaultplace.Unit{ID: r.ID, At: PlaceAt(*r.At), Hash: r.Hash, Code: r.Code, Types: r.Chain}
	}
	for pass := 0; pass < tidyPasses; pass++ {
		lay := vaultplace.Layout{}
		for _, r := range fixed {
			if r.At != nil {
				lay[r.At.Tab] = append(lay[r.At.Tab], unit(r))
			}
		}
		to := map[string]vault.At{}
		var failed []vault.Rec
		var left []TidyLeft
		for _, c := range cands {
			if _, ok := fixed[c.rec.ID]; ok {
				continue
			}
			d := p.PlanPlayer(c.it, c.fp, tabs, lay)
			if d.Outcome != vaultplace.Place {
				if c.rec.At != nil {
					failed = append(failed, c.rec)
				}
				left = append(left, TidyLeft{ID: c.rec.ID, Name: c.rec.Name, Why: d.Why})
				continue
			}
			to[c.rec.ID] = StoreAt(d.At)
			lay[d.At.Tab] = append(lay[d.At.Tab], vaultplace.Unit{ID: c.rec.ID, At: d.At, Hash: c.it.Hash, Code: c.rec.Code, Types: c.rec.Chain})
		}
		if len(failed) > 0 && pass < tidyPasses-1 {
			for _, r := range failed { // it keeps its place and the plan routes around it
				fixed[r.ID] = r
				plan.Left = append(plan.Left, TidyLeft{ID: r.ID, Name: r.Name, Why: "no room to move it: it stays where it is"})
			}
			continue
		}
		if len(failed) > 0 { // never reached in practice: no safe plan
			plan.Left = append(plan.Left, TidyLeft{Why: fmt.Sprintf("%d items could not be planned together: nothing was moved", len(failed))})
			return plan
		}
		plan.Left = append(plan.Left, left...)
		for _, c := range cands {
			at, ok := to[c.rec.ID]
			switch {
			case !ok:
			case c.rec.At != nil && *c.rec.At == at:
				plan.Same++
			default:
				mv := TidyMove{ID: c.rec.ID, Name: c.rec.Name, To: at}
				if c.rec.At != nil {
					mv.From = *c.rec.At
				}
				plan.Moves = append(plan.Moves, mv)
			}
		}
		return plan
	}
	return plan
}

// Apply commits the plan as one all-or-none Store.Move against the version it was made on (vault.ErrStale: plan again).
func (p TidyPlan) Apply(st *vault.Store) error {
	if len(p.Moves) == 0 {
		return nil
	}
	mv := make([]vault.Move, len(p.Moves))
	for i, m := range p.Moves {
		mv[i] = vault.Move{ID: m.ID, At: m.To}
	}
	return st.Move(mv, p.Ver)
}
