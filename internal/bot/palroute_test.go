package bot

import (
	"encoding/json"
	"reflect"
	"testing"

	"d2lod-bot/internal/plandata"
)

// PALROUTE (docs/research/paladin-pace-diagnosis-2026-12-02.md candidate 1): the Paladin's catacombs_late slice also
// farms Catacombs 1 (34) and the Cathedral (33) and its Forgotten Tower Cellars slice ends at 22. Two builds: the
// Sorceress rows of the same file keep their values and her picker keeps the progression rows.
func TestPaladinRouteDiff1(t *testing.T) {
	raw, err := plandata.FS.ReadFile("levelplan-normal.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Classes map[string]struct {
			Slices []struct {
				ID    string `json:"id"`
				Areas []int  `json:"areas"`
				Exit  int    `json:"exit"`
			} `json:"slices"`
		} `json:"classes"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	slice := func(class, id string) (areas []int, exit int) {
		for _, s := range f.Classes[class].Slices {
			if s.ID == id {
				return s.Areas, s.Exit
			}
		}
		t.Fatalf("%s has no slice %s", class, id)
		return
	}
	if a, e := slice("paladin", "catacombs_late"); !reflect.DeepEqual(a, []int{36, 35, 34, 33}) || e != 24 {
		t.Errorf("paladin catacombs_late: %v exit %d", a, e)
	}
	if a, e := slice("paladin", "forgotten_cellars"); !reflect.DeepEqual(a, []int{24, 21, 22, 23}) || e != 22 {
		t.Errorf("paladin forgotten_cellars: %v exit %d", a, e)
	}
	for _, class := range []string{"sorceress", "barbarian", "druid", "amazon", "assassin", "necromancer"} {
		if a, e := slice(class, "catacombs_late"); !reflect.DeepEqual(a, []int{36, 35}) || e != 24 {
			t.Errorf("%s catacombs_late changed: %v exit %d", class, a, e)
		}
		if a, e := slice(class, "forgotten_cellars"); !reflect.DeepEqual(a, []int{24, 21, 22, 23}) || e != 24 {
			t.Errorf("%s forgotten_cellars changed: %v exit %d", class, a, e)
		}
	}

	p, _ := LoadPlan("")
	if !reflect.DeepEqual(p.stepsFor("normal", "sorceress"), p.Steps["normal"]) {
		t.Error("the Sorceress must keep the progression rows")
	}
	// The Paladin picker reaches the new areas: with the Cellars and Catacombs 2/3 excluded at clvl 18 it takes 34 or 33.
	ex := map[int]bool{21: true, 22: true, 23: true, 24: true, 35: true, 36: true}
	s, ok := p.Pick("normal", 18, PickOptions{Acts: map[int]bool{1: true}, Exclude: ex, Class: "paladin", FullKit: true})
	if !ok || (s.Area != 33 && s.Area != 34) {
		t.Errorf("paladin clvl 18 picked %d (%v), want 33 or 34", s.Area, ok)
	}
}
