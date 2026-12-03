package scenario

import (
	"strings"
	"testing"
	"time"
)

var gearClasses = []string{"Paladin", "Sorceress"}

func gearScenario(class string, mut func(*Pre)) Scenario {
	p := Pre{GearTier: class + "/T18"}
	if mut != nil {
		mut(&p)
	}
	return Scenario{ID: "x.gear", Kind: KindBehaviour, Pre: p, Matrix: Matrix{Classes: []string{class}, Seeds: []int64{1}}, Provenance: "SETUP-EQUIPPED: fixed tier"}
}

func TestGearTierTablesLoad(t *testing.T) {
	for _, c := range gearClasses {
		f, err := LoadGearTierFile(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, tier := range []string{"T10", "T18", "T24", "T30"} {
			if len(f.Tiers[tier].Items) == 0 {
				t.Errorf("%s/%s has no items", c, tier)
			}
		}
	}
	if _, err := LoadGearTierFile("Necromancer"); err == nil || !strings.Contains(err.Error(), "Necromancer") {
		t.Errorf("a class without a table must name it: %v", err)
	}
}

// Gear is ALL the run writes: SETUP-EQUIPPED, the tier recorded, seeds only, no verb.
func TestGearTierAloneIsSetupEquipped(t *testing.T) {
	for _, c := range gearClasses {
		su, err := BuildSetup(gearScenario(c, nil), c, 5)
		if err != nil {
			t.Fatal(c, err)
		}
		if SetupTag(su.Tags) != SetupEquipped || GearTierOf(su.Tags) != c+"/T18" {
			t.Errorf("%s: tags %v", c, su.Tags)
		}
		f, _ := LoadGearTierFile(c)
		if len(su.Verbs) != 0 || len(su.Seeds) != len(f.Tiers["T18"].Items) {
			t.Errorf("%s: %d verbs, %d seeds", c, len(su.Verbs), len(su.Seeds))
		}
		for _, s := range su.Seeds {
			if s.Kind != SeedWorn || !strings.Contains(s.Reason, "gear tier "+c+"/T18") {
				t.Errorf("%s: seed %+v", c, s)
			}
		}
		if err := gearScenario(c, nil).CheckProvenance(); err != nil {
			t.Error(err)
		}
	}
}

// Any other pre write keeps the run CHEATED; the tier is still recorded.
func TestGearTierWithAnotherWriteIsCheated(t *testing.T) {
	muts := map[string]func(*Pre){
		"level": func(p *Pre) { p.Level = 18 }, "gold": func(p *Pre) { p.Gold = 100 },
		"items": func(p *Pre) { p.Items = []Item{{Code: "tbk"}} }, "ether": func(p *Pre) { p.Ether = 5 },
		"field": func(p *Pre) { p.Start, p.Area = StartField, 2 }, "merc": func(p *Pre) { m := 6; p.Merc = &m },
	}
	for _, c := range gearClasses {
		for name, mut := range muts {
			su, err := BuildSetup(gearScenario(c, mut), c, 5)
			if err != nil {
				t.Fatal(c, name, err)
			}
			if SetupTag(su.Tags) != SetupCheated || GearTierOf(su.Tags) != c+"/T18" {
				t.Errorf("%s %s: tags %v", c, name, su.Tags)
			}
		}
	}
}

// The table is the only source: a worn item outside it, another class's tier and an unknown tier are refused.
func TestGearTierRefusesOutsiders(t *testing.T) {
	for _, c := range gearClasses {
		f, _ := LoadGearTierFile(c)
		in := f.Tiers["T18"].Items[0]
		ok := gearScenario(c, func(p *Pre) { p.Worn = []WornItem{{Code: in.Code, Slot: in.Slot, Quality: in.Quality}} })
		if _, err := BuildSetup(ok, c, 1); err != nil {
			t.Errorf("%s: a table item beside the tier: %v", c, err)
		}
		bad := gearScenario(c, func(p *Pre) { p.Worn = []WornItem{{Code: "xtp", Slot: "torso"}} }) // not a table item
		if _, err := BuildSetup(bad, c, 1); err == nil || !strings.Contains(err.Error(), "not in gear tier") {
			t.Errorf("%s: smuggled item accepted: %v", c, err)
		}
		other := "Sorceress"
		if c == other {
			other = "Paladin"
		}
		if _, err := BuildSetup(gearScenario(c, func(p *Pre) { p.GearTier = other + "/T18" }), c, 1); err == nil {
			t.Errorf("%s: the tier of %s accepted", c, other)
		}
		if _, err := BuildSetup(gearScenario(c, func(p *Pre) { p.GearTier = c + "/T99" }), c, 1); err == nil {
			t.Errorf("%s: unknown tier accepted", c)
		}
		if _, err := BuildSetup(gearScenario(c, func(p *Pre) { p.FromSave = "clvl-12" }), c, 1); err == nil {
			t.Errorf("%s: gear tier with from_save accepted", c)
		}
	}
}

func equippedRec(c string, writes int) Result {
	r := provRes()
	r.Run.Class = c
	r.Tags = []string{SetupEquipped, GearTierTagPrefix + c + "/T18"}
	r.State = &State{Source: "d2d-observer-reload", WritesAfterStart: writes}
	return r
}

func TestLedgerSetupEquippedNeedsZeroWrites(t *testing.T) {
	for _, c := range gearClasses {
		rec, err := NewLedgerRecord(equippedRec(c, 0), ctx0)
		if err != nil || rec.Setup != SetupEquipped || GearTierOf(rec.SetupTags) != c+"/T18" {
			t.Fatalf("%s: %+v %v", c, rec, err)
		}
		rec, err = NewLedgerRecord(equippedRec(c, 2), ctx0)
		if err != nil || rec.Setup != SetupCheated {
			t.Errorf("%s: a write after the start must demote to CHEATED: %+v %v", c, rec.Setup, err)
		}
		bad := rec
		bad.Setup = SetupEquipped
		if bad.Validate() == nil {
			t.Errorf("%s: SETUP-EQUIPPED with writes accepted", c)
		}
		noTier, _ := NewLedgerRecord(equippedRec(c, 0), ctx0)
		noTier.SetupTags = []string{SetupEquipped}
		if noTier.Validate() == nil {
			t.Errorf("%s: SETUP-EQUIPPED without a recorded tier accepted", c)
		}
	}
	// it never speaks for a release
	rec, _ := NewLedgerRecord(equippedRec("Paladin", 0), ctx0)
	if got := ReleaseView([]LedgerRecord{rec}, "abc1234"); len(got) != 0 {
		t.Errorf("release view took a SETUP-EQUIPPED run: %v", got)
	}
	if s := EquippedSentence("kills Andariel", rec.SetupTags); s != "kills Andariel wearing the fixed Paladin/T18 kit (setup-equipped)" {
		t.Error(s)
	}
}

// A save that went through a gear verb is setup-equipped provenance: it keeps SETUP-EQUIPPED and cannot found the earned chain.
func TestSetupEquippedSaveNeverJoinsEarnedChain(t *testing.T) {
	if tag, err := ProvenanceSetup(ProvSetupEquipped); err != nil || tag != SetupEquipped {
		t.Fatalf("%q %v", tag, err)
	}
	res := Result{Tags: []string{SetupEarned, "x"}}
	ApplyStaged(&res, StagedSave{Setup: SetupEquipped, Key: "k", SHA256: strings.Repeat("a", 64), Provenance: ProvSetupEquipped})
	if SetupTag(res.Tags) != SetupEquipped {
		t.Errorf("tags %v", res.Tags)
	}
	ms := mustMilestones(t)
	files := []SaveFile{{Name: "Hero.d2s", SHA256: strings.Repeat("a", 64)}}
	for _, c := range gearClasses {
		r := earnedRec(c)
		r.Setup, r.SetupTags = SetupEquipped, []string{SetupEquipped, GearTierTagPrefix + c + "/T18"}
		if _, err := NewManifest(r, ms, "clvl-12", "Hero", 12, files, "", time.Now()); err == nil {
			t.Errorf("%s: a setup-equipped hero founded an earned chain", c)
		}
		r.Setup = SetupEarned // even a mislabelled line with the gear tags is refused
		if _, err := NewManifest(r, ms, "clvl-12", "Hero", 12, files, "", time.Now()); err == nil {
			t.Errorf("%s: gear tags in an earned chain accepted", c)
		}
	}
}
