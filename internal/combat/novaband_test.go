package combat

import (
	"slices"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// Card novaband: the sololeveling_sorceress_start table attacks with the lightning Nova from clvl 12 (SoloLeveling
// Sorceress.Start.js), Charged Bolt before; every other table is pinned by the rotations golden.

func TestNovaBandStartTable(t *testing.T) {
	raw, err := plandata.FS.ReadFile("build-sololeveling_sorceress_start.json")
	if err != nil {
		t.Fatal(err)
	}
	class, comb, byLevel, ok := tableBought(t, raw)
	if !ok || class != "sorceress" {
		t.Fatalf("table not read: %q %v", class, ok)
	}
	pr, err := LookupProfile(d2.Sorceress, Build(comb))
	if err != nil {
		t.Fatal(err)
	}
	for _, clvl := range []int{2, 11, 12, 14, 16, 18, 30} {
		have := byLevel[clvl]
		got := pr.AttackNames(clvl, func(n string) bool { return have[n] })
		first := ""
		for _, n := range got {
			if have[n] {
				first = n
				break
			}
		}
		want := "Charged Bolt"
		if clvl >= 12 {
			want = "Nova"
		}
		if first != want {
			t.Errorf("clvl %d: attacks with %q (order %v), want %q", clvl, first, got, want)
		}
	}
}

// A second build with its own Nova band is untouched, and the plain lightning profile still has none; an unknown
// class or build is an error, never the Sorceress.
func TestNovaBandOtherBuilds(t *testing.T) {
	have := func(n string) bool { return n == "Nova" || n == "Charged Bolt" }
	if got := ProfileFor(d2.Sorceress, "lightning").AttackNames(14, have); slices.Contains(got, "Nova") {
		t.Errorf("lightning profile gained a Nova band: %v", got)
	}
	if got := ProfileFor(d2.Sorceress, "nova").AttackNames(14, have); slices.Contains(got, "Nova") {
		t.Errorf("nova profile band moved below clvl 18: %v", got)
	}
	if got := ProfileFor(d2.Sorceress, "nova").AttackNames(18, have); got[0] != "Nova" {
		t.Errorf("nova profile at 18: %v", got)
	}
	if got := ProfileFor(d2.Sorceress, "lightning_nova").AttackNames(12, have); got[0] != "Nova" {
		t.Errorf("lightning_nova at 12: %v", got)
	}
	if _, err := LookupProfile(d2.Paladin, "lightning_nova"); err == nil {
		t.Error("a Paladin got a Sorceress profile")
	}
	if _, err := LookupProfile(d2.Sorceress, "no_such_build"); err == nil {
		t.Error("unknown build did not error")
	}
}
