package vaulttabs

import (
	"fmt"
	"testing"

	"d2lod-bot/internal/vault"
)

func init() {
	sizes["jwl1"] = [2]int{1, 1}
	sizes["orb1"] = [2]int{1, 2} // a sorceress orb (weapon row)
	sizes["shd1"] = [2]int{2, 2} // a paladin shield (shield row)
}

func tidyItem(raw, code, name string, q, ilvl int, chain ...string) vault.Item {
	return vault.Item{Raw: raw, Code: code, Name: name, Quality: q, Ilvl: ilvl, Chain: chain, Identified: true}
}

// tidyVault opens a store with a roomy main tab, an overflow tab, a gems and a runes tab, and puts the items on the shelf
// (the "Old vault" state a tidy has to place).
func tidyVault(t *testing.T, hero string, items []vault.Item) (*vault.Store, map[string]string) {
	t.Helper()
	on := true
	st, err := vault.Open(t.TempDir(), hero, vault.Options{NoSync: true, Tabs: func() bool { return on }, Footprint: sizer,
		StarterTabs: []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 6, Rows: 8}, {ID: "t1", Kind: vault.KindPlain, Cols: 4, Rows: 4}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for _, tb := range []vault.Tab{{ID: "gems", Kind: "gems", Name: "Gems"}, {ID: "runes", Kind: "runes", Name: "Runes"}} {
		if err := st.SetTab(tb, "test"); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.OrderTabs([]string{"main", "t1", "gems", "runes"}, 0); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, it := range items {
		rec, err := st.Add(it)
		if err != nil {
			t.Fatal(err)
		}
		ids[it.Name] = rec.ID
	}
	return st, ids
}

func tidyItems(class string) []vault.Item {
	items := []vault.Item{
		tidyItem("01", "gst1", "Chipped Test Gem", 2, 5, "gems", "gem"),
		tidyItem("02", "gst1", "Chipped Test Gem Two", 2, 5, "gems", "gem"),
		tidyItem("03", "rng1", "El Rune", 2, 1, "rune"),
		tidyItem("04", "jwl1", "Jewel", 6, 40, "jewl"),
		tidyItem("05", "tst1", "Unique Armor", 7, 60, "tors", "armo"),
		tidyItem("06", "tst1", "Set Armor", 5, 55, "tors", "armo"),
		tidyItem("07", "tst1", "Rare Armor", 6, 50, "tors", "armo"),
		tidyItem("08", "tst1", "Plain Armor", 2, 10, "tors", "armo"),
	}
	sealed := tidyItem("09", "tst1", "Sealed Armor", 4, 30, "tors", "armo")
	sealed.Identified, sealed.Sealed = false, "stat:0:1"
	items = append(items, sealed)
	if class == "sorceress" {
		return append(items, tidyItem("0a", "orb1", "Orb", 7, 45, "orb", "weap"))
	}
	return append(items, tidyItem("0a", "shd1", "Paladin Shield", 7, 45, "shld"))
}

func TestTidyRoutesAndSorts(t *testing.T) {
	p := placer(t)
	for _, hero := range []string{"sorceress", "paladin"} {
		st, ids := tidyVault(t, hero, tidyItems(hero))
		plan := PlanTidy(p, sizer, st, nil)
		if len(plan.Moves) != len(tidyItems(hero)) || len(plan.Left) != 0 || plan.Same != 0 {
			t.Fatalf("%s: plan %d moves, %d left, %d same", hero, len(plan.Moves), len(plan.Left), plan.Same)
		}
		dest := map[string]vault.At{}
		for _, m := range plan.Moves {
			dest[m.ID] = m.To
		}
		for name, tab := range map[string]string{"Chipped Test Gem": "gems", "Chipped Test Gem Two": "gems", "El Rune": "runes", "Jewel": "main", "Unique Armor": "main"} {
			if got := dest[ids[name]].Tab; got != tab {
				t.Fatalf("%s: %s goes to %q, want %q", hero, name, got, tab)
			}
		}
		// body armor sorts unique, set, rare, magic (the sealed one), plain: reading order in the main tab
		order := []string{"Unique Armor", "Set Armor", "Rare Armor", "Sealed Armor", "Plain Armor"}
		for i := 1; i < len(order); i++ {
			a, b := dest[ids[order[i-1]]], dest[ids[order[i]]]
			if a.Y > b.Y || (a.Y == b.Y && a.X >= b.X) {
				t.Fatalf("%s: %s at %v is not before %s at %v", hero, order[i-1], a, order[i], b)
			}
		}
		// the weapon row (orb) comes before the shield row, both before body armor
		first := "Orb"
		if hero == "paladin" {
			first = "Paladin Shield"
		}
		if f, u := dest[ids[first]], dest[ids["Unique Armor"]]; first == "Orb" && !(f.Y < u.Y || f.Y == u.Y && f.X < u.X) {
			t.Fatalf("%s: orb %v after armor %v", hero, f, u)
		}
		before := len(st.Dump())
		if err := plan.Apply(st); err != nil {
			t.Fatalf("%s: apply: %v", hero, err)
		}
		if len(st.Dump()) != before || len(st.Unplaced()) != 0 {
			t.Fatalf("%s: records %d -> %d, shelf %d", hero, before, len(st.Dump()), len(st.Unplaced()))
		}
		again := PlanTidy(p, sizer, st, nil)
		if len(again.Moves) != 0 || again.Same != before {
			t.Fatalf("%s: second plan moves %d (same %d of %d): not idempotent", hero, len(again.Moves), again.Same, before)
		}
	}
}

// A scrambled vault (a rune on the overflow tab, armor out of order) is put back; a stale plan moves nothing; a record under
// an order is left where it is and named.
func TestTidyScrambledStaleAndHeld(t *testing.T) {
	p := placer(t)
	st, ids := tidyVault(t, "sorceress", tidyItems("sorceress"))
	if err := PlanTidy(p, sizer, st, nil).Apply(st); err != nil {
		t.Fatal(err)
	}
	if err := st.Move([]vault.Move{{ID: ids["El Rune"], At: vault.At{Tab: "t1", X: 0, Y: 0, W: 1, H: 1}}}, st.Version()); err != nil {
		t.Fatal(err)
	}
	plan := PlanTidy(p, sizer, st, func(r vault.Rec) bool { return r.ID == ids["Plain Armor"] })
	if len(plan.Left) != 1 || plan.Left[0].ID != ids["Plain Armor"] {
		t.Fatalf("held record not named: %+v", plan.Left)
	}
	var back bool
	for _, m := range plan.Moves {
		back = back || m.ID == ids["El Rune"] && m.To.Tab == "runes" && m.From.Tab == "t1"
		if m.ID == ids["Plain Armor"] {
			t.Fatalf("a held record was planned to move")
		}
	}
	if !back {
		t.Fatalf("the rune is not sent back: %+v", plan.Moves)
	}
	if err := st.Pin(ids["Jewel"]); err != nil { // a write after the plan makes it stale
		t.Fatal(err)
	}
	pos := func() string { r, _ := st.Get(ids["El Rune"]); return fmt.Sprint(*r.At) }
	was := pos()
	if err := plan.Apply(st); err == nil {
		t.Fatal("a stale plan was applied")
	}
	if pos() != was {
		t.Fatal("a stale plan moved something")
	}
	if err := PlanTidy(p, sizer, st, nil).Apply(st); err != nil {
		t.Fatal(err)
	}
	if r, _ := st.Get(ids["Jewel"]); !r.Pin {
		t.Fatal("tidy lost a pin")
	}
}

// No room anywhere: the item that cannot be placed stays where it is and is listed; nothing else is lost.
func TestTidyNoRoomLeavesItems(t *testing.T) {
	on := true
	st, err := vault.Open(t.TempDir(), "sorceress", vault.Options{NoSync: true, Tabs: func() bool { return on }, Footprint: sizer,
		StarterTabs: []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 2, Rows: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for i := 0; i < 2; i++ {
		if _, err := st.Add(armor(i)); err != nil {
			t.Fatal(err)
		}
	}
	plan := PlanTidy(placer(t), sizer, st, nil)
	if len(plan.Moves) != 1 || len(plan.Left) != 1 {
		t.Fatalf("moves %d left %d: %+v", len(plan.Moves), len(plan.Left), plan)
	}
	if err := plan.Apply(st); err != nil {
		t.Fatal(err)
	}
	if n := len(st.Unplaced()); n != 1 {
		t.Fatalf("shelf %d, want the one that did not fit", n)
	}
	if again := PlanTidy(placer(t), sizer, st, nil); len(again.Moves) != 0 {
		t.Fatalf("second plan moves %d", len(again.Moves))
	}
}
