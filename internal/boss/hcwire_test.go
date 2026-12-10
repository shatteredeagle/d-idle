package boss

import (
	"reflect"
	"testing"
)

// Card hcwire: pickEncounter reads the winning row through ForMode when the hero is hardcore. Shipped rows carry no
// modes block, so hardcore picks exactly what softcore picks; a block changes only the hardcore pick.
func TestPickEncounterHardcore(t *testing.T) {
	heroes := []Hero{{Class: "paladin", Melee: true}, {Class: "sorceress"}}
	if _, err := Encounters(); err != nil {
		t.Fatal(err)
	}
	for _, h := range heroes {
		hc := h
		hc.Hardcore = true
		for _, b := range []string{NameAndariel, "Mephisto", "Diablo", "Baal"} {
			sc, ok1, err1 := pickEncounter(b, h)
			hr, ok2, err2 := pickEncounter(b, hc)
			if err1 != nil || err2 != nil || ok1 != ok2 || !reflect.DeepEqual(sc, hr) {
				t.Errorf("%s %s: shipped rows differ by mode: %v %v", h.Class, b, err1, err2)
			}
		}
	}
	saved := append([]Encounter(nil), encAll...)
	defer func() { encAll = saved }()
	for _, h := range heroes {
		hc := h
		hc.Hardcore = true
		base, ok, _ := pickEncounter(NameAndariel, h)
		if !ok {
			t.Fatalf("%s: no Andariel row", h.Class)
		}
		for i := range encAll {
			if encAll[i].Boss == base.Boss {
				encAll[i].Modes = &EncModes{Hardcore: &EncOverride{ChickenPct: ip(base.ChickenPct + 3), Source: "U test only, not shipped"}}
			}
		}
		sc, _, _ := pickEncounter(NameAndariel, h)
		hr, _, err := pickEncounter(NameAndariel, hc)
		if err != nil || sc.ChickenPct != base.ChickenPct || hr.ChickenPct != base.ChickenPct+3 {
			t.Errorf("%s: softcore %d hardcore %d (base %d) err %v", h.Class, sc.ChickenPct, hr.ChickenPct, base.ChickenPct, err)
		}
		encAll = append([]Encounter(nil), saved...)
	}
}
