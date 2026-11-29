package loot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// HasCube is the one cube-owned test (town.sellLowGems and the vault cube's flag): the Cube in the pack or the stash
// counts, the cube's own contents or the cursor do not, and missing tables answer false instead of panicking.
func TestHasCube(t *testing.T) {
	db := &data.DB{Items: []*data.ItemBase{{Code: "gcs"}, {Code: "box"}, nil}}
	unit := func(class int, c d2.Container) d2.Unit { return d2.Unit{Class: class, Item: &d2.Item{Where: c}} }
	for _, c := range []struct {
		name string
		inv  *d2.Inventory
		want bool
	}{
		{"none", nil, false},
		{"gem only", &d2.Inventory{Items: []d2.Unit{unit(0, d2.ContInventory)}}, false},
		{"pack", &d2.Inventory{Items: []d2.Unit{unit(1, d2.ContInventory)}}, true},
		{"stash", &d2.Inventory{Items: []d2.Unit{unit(0, d2.ContStash), unit(1, d2.ContStash)}}, true},
		{"bad class", &d2.Inventory{Items: []d2.Unit{unit(2, d2.ContStash), unit(9, d2.ContStash)}}, false},
	} {
		if got := HasCube(db, c.inv); got != c.want {
			t.Fatalf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if HasCube(nil, &d2.Inventory{}) {
		t.Fatal("no tables")
	}
}
