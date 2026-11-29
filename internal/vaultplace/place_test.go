package vaultplace

import (
	"fmt"
	"strings"
	"testing"
)

func testPlacer(t *testing.T) *Placer {
	t.Helper()
	c, err := LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	return New(c)
}

// Two item classes (a weapon and a gem) plus the armor of the design's examples. Type chains as vault.Item.Chain
// carries them; codes S (repo pickit tables), gem type and grade codes U.
var (
	rareGloves  = Item{Code: "lgl", Types: []string{"glov", "armo"}, Name: "Leather Gloves", Quality: 6, Hash: "h-glove"}
	magicBoots  = Item{Code: "lbt", Types: []string{"boot", "armo"}, Name: "Boots", Quality: 4, Hash: "h-boot"}
	sword       = Item{Code: "ssd", Types: []string{"swor", "mele", "weap"}, Name: "Short Sword", Quality: 4, Hash: "h-ssd"}
	armor       = Item{Code: "qui", Types: []string{"tors", "armo"}, Name: "Quilted Armor", Quality: 2, Hash: "h-qui"}
	chippedSaph = Item{Code: "gcb", Types: []string{"gems", "gem0", "gem"}, Name: "Chipped Sapphire", Quality: 2, Hash: "h-gcb"}
	flawedSaph  = Item{Code: "gfb", Types: []string{"gems", "gem1", "gem"}, Name: "Flawed Sapphire", Quality: 2, Hash: "h-gfb"}
	chippedRuby = Item{Code: "gcr", Types: []string{"gemr", "gem0", "gem"}, Name: "Chipped Ruby", Quality: 2, Hash: "h-gcr"}
	elRune      = Item{Code: "r01", Types: []string{"rune"}, Name: "El Rune", Quality: 2, Hash: "h-r01"}
)

var (
	fp1x1 = Footprint{1, 1}
	fp1x3 = Footprint{1, 3}
	fp2x2 = Footprint{2, 2}
	fp2x3 = Footprint{2, 3}
)

// exampleTabs is the design's section 5.3 setup in the player's order.
func exampleTabs() []Tab {
	rares := &Affinity{V: 1, Cells: map[string][]string{}}
	for _, r := range []string{"weapons", "body", "helms", "shields", "gloves", "boots", "belts", "rings", "amulets", "charms", "jewels"} {
		rares.Cells[r] = []string{Rare}
	}
	return []Tab{
		{ID: "rares", Kind: KindPlain, Name: "Rares", Aff: rares, AffTier: TierRarity},
		{ID: "gloves", Kind: KindPlain, Name: "Gloves", Aff: &Affinity{V: 1, Cells: map[string][]string{"gloves": {Rare, Set, Unique}}}, AffTier: TierTypeRare},
		{ID: "gems", Kind: "gems", Name: "Gems"},
		{ID: "main", Kind: KindMain, Name: "Main"},
		{ID: "spare", Kind: KindPlain, Name: "Spare"},
	}
}

func exampleFilter() Filter {
	return Filter{On: true,
		Grid: map[string][]string{"boots": {Plain, Rare, Set, Unique}},
		Gems: map[string][]string{"gems": {"gem1", "gem2", "gem3", "gem4"}}}
}

// fill covers a whole 8x12 tab with 1x1 junk, leaving the listed cells free.
func fill(tab string, free ...[2]int) []Unit {
	skip := map[[2]int]bool{}
	for _, f := range free {
		skip[f] = true
	}
	var out []Unit
	for y := range 12 {
		for x := range 8 {
			if !skip[[2]int{x, y}] {
				out = append(out, Unit{ID: fmt.Sprintf("%s-%d-%d", tab, x, y), Hash: fmt.Sprintf("j%d%d", x, y), Code: "jnk",
					Types: []string{"misc"}, At: At{Tab: tab, X: x, Y: y, W: 1, H: 1}})
			}
		}
	}
	return out
}

func units(tab string, it Item, n int, at At) []Unit {
	out := make([]Unit, n)
	for i := range out {
		at.Tab = tab
		out[i] = Unit{ID: fmt.Sprintf("%s-%s-%d", tab, it.Code, i), At: at, Hash: it.Hash, Code: it.Code, Types: it.Types}
	}
	return out
}

func TestDesignExamples(t *testing.T) {
	p := testPlacer(t)
	door := p.FilterDoor(exampleFilter())
	saphCap := func() []Unit { // 20 chipped + 10 flawed: 30 sapphires, the tier 1 cap, whatever the grade
		return append(units("gems", chippedSaph, 20, At{Slot: "gcb"}), units("gems", flawedSaph, 10, At{Slot: "gfb"})...)
	}
	cases := []struct {
		name    string
		it      Item
		fp      Footprint
		occ     Layout
		door    Door
		player  bool
		want    Outcome
		wantTab string
		wantWhy string
		wantAt  *At
	}{
		{name: "1 rare gloves: first matching tab in order", it: rareGloves, fp: fp2x2, door: door, want: Place, wantTab: "rares", wantWhy: "claim rares"},
		{name: "2 rare gloves, Rares full: next match", it: rareGloves, fp: fp2x2, door: door,
			occ: Layout{"rares": fill("rares")}, want: Place, wantTab: "gloves"},
		{name: "2b both claimers full: main", it: rareGloves, fp: fp2x2, door: door,
			occ: Layout{"rares": fill("rares"), "gloves": fill("gloves")}, want: Place, wantTab: "main", wantWhy: "main"},
		{name: "2c main full too: plain overflow", it: rareGloves, fp: fp2x2, door: door,
			occ: Layout{"rares": fill("rares"), "gloves": fill("gloves"), "main": fill("main")}, want: Place, wantTab: "spare", wantWhy: "overflow spare"},
		{name: "2d everything full: nowhere", it: rareGloves, fp: fp2x2, door: door,
			occ:  Layout{"rares": fill("rares"), "gloves": fill("gloves"), "main": fill("main"), "spare": fill("spare")},
			want: Nowhere, wantWhy: "no room for a 2 by 2 item"},
		{name: "3 magic boots: filtered, ignored", it: magicBoots, fp: fp2x2, door: door, want: Ignore, wantWhy: "filter"},
		{name: "4 chipped sapphire under the cap: gem slot", it: chippedSaph, fp: fp1x1, door: door,
			want: Place, wantTab: "gems", wantAt: &At{Tab: "gems", Slot: "gcb"}},
		{name: "5 chipped sapphire at the cap, chipped unticked: ignored", it: chippedSaph, fp: fp1x1, door: door,
			occ: Layout{"gems": saphCap()}, want: Ignore},
		{name: "5b same, chipped ticked: joins the main stack", it: chippedSaph, fp: fp1x1, door: p.FilterDoor(Filter{On: true}),
			occ:  Layout{"gems": saphCap(), "main": append(fill("main", [2]int{7, 11}), units("main", chippedSaph, 3, At{X: 7, Y: 11, W: 1, H: 1})...)},
			want: Place, wantAt: &At{Tab: "main", X: 7, Y: 11, W: 1, H: 1}},
		{name: "5c the main stack holds 5: next free cell", it: chippedSaph, fp: fp1x1, door: nil,
			occ:  Layout{"gems": saphCap(), "main": units("main", chippedSaph, 5, At{X: 0, Y: 0, W: 1, H: 1})},
			want: Place, wantAt: &At{Tab: "main", X: 1, Y: 0, W: 1, H: 1}},
		{name: "5d cap counts per gem type: a ruby still fits", it: chippedRuby, fp: fp1x1, door: door,
			occ: Layout{"gems": saphCap()}, want: Place, wantAt: &At{Tab: "gems", Slot: "gcr"}},
		{name: "6 2x3 armor, 5 scattered free cells in main, spare full: nowhere", it: armor, fp: fp2x3, door: door,
			occ:  Layout{"main": fill("main", [2]int{0, 0}, [2]int{2, 0}, [2]int{4, 4}, [2]int{6, 8}, [2]int{1, 11}), "spare": fill("spare")},
			want: Nowhere, wantWhy: "no room for a 2 by 3 item"},
		{name: "7 filter off, magic boots: main", it: magicBoots, fp: fp2x2, door: p.FilterDoor(Filter{On: false, Grid: exampleFilter().Grid}),
			want: Place, wantTab: "main"},
		{name: "8 player item, everything full: shelf", it: armor, fp: fp2x3, player: true,
			occ: Layout{"rares": fill("rares"), "gloves": fill("gloves"), "main": fill("main"), "spare": fill("spare")}, want: Shelf},
		{name: "player item, main and spare full: any grid tab", it: armor, fp: fp2x3, player: true,
			occ: Layout{"main": fill("main"), "spare": fill("spare")}, want: Place, wantTab: "rares", wantWhy: "any rares"},
		{name: "weapon: no claimer, main", it: sword, fp: fp1x3, door: door, want: Place, wantAt: &At{Tab: "main", X: 0, Y: 0, W: 1, H: 3}},
		{name: "weapon after a 2x2 at the origin: reading order", it: sword, fp: fp1x3, door: door,
			occ: Layout{"main": {{ID: "a", Hash: "x", At: At{Tab: "main", W: 2, H: 2}}}}, want: Place, wantAt: &At{Tab: "main", X: 2, Y: 0, W: 1, H: 3}},
		{name: "never name wins over the grid", it: sword, fp: fp1x3, door: p.FilterDoor(Filter{On: true, Never: []string{"short"}}), want: Ignore},
		{name: "always name wins over never", it: magicBoots, fp: fp2x2,
			door: p.FilterDoor(Filter{On: true, Grid: exampleFilter().Grid, Always: []string{"boot"}, Never: []string{"boots"}}), want: Place, wantTab: "main"},
		{name: "unknown quality passes the filter", it: Item{Code: "lbt", Types: magicBoots.Types, Name: "Boots", Hash: "u"}, fp: fp2x2,
			door: p.FilterDoor(Filter{On: true, Grid: map[string][]string{"boots": {}}}), want: Place, wantTab: "main"},
		{name: "rune without a rune tab: main, stacks", it: elRune, fp: fp1x1, door: door,
			occ: Layout{"main": units("main", elRune, 4, At{X: 3, Y: 2, W: 1, H: 1})}, want: Place, wantAt: &At{Tab: "main", X: 3, Y: 2, W: 1, H: 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			occ := c.occ
			if occ == nil {
				occ = Layout{}
			}
			var d Decision
			if c.player {
				d = p.PlanPlayer(c.it, c.fp, exampleTabs(), occ)
			} else {
				d = p.Plan(c.it, c.fp, exampleTabs(), occ, c.door)
			}
			if d.Outcome != c.want {
				t.Fatalf("outcome %v (%s), want %v", d.Outcome, d.Why, c.want)
			}
			if c.wantTab != "" && d.At.Tab != c.wantTab {
				t.Errorf("tab %q, want %q (%s)", d.At.Tab, c.wantTab, d.Why)
			}
			if c.wantWhy != "" && d.Why != c.wantWhy {
				t.Errorf("why %q, want %q", d.Why, c.wantWhy)
			}
			if c.wantAt != nil && d.At != *c.wantAt {
				t.Errorf("at %+v, want %+v", d.At, *c.wantAt)
			}
		})
	}
}

func TestPlainOverflowOff(t *testing.T) {
	p := testPlacer(t)
	c := *p.Config()
	c.PlainOverflow = false
	q := New(&c)
	d := q.Plan(sword, fp1x3, exampleTabs(), Layout{"main": fill("main")}, nil)
	if d.Outcome != Nowhere {
		t.Fatalf("got %v %s, want nowhere: plain tabs take no drops when overflow is off", d.Outcome, d.Why)
	}
}

func TestAffinityTierNotOwnedDoesNotClaim(t *testing.T) {
	p := testPlacer(t)
	tabs := exampleTabs()
	tabs[0].AffTier = TierNone // Rares lost its tier: rare gloves go to Gloves
	tabs[1].AffTier = TierType // Gloves' cell shape needs tier C
	d := p.Plan(rareGloves, fp2x2, tabs, Layout{}, nil)
	if d.At.Tab != "main" {
		t.Fatalf("got %s, want main", d.At.Tab)
	}
}

func TestNeedTier(t *testing.T) {
	p := testPlacer(t)
	all := []string{Plain, Magic, Rare, Set, Unique}
	gearRows := []string{"weapons", "body", "helms", "shields", "gloves", "boots", "belts", "rings", "amulets", "charms", "jewels"}
	col := func(r ...string) map[string][]string {
		m := map[string][]string{}
		for _, row := range gearRows {
			m[row] = r
		}
		return m
	}
	cases := []struct {
		name  string
		cells map[string][]string
		want  Tier
	}{
		{"empty", map[string][]string{}, TierNone},
		{"rare column", col(Rare), TierRarity},
		{"set and unique columns", col(Set, Unique), TierRarity},
		{"gloves row", map[string][]string{"gloves": all}, TierType},
		{"gems row", map[string][]string{"gems": {Plain}}, TierType},
		{"rare column plus runes", func() map[string][]string { m := col(Rare); m["runes"] = []string{Plain}; return m }(), TierType},
		{"rare gloves", map[string][]string{"gloves": {Rare}}, TierTypeRare},
	}
	for _, c := range cases {
		if got := p.NeedTier(&Affinity{V: 1, Cells: c.cells}); got != c.want {
			t.Errorf("%s: tier %d, want %d", c.name, got, c.want)
		}
	}
	if err := p.CheckAffinity(&Affinity{Cells: map[string][]string{"gloves": {Rare}}}, TierType); err == nil {
		t.Error("tier C shape accepted on a tier B tab")
	}
	if err := p.CheckAffinity(&Affinity{Cells: map[string][]string{"wands": {Rare}}}, TierTypeRare); err == nil {
		t.Error("unknown row accepted")
	}
	if err := p.CheckAffinity(&Affinity{Cells: map[string][]string{"gloves": {"crafted"}}}, TierTypeRare); err == nil {
		t.Error("unknown rarity accepted")
	}
}

func TestCurrencyCaps(t *testing.T) {
	p := testPlacer(t)
	runeTab := Tab{ID: "runes", Kind: "runes"}
	full := Layout{"runes": units("runes", elRune, 15, At{Slot: "r01"})}
	if d := p.Plan(elRune, fp1x1, []Tab{runeTab}, full, nil); d.Outcome != Nowhere {
		t.Fatalf("rune over the tier 1 cap: %v, want nowhere (no other tab)", d.Outcome)
	}
	runeTab.CapTier = 2
	if d := p.Plan(elRune, fp1x1, []Tab{runeTab}, full, nil); d.Outcome != Place || !d.Stack {
		t.Fatalf("tier 2 cap: %+v, want place on the stack", d)
	}
	other := Item{Code: "r02", Types: []string{"rune"}, Name: "Eld Rune", Quality: 2, Hash: "h-r02"}
	runeTab.CapTier = 1
	if d := p.Plan(other, fp1x1, []Tab{runeTab}, full, nil); d.Outcome != Place || d.At.Slot != "r02" {
		t.Fatalf("runes cap per rune: %+v", d)
	}
	if got := p.Cap(Tab{Kind: "gems", CapTier: 9}); got != 120 {
		t.Errorf("tier past the table: cap %d, want the last (120)", got)
	}
	if d := p.Plan(sword, fp1x3, []Tab{{ID: "g", Kind: "gems"}}, Layout{}, nil); d.Outcome != Nowhere {
		t.Errorf("gem tab took a sword: %+v", d)
	}
}

func TestStackRules(t *testing.T) {
	p := testPlacer(t)
	tabs := []Tab{{ID: "main", Kind: KindMain}}
	// A sword never stacks, even on identical bytes.
	occ := Layout{"main": units("main", sword, 1, At{X: 0, Y: 0, W: 1, H: 3})}
	if d := p.Plan(sword, fp1x3, tabs, occ, nil); d.Stack || d.At.X == 0 {
		t.Fatalf("sword stacked: %+v", d)
	}
	// A gem does not join a cell of other content.
	occ = Layout{"main": units("main", chippedRuby, 1, At{X: 0, Y: 0, W: 1, H: 1})}
	if d := p.Plan(chippedSaph, fp1x1, tabs, occ, nil); d.Stack || d.At.X != 1 {
		t.Fatalf("gem joined a mixed cell: %+v", d)
	}
}

func TestBadFootprint(t *testing.T) {
	p := testPlacer(t)
	if d := p.Plan(sword, Footprint{}, exampleTabs(), Layout{}, nil); d.Outcome != Nowhere || !strings.Contains(d.Why, "footprint") {
		t.Errorf("drop: %+v", d)
	}
	if d := p.PlanPlayer(sword, Footprint{}, exampleTabs(), Layout{}); d.Outcome != Shelf {
		t.Errorf("player: %+v", d)
	}
}

func TestDryRunCounts(t *testing.T) {
	p := testPlacer(t)
	drops := []Drop{{Item: sword, Footprint: fp1x3}, {Item: magicBoots, Footprint: fp2x2}, {Item: chippedSaph, Footprint: fp1x1},
		{Item: chippedSaph, Footprint: fp1x1}, {Item: armor, Footprint: fp2x3, Player: true}}
	_, st := p.DryRun(drops, exampleTabs(), Layout{}, p.FilterDoor(exampleFilter()))
	if st.Placed != 4 || st.Ignored != 1 || st.Cells != 3+6 {
		t.Fatalf("stats %+v", st)
	}
}
