package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The recorded levels of exploratory sweep seed 204 (FIXTURE capture on a lab slot, internal/d2dworld/testdata/inference):
// the Cathedral (33) reads closed along its whole south edge toward the Inner Cloister although d2d lists the cloister as
// linked and the bot holds an unproven strip there (the far-side door class, card navfarside).
func TestAnalyzeCathedralFarSide(t *testing.T) {
	dir := filepath.Join("..", "..", "internal", "d2dworld", "testdata", "inference", "204")
	var truth map[int]Lvl
	b, err := os.ReadFile(filepath.Join(dir, "truth.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &truth); err != nil {
		t.Fatal(err)
	}
	var rec Rec
	if err := readGz(filepath.Join(dir, "L33.json.gz"), &rec); err != nil {
		t.Fatal(err)
	}
	tl := analyzeRec(&rec, truth, dir)
	if tl.FarSide != 1 || tl.PlaceMissing != 0 || tl.PlaceWrong != 0 {
		t.Fatalf("far-side %d, bot has none %d, wrong placement %d: %v", tl.FarSide, tl.PlaceMissing, tl.PlaceWrong, tl.Examples)
	}
	if tl.UnprovenStrips == 0 {
		t.Fatal("the bot held no unproven strip toward the Inner Cloister")
	}
}
