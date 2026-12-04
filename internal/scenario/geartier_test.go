package scenario

import (
	"strings"
	"testing"
	"time"
)

var gearClasses = []string{"Paladin", "Sorceress"}

func gearScenario(class string, mut func(*Pre)) Scenario {
	p := Pre{GearTier: class + "/T18", FromSave: "clvl-24"} // a staged hero: a fresh clvl 1 hero cannot carry any tier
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
		if len(su.Verbs) != 0 || len(su.Seeds) != len(f.Tiers["T18"].Items)+1+kitCount(f.Tiers["T18"])+len(f.Tiers["T18"].Stats) {
			t.Errorf("%s: %d verbs, %d seeds", c, len(su.Verbs), len(su.Seeds))
		}
		// the first seed empties the pack (a clone's pack is full), ledgered before the start, before any give
		if len(su.Seeds) == 0 || su.Seeds[0].Kind != SeedClear || su.Seeds[0].Give != "debug clearinv" {
			t.Fatalf("%s: first seed %+v", c, su.Seeds)
		}
		for _, s := range su.Seeds[1:] {
			if (s.Kind != SeedWorn && s.Kind != SeedKit && s.Kind != SeedStat) || !strings.Contains(s.Reason, "gear tier "+c+"/T18") {
				t.Errorf("%s: seed %+v", c, s)
			}
		}
		if su.Gear == nil || su.Gear.Label != c+"/T18" || su.FromSave != "clvl-24" {
			t.Errorf("%s: gear plan %+v from_save %q", c, su.Gear, su.FromSave)
		}
		if err := gearScenario(c, nil).CheckProvenance(); err != nil {
			t.Error(err)
		}
	}
}

// The tier is tied to the hero's level: a fresh clvl 1 hero cannot be tagged with any tier (review F2).
func TestGearTierNeedsTheHeroLevel(t *testing.T) {
	for _, c := range gearClasses {
		for _, tier := range []string{"T10", "T18", "T30"} {
			fresh := gearScenario(c, func(p *Pre) { p.FromSave, p.GearTier = "", c+"/"+tier })
			if _, err := BuildSetup(fresh, c, 1); err == nil || !strings.Contains(err.Error(), "clvl") {
				t.Errorf("%s/%s on a fresh clvl 1 hero: %v", c, tier, err)
			}
		}
		// a written level is CHEATED anyway, but the tier still has to fit it
		low := gearScenario(c, func(p *Pre) { p.FromSave, p.Level = "", 17 })
		if _, err := BuildSetup(low, c, 1); err == nil {
			t.Errorf("%s: clvl 17 with the T18 kit accepted", c)
		}
		ok := gearScenario(c, func(p *Pre) { p.FromSave, p.Level = "", 18 })
		if su, err := BuildSetup(ok, c, 1); err != nil || SetupTag(su.Tags) != SetupCheated {
			t.Errorf("%s: clvl 18 with T18: %v %v", c, su.Tags, err)
		}
		f, _ := LoadGearTierFile(c)
		tr := f.Tiers["T24"]
		if err := CheckGearLevel(tr, c+"/T24", 23); err == nil {
			t.Errorf("%s: level 23 for T24 accepted", c)
		}
		if err := CheckGearLevel(tr, c+"/T24", 24); err != nil {
			t.Error(err)
		}
	}
}

// A row that asks for a verb that can write after the start is neither SETUP-EQUIPPED nor EARNED.
func TestWriteNeedsRefuseTheLabels(t *testing.T) {
	for _, c := range gearClasses {
		for _, need := range []string{"item.equipdirect", "item.create", "vault.paygold", "vault.creditgold", "flag.item-verbs"} {
			g := gearScenario(c, func(p *Pre) {})
			g.Needs = []string{need}
			su, err := BuildSetup(g, c, 1)
			if err != nil || SetupTag(su.Tags) != SetupCheated || GearTierOf(su.Tags) != c+"/T18" {
				t.Errorf("%s %s: gear row tags %v %v", c, need, su.Tags, err)
			}
			e := Scenario{ID: "x.earned", Kind: KindBehaviour, Pre: Pre{FromSave: "clvl-24"}, Needs: []string{need},
				Matrix: Matrix{Classes: []string{c}, Seeds: []int64{1}}}
			su, err = BuildSetup(e, c, 1)
			if err != nil || SetupTag(su.Tags) == SetupEarned {
				t.Errorf("%s %s: an earned row with a write need is still EARNED: %v %v", c, need, su.Tags, err)
			}
		}
		g := gearScenario(c, nil)
		g.Needs = []string{"item.equip", "item.identify"} // the normal item verbs are not writes
		if su, _ := BuildSetup(g, c, 1); SetupTag(su.Tags) != SetupEquipped {
			t.Errorf("%s: plain item verbs demoted the run: %v", c, su.Tags)
		}
	}
}

// The worn read is compared with the table by slot and code (and the quality when both name one).
func TestCompareWorn(t *testing.T) {
	for _, c := range gearClasses {
		f, _ := LoadGearTierFile(c)
		tier := f.Tiers["T18"]
		var read []WornRead
		for _, it := range tier.Items {
			read = append(read, WornRead{Slot: BodySlot[it.Slot], Code: it.Code, Quality: it.Quality})
		}
		if d := tier.CompareWorn(read); len(d) != 0 {
			t.Fatalf("%s: a faithful read differs: %v", c, d)
		}
		if d := tier.CompareWorn(append(read, WornRead{Slot: 99, Code: "zzz"})); len(d) != 0 {
			t.Errorf("%s: an item beside the table is not a difference: %v", c, d)
		}
		if d := tier.CompareWorn(read[1:]); len(d) != 1 || !strings.Contains(d[0], "nothing worn") {
			t.Errorf("%s: a missing item: %v", c, d)
		}
		wrong := append([]WornRead(nil), read...)
		wrong[0].Code = "zzz"
		if d := tier.CompareWorn(wrong); len(d) != 1 || !strings.Contains(d[0], "zzz worn") {
			t.Errorf("%s: a wrong code: %v", c, d)
		}
		for i, it := range tier.Items {
			if it.Quality > 0 {
				wq := append([]WornRead(nil), read...)
				wq[i].Quality = it.Quality%9 + 1
				if d := tier.CompareWorn(wq); len(d) != 1 || !strings.Contains(d[0], "quality") {
					t.Errorf("%s: a wrong quality: %v", c, d)
				}
				break
			}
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
	}
}

func equippedRec(c string, writes int) Result {
	r := provRes()
	r.Run.Class = c
	r.Tags = []string{SetupEquipped, GearTierTagPrefix + c + "/T18"}
	r.State = &State{Source: "d2d-observer-reload", WritesAfterStart: writes}
	yes := true
	r.WornStartOK, r.WornEndOK = &yes, &yes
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
	if s := EquippedSentence("kills Andariel", rec.SetupTags, rec.WornEndOK); s != "kills Andariel wearing the fixed Paladin/T18 kit (setup-equipped)" {
		t.Error(s)
	}
	no := false
	for _, end := range []*bool{nil, &no} {
		if s := EquippedSentence("kills Andariel", rec.SetupTags, end); strings.Contains(s, "wearing") {
			t.Errorf("an unconfirmed worn set at the end must not say wearing: %s", s)
		}
	}
	noStart := rec
	noStart.WornStartOK = nil
	if noStart.Validate() == nil {
		t.Error("SETUP-EQUIPPED without a matching worn read at the start accepted")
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

func kitCount(t GearTier) int {
	n := 0
	for _, k := range t.Kit {
		n += k.Count
	}
	return n
}

// Every tier of both classes carries the antidotes the Andariel kit gate needs, as data (andyfix).
func TestGearTierKitHasAntidotes(t *testing.T) {
	for _, c := range gearClasses {
		f, err := LoadGearTierFile(c)
		if err != nil {
			t.Fatal(err)
		}
		for name, tier := range f.Tiers {
			n := 0
			for _, k := range tier.Kit {
				if k.Code == "yps" {
					n += k.Count
				}
			}
			if n < 2 {
				t.Errorf("%s/%s: kit has %d antidotes, the Andariel gate wants 2", c, name, n)
			}
		}
	}
}

// The Sorceress T18 tier carries the stat move and the tag; a bad move is refused.
func TestGearTierStatMove(t *testing.T) {
	tr, label, err := ResolveGearTier("Sorceress/T18", "Sorceress")
	if err != nil || len(tr.Stats) != 1 || tr.Stats[0].From != "ene" || tr.Stats[0].To != "str" || tr.Stats[0].Min != 12 {
		t.Fatalf("tier %v %v", tr.Stats, err)
	}
	seeds := tr.gearSeeds(label, func(s string) string { return s })
	if seeds[0].Kind != SeedStat || seeds[0].StatTo != 0 || seeds[0].StatFrom != 1 || seeds[0].Points != 12 {
		t.Fatalf("the stat move must come first: %+v", seeds[0])
	}
	if got := StatMoveOf([]string{"SETUP-EQUIPPED", "gear_stat=str>=12"}); got != "str>=12" {
		t.Fatalf("StatMoveOf %q", got)
	}
	s := EquippedSentence("kills Andariel", []string{"gear_tier=Sorceress/T18", "gear_stat=str>=12"}, nil)
	if !strings.Contains(s, "str>=12") {
		t.Fatal(s)
	}
}
