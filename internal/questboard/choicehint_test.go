package questboard

import (
	"testing"

	"d2lod-bot/internal/gearscore"
)

func TestGearHintTwoBuilds(t *testing.T) {
	w, err := gearscore.Default()
	if err != nil {
		t.Fatal(err)
	}
	piece := gearscore.Item{Slot: "body", Life: 40, Defense: 120, ReqLvl: 1}
	worn := gearscore.Item{Slot: "body", Life: 0, Defense: 30}
	for _, class := range []string{"Sorceress", "Paladin"} {
		h := gearscore.Hero{Class: class, Level: 20, Str: 60, Dex: 40}
		hint, err := GearHint(w, ServiceImbue, piece, h, &worn)
		if err != nil || hint == nil || hint.GearScoreDelta <= 0 || hint.Basis == "" {
			t.Fatalf("%s: %+v %v", class, hint, err)
		}
		if empty, err := GearHint(w, ServiceImbue, piece, h, nil); err != nil || empty == nil || empty.GearScoreDelta <= 0 {
			t.Fatalf("%s empty slot: %+v %v", class, empty, err)
		}
		for _, svc := range []string{ServiceSockets, ServicePersonalize} {
			if h2, err := GearHint(w, svc, piece, h, &worn); h2 != nil || err != nil {
				t.Fatalf("%s %s must carry no hint: %+v %v", class, svc, h2, err)
			}
		}
	}
	if _, err := GearHint(w, ServiceImbue, piece, gearscore.Hero{Class: "Hobbit", Level: 1}, nil); err == nil {
		t.Fatal("an unknown class must error, not fall back")
	}
}
