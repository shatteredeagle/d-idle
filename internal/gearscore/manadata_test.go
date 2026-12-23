package gearscore

import (
	"math"
	"strings"
	"testing"
)

func mustMana(t *testing.T) *ManaData {
	t.Helper()
	d, err := DefaultManaData()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestManaPotionTwoClasses(t *testing.T) {
	d := mustMana(t)
	for _, c := range []struct {
		class, tier string
		want        float64
	}{
		{"Sorceress", "mp3", 160}, {"sor", "mp5", 500}, // x2 class
		{"Barbarian", "mp3", 80}, {"Barbarian", "mp5", 250}, // x1 class
		{"Paladin", "mp2", 60},
	} {
		got, err := d.PotionMana(c.class, c.tier)
		if err != nil || got != c.want {
			t.Errorf("%s %s = %v, %v; want %v", c.class, c.tier, got, err, c.want)
		}
	}
	if _, f, err := d.PotionBase("mp1"); err != nil || f != 128 {
		t.Errorf("mp1 frames = %d, %v", f, err)
	}
}

func TestManaRegenRule(t *testing.T) {
	d := mustMana(t)
	// Values documented in internal/resource/manamodel.go.
	for _, c := range []struct {
		max  int
		want float64
	}{{45, 0.29}, {250, 2.05}} {
		if got := d.RegenPerSec(c.max); math.Abs(got-c.want) > 0.01 {
			t.Errorf("RegenPerSec(%d) = %v, want about %v", c.max, got, c.want)
		}
	}
	if d.RegenPerFrame256(45) != 3 || d.RegenPerFrame256(1) != 1 || d.RegenPerFrame256(0) != 0 {
		t.Error("per-frame rule")
	}
}

func TestManaErrorsNameTableAndKey(t *testing.T) {
	d := mustMana(t)
	if _, err := d.PotionMana("Bard", "mp1"); err == nil || !strings.Contains(err.Error(), `"Bard"`) || !strings.Contains(err.Error(), "classes") {
		t.Errorf("class error = %v", err)
	}
	if _, err := d.PotionMana("Druid", "mp9"); err == nil || !strings.Contains(err.Error(), `"mp9"`) || !strings.Contains(err.Error(), "potions") {
		t.Errorf("tier error = %v", err)
	}
	if _, err := ParseManaData([]byte(`{"schema":"x"}`)); err == nil {
		t.Error("bad schema accepted")
	}
	if _, err := ParseManaData([]byte(`{"schema":"gearscore-manadata/1"}`)); err == nil {
		t.Error("missing regen accepted")
	}
}

func TestManaDataTags(t *testing.T) {
	d := mustMana(t)
	ok := func(t string) bool { return t == "V" || t == "S" || t == "U" }
	if !ok(d.Regen.Tag) {
		t.Error("regen tag")
	}
	for k, p := range d.Potions {
		if !ok(p.Tag) || p.Source == "" {
			t.Errorf("potion %s tag/source", k)
		}
	}
	for _, k := range []string{"mp1", "mp2", "mp3", "mp4", "mp5"} {
		if _, ok := d.Potions[k]; !ok {
			t.Errorf("missing %s", k)
		}
	}
	if len(d.Classes) != 7 {
		t.Errorf("classes = %d", len(d.Classes))
	}
	for k, c := range d.Classes {
		if !ok(c.Tag) || c.Source == "" {
			t.Errorf("class %s tag/source", k)
		}
	}
}
