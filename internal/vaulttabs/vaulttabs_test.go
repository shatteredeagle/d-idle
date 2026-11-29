package vaulttabs

import (
	"fmt"
	"testing"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// Sizes are test fixtures standing in for the game's item table (never committed game data).
var sizes = map[string][2]int{"tst1": {2, 3}, "gst1": {1, 1}, "rng1": {1, 1}}

func sizer(code string) (int, int, bool) {
	s, ok := sizes[code]
	return s[0], s[1], ok
}

func placer(t *testing.T) *vaultplace.Placer {
	t.Helper()
	c, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	return vaultplace.New(c)
}

func openTabs(t *testing.T, hero string, on *bool) *vault.Store {
	t.Helper()
	small := []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 2, Rows: 3}, {ID: "t1", Kind: vault.KindPlain, Cols: 2, Rows: 3}}
	st, err := vault.Open(t.TempDir(), hero, vault.Options{NoSync: true, Tabs: func() bool { return *on }, StarterTabs: small, Footprint: sizer})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func armor(i int) vault.Item {
	return vault.Item{Raw: fmt.Sprintf("a1%06x", i), Code: "tst1", Name: "Test Armor", Quality: 6, Ilvl: 20, Chain: []string{"tors", "armo"}}
}

func gem() vault.Item {
	return vault.Item{Raw: "67656d", Code: "gst1", Name: "Chipped Test Gem", Quality: 2, Ilvl: 5, Chain: []string{"gems", "gem"}}
}

// The player chain (design 5.2): claimers in the player's order, the main tab, the plain tabs, any grid tab with room
// (here an affinity tab that does not claim armor), then the shelf. Two heroes, as the other vault tests.
func TestAddPlayerChainOrder(t *testing.T) {
	p := placer(t)
	for _, hero := range []string{"sorceress", "paladin"} {
		on := true
		st := openTabs(t, hero, &on)
		for _, tb := range []vault.Tab{
			{ID: "ar", Kind: vault.KindPlain, Cols: 2, Rows: 3, AffTier: 2, Aff: []byte(`{"v":1,"cells":{"body":["plain","magic","rare","set","unique"]}}`)},
			{ID: "rg", Kind: vault.KindPlain, Cols: 2, Rows: 3, AffTier: 2, Aff: []byte(`{"v":1,"cells":{"rings":["plain","magic","rare","set","unique"]}}`)},
		} {
			if err := st.SetTab(tb, "test"); err != nil {
				t.Fatal(err)
			}
		}
		if err := st.OrderTabs([]string{"rg", "main", "t1", "ar"}, 0); err != nil {
			t.Fatal(err)
		}
		want := []string{"ar", "main", "t1", "rg", WhereShelf, WhereShelf}
		for i, w := range want {
			rec, where, err := AddPlayer(p, sizer, st, armor(i))
			if err != nil {
				t.Fatalf("%s: armor %d: %v", hero, i, err)
			}
			if where != w {
				t.Fatalf("%s: armor %d went to %q, want %q", hero, i, where, w)
			}
			got, _ := st.Get(rec.ID)
			if (got.At == nil) != (w == WhereShelf) || got.At != nil && (got.At.Tab != w || got.At.W != 2 || got.At.H != 3) {
				t.Fatalf("%s: armor %d record position %+v", hero, i, got.At)
			}
		}
		if n := len(st.Unplaced()); n != 2 {
			t.Fatalf("%s: shelf holds %d, want 2", hero, n)
		}
	}
}

// A second item kind: identical gems are separate unit records that stack 5 to a cell in reading order, then go on to
// the next cell; with a gem tab they go to its slot first (a claimer).
func TestAddPlayerGemsStackAndCurrencyClaims(t *testing.T) {
	p := placer(t)
	on := true
	st := openTabs(t, "sorceress", &on)
	for i := 0; i < 7; i++ {
		rec, where, err := AddPlayer(p, sizer, st, gem())
		if err != nil || where != vault.MainTab {
			t.Fatalf("gem %d: %q %v", i, where, err)
		}
		r, _ := st.Get(rec.ID)
		wantX := 0
		if i >= vault.StackDepth {
			wantX = 1
		}
		if r.At.X != wantX || r.At.Y != 0 {
			t.Fatalf("gem %d at %+v", i, r.At)
		}
	}
	if err := st.SetTab(vault.Tab{ID: "gems", Kind: "gems", Name: "Gems"}, "test"); err != nil {
		t.Fatal(err)
	}
	if err := st.OrderTabs([]string{"main", "t1", "gems"}, 0); err != nil {
		t.Fatal(err)
	}
	rec, where, err := AddPlayer(p, sizer, st, gem())
	if err != nil || where != "gems" {
		t.Fatalf("with a gem tab: %q %v", where, err)
	}
	if r, _ := st.Get(rec.ID); r.At == nil || r.At.Slot != "gst1" {
		t.Fatalf("gem tab position %+v", r.At)
	}
}

// Tabs off, no placer, or an item the table does not size: exactly Store.Add (no position).
func TestAddPlayerFallsBackToAdd(t *testing.T) {
	p := placer(t)
	on := false
	st := openTabs(t, "sorceress", &on)
	rec, where, err := AddPlayer(p, sizer, st, armor(1))
	if err != nil || where != "" || rec.At != nil {
		t.Fatalf("tabs off: %q %+v %v", where, rec, err)
	}
	if _, _, err := AddPlayer(p, sizer, st, armor(1)); err == nil {
		t.Fatal("tabs off: a second identical item must stay a duplicate, as Store.Add answers")
	}
	on = true
	it := armor(2)
	it.Code = "unkn"
	if _, where, err := AddPlayer(p, sizer, st, it); err != nil || where != WhereShelf {
		t.Fatalf("unknown size: %q %v", where, err)
	}
	if _, where, err := AddPlayer(nil, sizer, st, armor(3)); err != nil || where != "" {
		t.Fatalf("no placer: %q %v", where, err)
	}
}

func TestFitOneTab(t *testing.T) {
	p := placer(t)
	on := true
	st := openTabs(t, "sorceress", &on)
	if _, _, err := AddPlayer(p, sizer, st, armor(1)); err != nil {
		t.Fatal(err)
	}
	_, tabs, lay := Input(st)
	at, ok := Fit(p, tabs[0], lay, Item(armor(2)), vaultplace.Footprint{W: 2, H: 3})
	if ok {
		t.Fatalf("a full 2x3 main tab fitted another 2x3 at %+v", at)
	}
	if at, ok = Fit(p, tabs[1], lay, Item(armor(2)), vaultplace.Footprint{W: 2, H: 3}); !ok || at.Tab != "t1" || at.X != 0 || at.Y != 0 {
		t.Fatalf("t1: %+v %v", at, ok)
	}
}
