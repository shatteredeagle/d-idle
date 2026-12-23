package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// Card drustartband-hero (TASK-75307): the sololeveling_druid_start table attacks with Molten Boulder for clvl 6 to
// 12 and Eruption from 13 (SoloLeveling druid.StartBuild.js, DRU 8; S, audit docs). Its profile is the own row
// fire_sl; the default druid fire row (druid_fire_guide and the Sorceress-free fire tables) keeps Firestorm first.

func TestDruidStartBand(t *testing.T) {
	raw, err := plandata.FS.ReadFile("build-sololeveling_druid_start.json")
	if err != nil {
		t.Fatal(err)
	}
	class, comb, byLevel, ok := tableBought(t, raw)
	if !ok || class != "druid" {
		t.Fatalf("table not read: %q %v", class, ok)
	}
	if comb != "fire_sl" {
		t.Fatalf("table combat = %q, want fire_sl", comb)
	}
	pr, err := LookupProfile(d2.Druid, Build(comb))
	if err != nil {
		t.Fatal(err)
	}
	for _, clvl := range []int{6, 9, 12, 13, 18, 30} {
		have := byLevel[clvl]
		got := pr.AttackNames(clvl, func(n string) bool { return have[n] })
		first := ""
		for _, n := range got {
			if have[n] {
				first = n
				break
			}
		}
		want := "Molten Boulder"
		if clvl >= 13 {
			want = "Eruption"
		}
		if first != want {
			t.Errorf("clvl %d: first attack %q, want %q (have %v)", clvl, first, want, got)
		}
	}
}

// Default row golden and the second class: the fire row keeps Firestorm first, and the own row is Druid only.
func TestDruidStartBandDefaultsUnchanged(t *testing.T) {
	all := func(string) bool { return true }
	for _, c := range []struct {
		clvl int
		want []string
	}{{6, []string{"Firestorm", "Molten Boulder", "Attack"}}, {12, []string{"Eruption", "Firestorm", "Molten Boulder", "Attack"}}} {
		got := ProfileFor(d2.Druid, "fire").AttackNames(c.clvl, all)
		if len(got) != len(c.want) {
			t.Fatalf("fire clvl %d: %v, want %v", c.clvl, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("fire clvl %d: %v, want %v", c.clvl, got, c.want)
			}
		}
	}
	if got := ProfileFor(d2.Sorceress, "lightning_nova").AttackNames(12, all); got[0] != "Nova" {
		t.Errorf("sorceress lightning_nova changed: %v", got)
	}
	if _, err := LookupProfile(d2.Sorceress, "fire_sl"); err == nil {
		t.Error("fire_sl resolved for the Sorceress")
	}
}
