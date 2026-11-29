package vaultplace

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

// randomSetup builds tabs in a random order (main, plain, an affinity tab, a gem tab) with small grids so that tabs
// fill up, and a random stream of weapons, armor and gems.
func randomSetup(r *rand.Rand) ([]Tab, []Drop, Filter) {
	tabs := []Tab{{ID: "main", Kind: KindMain, Cols: 2 + r.IntN(7), Rows: 2 + r.IntN(11)}}
	for i := range r.IntN(3) {
		tabs = append(tabs, Tab{ID: fmt.Sprintf("p%d", i), Kind: KindPlain, Cols: 2 + r.IntN(7), Rows: 2 + r.IntN(11)})
	}
	if r.IntN(2) == 0 {
		tabs = append(tabs, Tab{ID: "aff", Kind: KindPlain, Cols: 3, Rows: 3, AffTier: TierTypeRare,
			Aff: &Affinity{V: 1, Cells: map[string][]string{"weapons": {Magic, Rare}, "gems": {Plain}}}})
	}
	if r.IntN(2) == 0 {
		tabs = append(tabs, Tab{ID: "gemtab", Kind: "gems", CapTier: 1 + r.IntN(3)})
	}
	r.Shuffle(len(tabs), func(i, j int) { tabs[i], tabs[j] = tabs[j], tabs[i] })

	kinds := []Item{sword, rareGloves, magicBoots, armor, chippedSaph, flawedSaph, chippedRuby, elRune}
	sizes := map[string]Footprint{"ssd": fp1x3, "lgl": fp2x2, "lbt": fp2x2, "qui": fp2x3}
	var drops []Drop
	for i := range 150 + r.IntN(150) {
		it := kinds[r.IntN(len(kinds))]
		fp, ok := sizes[it.Code]
		if !ok {
			fp = fp1x1
		}
		if fp != fp1x1 { // gear has unique bytes; gems and runes repeat
			it.Hash = fmt.Sprintf("%s-%d", it.Hash, i)
			it.Quality = 1 + r.IntN(7)
		}
		drops = append(drops, Drop{Item: it, Footprint: fp, Player: r.IntN(8) == 0})
	}
	var f Filter
	if r.IntN(2) == 0 {
		f = Filter{On: true, Grid: map[string][]string{"boots": {Rare}, "weapons": {Magic, Rare, Unique}},
			Gems: map[string][]string{"gems": {"gem1"}}}
	}
	return tabs, drops, f
}

// fits is an independent brute force: can the item go into grid tab t at all?
func fits(p *Placer, t Tab, it Item, fp Footprint, units []Unit) bool {
	cols, rows := p.size(t)
	if p.stackable(it.Types) {
		for _, u := range units {
			n := 0
			mixed := false
			for _, v := range units {
				if v.At.X == u.At.X && v.At.Y == u.At.Y {
					n++
					mixed = mixed || v.Hash != it.Hash
				}
			}
			if !mixed && n < p.c.StackDepth && u.At.W == fp.W && u.At.H == fp.H {
				return true
			}
		}
	}
	for y := 0; y+fp.H <= rows; y++ {
	next:
		for x := 0; x+fp.W <= cols; x++ {
			for _, u := range units {
				if x < u.At.X+u.At.W && u.At.X < x+fp.W && y < u.At.Y+u.At.H && u.At.Y < y+fp.H {
					continue next
				}
			}
			return true
		}
	}
	return false
}

func checkLayout(t *testing.T, p *Placer, tabs []Tab, lay Layout) {
	t.Helper()
	for _, tab := range tabs {
		us := lay[tab.ID]
		if p.c.currency(tab.Kind) != nil {
			per := map[string]int{}
			for _, u := range us {
				k := p.CapKey(tab.Kind, u.Code, u.Types)
				if k == "" || u.At.Slot != u.Code {
					t.Fatalf("tab %s holds %s in slot %q", tab.ID, u.Code, u.At.Slot)
				}
				per[k]++
				if per[k] > p.Cap(tab) {
					t.Fatalf("tab %s: %d units of %s over cap %d", tab.ID, per[k], k, p.Cap(tab))
				}
			}
			continue
		}
		cols, rows := p.size(tab)
		for i, a := range us {
			if a.At.X < 0 || a.At.Y < 0 || a.At.X+a.At.W > cols || a.At.Y+a.At.H > rows || a.At.W < 1 || a.At.H < 1 {
				t.Fatalf("tab %s: %+v outside %dx%d", tab.ID, a.At, cols, rows)
			}
			depth := 1
			for j, b := range us {
				if i == j {
					continue
				}
				if a.At == b.At {
					depth++
					if a.Hash != b.Hash || !p.stackable(a.Types) {
						t.Fatalf("tab %s: mixed or unstackable stack at %+v", tab.ID, a.At)
					}
					continue
				}
				if a.At.X < b.At.X+b.At.W && b.At.X < a.At.X+a.At.W && a.At.Y < b.At.Y+b.At.H && b.At.Y < a.At.Y+a.At.H {
					t.Fatalf("tab %s: overlap %+v and %+v", tab.ID, a.At, b.At)
				}
			}
			if depth > p.c.StackDepth {
				t.Fatalf("tab %s: stack of %d at %+v", tab.ID, depth, a.At)
			}
		}
	}
}

func TestPlacerProperties(t *testing.T) {
	p := testPlacer(t)
	var total Stats
	for seed := range uint64(200) {
		r := rand.New(rand.NewPCG(seed, 7))
		tabs, drops, f := randomSetup(r)
		var door Door
		if f.On {
			door = p.FilterDoor(f)
		}
		lay := Layout{}
		var got []Decision
		for i, d := range drops {
			var dec Decision
			if d.Player {
				dec = p.PlanPlayer(d.Item, d.Footprint, tabs, lay)
			} else {
				dec = p.Plan(d.Item, d.Footprint, tabs, lay, door)
			}
			got = append(got, dec)
			switch dec.Outcome {
			case Place:
				if !slices.ContainsFunc(tabs, func(t Tab) bool { return t.ID == dec.At.Tab }) {
					t.Fatalf("seed %d: placed in unknown tab %q", seed, dec.At.Tab)
				}
				lay[dec.At.Tab] = append(lay[dec.At.Tab], Unit{ID: fmt.Sprint(i), At: dec.At, Hash: d.Item.Hash, Code: d.Item.Code, Types: d.Item.Types})
			case Ignore:
				if d.Player || door == nil || door.Admit(d.Item) {
					t.Fatalf("seed %d: item %d ignored without a filter refusal", seed, i)
				}
			case Nowhere:
				// A full tab never loses an item silently: nowhere only when no main or pool tab could take it.
				if d.Player {
					t.Fatalf("seed %d: player item %d lost", seed, i)
				}
				for _, tab := range tabs {
					pool := tab.Kind == KindMain || (tab.Kind == KindPlain && tab.Aff == nil && p.c.PlainOverflow)
					if pool && fits(p, tab, d.Item, d.Footprint, lay[tab.ID]) {
						t.Fatalf("seed %d: item %d missed although tab %s had room", seed, i, tab.ID)
					}
				}
			case Shelf:
				for _, tab := range tabs {
					if p.isGrid(tab) && fits(p, tab, d.Item, d.Footprint, lay[tab.ID]) {
						t.Fatalf("seed %d: player item %d shelved although tab %s had room", seed, i, tab.ID)
					}
				}
			}
		}
		checkLayout(t, p, tabs, lay)
		again, st := p.DryRun(drops, tabs, Layout{}, door)
		if !reflect.DeepEqual(got, again) {
			t.Fatalf("seed %d: not deterministic or DryRun differs from Plan", seed)
		}
		if st.Placed+st.Ignored+st.Nowhere+st.Shelf != len(drops) {
			t.Fatalf("seed %d: stats %+v do not account for %d drops", seed, st, len(drops))
		}
		total.Placed, total.Ignored, total.Nowhere, total.Shelf = total.Placed+st.Placed, total.Ignored+st.Ignored, total.Nowhere+st.Nowhere, total.Shelf+st.Shelf
	}
	// The generator must reach every outcome, or the properties above prove little.
	if total.Placed == 0 || total.Ignored == 0 || total.Nowhere == 0 || total.Shelf == 0 {
		t.Fatalf("outcomes not all exercised: %+v", total)
	}
	t.Logf("outcomes over all seeds: %+v", total)
}
