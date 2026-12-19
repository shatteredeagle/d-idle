package scenario

import (
	"os"
	"path/filepath"
	"testing"
)

// The spare seeds of the Andariel recertification count as registered (the label reads keys named `seeds`).
func TestSeedListedSpareSeeds(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "data", "seeds", "heldout.d", "andyrecert.json"))
	if err != nil {
		t.Fatal(err)
	}
	var seeds []int64
	for s := int64(6120); s <= 6123; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6130); s <= 6133; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6140); s <= 6147; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6150); s <= 6155; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6160); s <= 6169; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6170); s <= 6179; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6180); s <= 6189; s++ {
		seeds = append(seeds, s)
	}
	for s := int64(6190); s <= 6209; s++ {
		seeds = append(seeds, s)
	}
	for _, s := range seeds {
		if !SeedRegistered(b, s) {
			t.Errorf("seed %d not registered", s)
		}
	}
	if SeedRegistered(b, 6124) {
		t.Error("6124 must stay unregistered")
	}
	if SeedRegistered(b, 6210) {
		t.Error("6210 must stay unregistered")
	}
}
