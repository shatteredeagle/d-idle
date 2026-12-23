package boss

import "testing"

// Card darkonecrowd (study docs/probes/amazonboss2-cause-2026-12-23.md, finding 4 and 4.1): the Amazon's lair door crowd
// is already handled by data. Kite is on (the row leaves Kite empty, so the script's kite stays, V encounters.json), the
// outer clear and hold rings run (V Script.OuterClear in act1.go, holdRings on the row), and the crowd line equals the
// row line, so it does nothing (V study 4.1). No evidence supports a better number: deaths happened with the 60/70
// lines too (runs 7, 9, 23 retreat at 57 to 68 and die, V study table), so raising the crowd line to 60 repeats a tested
// condition, and a higher value has no data (U). This test pins the Amazon crowd fields and shows that the Sorceress
// row, which has its own crowd line and kite off, is a different row that this card leaves alone.
func TestAmazonDoorCrowdFields(t *testing.T) {
	ama, ok, err := pickEncounter(NameAndariel, Hero{Class: "amazon"})
	if err != nil || !ok || ama.Class != "amazon" {
		t.Fatalf("amazon row: %+v ok=%v err=%v", ama, ok, err)
	}
	if ama.Kite == "none" {
		t.Errorf("amazon kite is off: %q (the bow class needs the script kite)", ama.Kite)
	}
	if ama.CrowdN != 5 || ama.CrowdRadius != 12 || ama.CrowdRetreatPct != 45 || ama.ClearSliceMs != 2000 || ama.MaxTopUps != 3 {
		t.Errorf("amazon crowd fields moved: %+v", ama)
	}
	if len(ama.HoldRings) != 3 {
		t.Errorf("amazon hold rings moved: %v", ama.HoldRings)
	}
	sor, ok, err := pickEncounter(NameAndariel, Hero{Class: "sorceress"})
	if err != nil || !ok || sor.Class != "sorceress" {
		t.Fatalf("sorceress row: %+v ok=%v err=%v", sor, ok, err)
	}
	if sor.Kite != "none" || sor.CrowdN != 5 || sor.CrowdRetreatPct != 45 || sor.RetreatPct != 40 {
		t.Errorf("sorceress row changed: %+v", sor)
	}
}
