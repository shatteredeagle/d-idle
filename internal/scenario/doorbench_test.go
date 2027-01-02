package scenario

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const doorVariantsFile = "../../data/doorbench/variants.json"

func doorBase(t *testing.T) Scenario {
	t.Helper()
	f, err := LoadFile("../../tools/provingground/scenarios/earnedsave.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range f.Scenarios {
		if s.ID == "arena.andariel.sorceress.from-earned-save" {
			return s
		}
	}
	t.Fatal("earned save row not found")
	return Scenario{}
}

func TestDoorVariantsFile(t *testing.T) {
	v, err := LoadDoorVariants(doorVariantsFile)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.FromSlash("../../docs/knobs.md"))
	if err != nil {
		t.Fatal(err)
	}
	for name, dv := range v.Variants {
		for k := range dv.Knobs { // lever freeze: a variant may only set a knob that exists
			if !strings.Contains(string(b), "| "+k+" |") {
				t.Errorf("variant %s: knob %s is not in docs/knobs.md", name, k)
			}
		}
	}
	for _, n := range []string{"stage-line-35", "merc-off"} {
		if v.Variants[n].Blocked == "" {
			t.Errorf("%s should be blocked until a knob or op exists", n)
		}
	}
}

// Two builds: the fire table the row plays and the Nova table; both must stay valid for the class (Validate).
func TestDoorApplyBuildTwoBuilds(t *testing.T) {
	v, err := LoadDoorVariants(doorVariantsFile)
	if err != nil {
		t.Fatal(err)
	}
	base := doorBase(t)
	for name, want := range map[string]string{"fireball": "sorceress_leveling_vitfirst", "nova": "sololeveling_sorceress_blova"} {
		s, err := v.Apply(base, name)
		if err != nil {
			t.Fatal(err)
		}
		if s.Trigger.Build != want || s.ID != base.ID+".door."+name {
			t.Errorf("%s: build %q id %q", name, s.Trigger.Build, s.ID)
		}
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if s.Pre.FromSave != base.Pre.FromSave || strings.Contains(s.Provenance, "CHEATED") {
			t.Errorf("%s: a build variant must keep the earned save and the provenance", name)
		}
	}
	if base.Trigger.Build != "sorceress_leveling_vitfirst" {
		t.Error("Apply changed the base row")
	}
}

func TestDoorApplyKnobsMergeAndDoNotAlias(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	base := doorBase(t)
	s, err := v.Apply(base, "retreat-off", "drink-early")
	if err != nil {
		t.Fatal(err)
	}
	if s.Trigger.Knobs["boss.retreat"] != float64(0) && s.Trigger.Knobs["boss.retreat"] != 0 {
		t.Errorf("boss.retreat = %v", s.Trigger.Knobs["boss.retreat"])
	}
	if s.Trigger.Knobs["leveler.gearScore"] == nil || s.Trigger.Knobs["boss.drinkPct"] == nil {
		t.Errorf("knobs not merged over the row's: %v", s.Trigger.Knobs)
	}
	if _, ok := base.Trigger.Knobs["boss.drinkPct"]; ok || base.Trigger.Knobs["boss.retreat"] != 1 && base.Trigger.Knobs["boss.retreat"] != float64(1) {
		t.Errorf("base knobs were changed: %v", base.Trigger.Knobs)
	}
	if err := s.Validate(); err != nil {
		t.Error(err)
	}
	if _, err := v.Apply(base, "retreat-on", "retreat-off"); err == nil {
		t.Error("two variants for one knob must be refused")
	}
}

// A stage write is a SETUP write. On a fresh-hero row (a second class table, not the earned save) it validates and is
// tagged CHEATED; on the from_save row Validate refuses it by name today: that is the gap named in the card.
func TestDoorApplyStage(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	base := doorBase(t)
	s, err := v.Apply(base, "potions-high", "merc-on")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Pre.Belt) != 8 || len(s.Pre.Pack) != 2 || s.Pre.Merc == nil || *s.Pre.Merc != 0 || s.Pre.MercLevel != 18 {
		t.Errorf("stage not written: %+v", s.Pre)
	}
	if !s.Pre.BenchStage {
		t.Error("a staged from_save row must set pre.bench_stage")
	}
	if err := s.Validate(); err != nil {
		t.Errorf("bench stage on a from_save row: %v", err)
	}
	if err := s.CheckProvenance(); err != nil {
		t.Error(err)
	}
	if !strings.Contains(s.Provenance, "BENCH-ONLY CHEATED") {
		t.Error("stage row must say CHEATED in its provenance")
	}
	if len(base.Pre.Belt) != 0 || base.Pre.Merc != nil {
		t.Error("Apply changed the base row")
	}
	// the same variant on a verb-built hero (no from_save) is a valid CHEATED setup
	free := base
	free.Pre.FromSave, free.Pre.Level = "", 18
	s, err = v.Apply(free, "potions-low")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Error(err)
	}
	if _, err := v.Apply(base, "potions-low", "potions-high"); err == nil {
		t.Error("two potion variants must clash")
	}
}

// The potion-ladder variants (kit-*) are CHEATED bench-only stage rows; each must apply to the Sorceress row and validate.
func TestDoorApplyKitLadder(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	base := doorBase(t)
	for _, n := range []string{"kit-hp4", "kit-hp4mp4", "kit-hp4mp4-pk4", "kit-hp4mp4-pk8", "kit-hp4mp4-pk4mp4", "kit-mid-hp3"} {
		s, err := v.Apply(base, n)
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		if len(s.Pre.Belt) == 0 || !s.Pre.BenchStage {
			t.Errorf("%s: stage not written: %+v", n, s.Pre)
		}
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", n, err)
		}
		if err := s.CheckProvenance(); err != nil {
			t.Errorf("%s: %v", n, err)
		}
		if !strings.Contains(s.Provenance, "BENCH-ONLY CHEATED") {
			t.Errorf("%s: provenance must say CHEATED", n)
		}
	}
}

func TestDoorApplyRefusesBlockedAndUnknown(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	base := doorBase(t)
	for _, n := range []string{"merc-off", "stage-line-35", "stage-line-60"} {
		if _, err := v.Apply(base, n); err == nil || !strings.Contains(err.Error(), n) || !strings.Contains(err.Error(), "blocked") {
			t.Errorf("%s: %v", n, err)
		}
	}
	if _, err := v.Apply(base, "nope"); err == nil {
		t.Error("unknown variant")
	}
	if _, err := v.Apply(base); err == nil {
		t.Error("no variant")
	}
}

// The exemption is the door bench's alone: a normal earned row with the same writes is still refused, the bench row builds
// a CHEATED setup (so its label is Unverified) for two classes, and bench_stage needs the provenance words.
func TestBenchStageExemptionIsNarrow(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	base := doorBase(t)
	s, err := v.Apply(base, "potions-high", "merc-on")
	if err != nil {
		t.Fatal(err)
	}
	plain := s
	plain.Pre.BenchStage = false
	if err := plain.Validate(); err == nil || !strings.Contains(err.Error(), "belt") || !strings.Contains(err.Error(), "merc") {
		t.Errorf("an earned row with stage writes must stay refused, got %v", err)
	}
	for _, class := range []string{"Sorceress", "Paladin"} {
		su, err := BuildSetup(s, class, 1)
		if err != nil {
			t.Fatal(err)
		}
		if tag := SetupTag(su.Tags); tag != SetupCheated {
			t.Errorf("%s: bench row tag %s, want CHEATED", class, tag)
		}
	}
	noWords := s
	noWords.Provenance = "earned snapshot"
	if err := noWords.Validate(); err == nil {
		t.Error("bench_stage without BENCH-ONLY CHEATED provenance passed")
	}
	other := s
	other.Pre.Level = 20
	if err := other.Validate(); err == nil || !strings.Contains(err.Error(), "level") {
		t.Errorf("bench_stage must not allow other writes, got %v", err)
	}
}

// The committed door bench rows (Sorceress and Paladin) with every runnable variant: the row validates, its provenance
// passes, blocked variants are refused by name, and every variant runs the registered baseline seed block.
func TestDoorVariantsOnCommittedRows(t *testing.T) {
	v, err := LoadDoorVariants(doorVariantsFile)
	if err != nil {
		t.Fatal(err)
	}
	f, err := LoadFile("../../tools/provingground/scenarios/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	seeds, err := os.ReadFile("../../data/seeds/heldout.d/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, dv := range v.Variants {
		if !strings.Contains(string(seeds), `"`+dv.SeedBlock+`"`) {
			t.Errorf("variant %s: seed block %q is not in the seed register", name, dv.SeedBlock)
		}
		for _, row := range f.Scenarios {
			row.Pre.FromSave = "doorbench-test-key"
			s, err := v.Apply(row, name)
			if !dv.AllowsClasses(row.Matrix.Classes) {
				if err == nil || !strings.Contains(err.Error(), "only for") {
					t.Errorf("%s %s: wrong-class variant not refused: %v", row.ID, name, err)
				}
				continue
			}
			if dv.Blocked != "" {
				if err == nil || !strings.Contains(err.Error(), "blocked") {
					t.Errorf("%s %s: blocked variant not refused: %v", row.ID, name, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s %s: %v", row.ID, name, err)
				continue
			}
			if err := s.Validate(); err != nil {
				t.Errorf("%s %s: %v", row.ID, name, err)
			}
			if err := s.CheckProvenance(); err != nil {
				t.Errorf("%s %s: %v", row.ID, name, err)
			}
			if dv.Stage != nil && s.ExpectLabel != "Unverified" {
				t.Errorf("%s %s: staged row label %q, want Unverified", row.ID, name, s.ExpectLabel)
			}
		}
	}
}

// The known-bad controls no-kit and half-life validate on the from_save row and build the verbs that do the damage.
func TestDoorKnownBadControls(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	for _, name := range []string{"no-kit", "half-life"} {
		s, err := v.Apply(doorBase(t), name)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		su, err := BuildSetup(s, s.Matrix.Classes[0], s.Matrix.Seeds[0])
		if err != nil {
			t.Fatal(err)
		}
		var clear bool
		for _, vb := range su.Verbs {
			clear = clear || vb.Line == "debug clearinv"
		}
		if clear != (name == "no-kit") || (su.LifePct == 50) != (name == "half-life") {
			t.Errorf("%s: clearinv %v life_pct %d", name, clear, su.LifePct)
		}
	}
}

// no-kit-nogold writes both purse and stash gold to 0 on top of the kit clear; chicken-high only sets the knob.
func TestDoorNoKitNoGold(t *testing.T) {
	v, _ := LoadDoorVariants(doorVariantsFile)
	s, err := v.Apply(doorBase(t), "no-kit-nogold")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	su, err := BuildSetup(s, s.Matrix.Classes[0], s.Matrix.Seeds[0])
	if err != nil {
		t.Fatal(err)
	}
	var purse, stash bool
	for _, vb := range su.Verbs {
		purse = purse || vb.Line == "debug stat 14 0"
		stash = stash || vb.Line == "debug stat 15 0"
	}
	if !purse || !stash {
		t.Errorf("purse %v stash %v", purse, stash)
	}
	c, err := v.Apply(doorBase(t), "chicken-high")
	if err != nil {
		t.Fatal(err)
	}
	if c.Trigger.Knobs["combat.chickenPct"] != 45.0 && c.Trigger.Knobs["combat.chickenPct"] != 45 {
		t.Errorf("knobs %v", c.Trigger.Knobs)
	}
}

// VARIANT@BLOCK is the variant unchanged with a registered seed block: the row equals the plain variant's row but for id and variant.
func TestDoorVariantAtBlock(t *testing.T) {
	v, err := LoadDoorVariants(doorVariantsFile)
	if err != nil {
		t.Fatal(err)
	}
	f, err := LoadFile("../../tools/provingground/scenarios/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	row := f.Scenarios[0]
	row.Pre.FromSave = "doorbench-test-key"
	if _, err := v.Apply(row, "noop-a@slot2"); err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Errorf("no register loaded must refuse: %v", err)
	}
	if v.SeedBlocks, err = LoadDoorSeedBlocks("../../data/seeds/heldout.d/doorbench.json"); err != nil {
		t.Fatal(err)
	}
	plain, err := v.Apply(row, "noop-a")
	if err != nil {
		t.Fatal(err)
	}
	at, err := v.Apply(row, "noop-a@slot2")
	if err != nil {
		t.Fatal(err)
	}
	if at.ID != plain.ID+"_at_slot2" || at.Variant != "noop-a@slot2" {
		t.Errorf("id %q variant %q", at.ID, at.Variant)
	}
	at.ID, at.Variant = plain.ID, plain.Variant
	a, _ := json.Marshal(at)
	b, _ := json.Marshal(plain)
	if !bytes.Equal(a, b) {
		t.Error("noop-a@slot2 differs from noop-a beyond id and variant")
	}
	for _, bad := range []string{"noop-a@slot9", "noop-a@", "noop-a@Slot2", "noop-a@x_y_z\u002e1", "nosuch@slot2"} {
		if _, err := v.Apply(row, bad); err == nil {
			t.Errorf("%s must be refused", bad)
		}
	}
	if _, err := v.Apply(row, "noop-a@slot9"); err == nil || !strings.Contains(err.Error(), `"slot9"`) {
		t.Errorf("unregistered block must be refused by name: %v", err)
	}
}

// strong-mace (card doorweapon) wears two magic Morning Stars through the Pre.Worn seeds of the bench row; Barbarian only.
func TestDoorStrongMaceItems(t *testing.T) {
	v, err := LoadDoorVariants(doorVariantsFile)
	if err != nil {
		t.Fatal(err)
	}
	f, err := LoadFile("../../tools/provingground/scenarios/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	var barb, sorc Scenario
	for _, r := range f.Scenarios {
		r.Pre.FromSave = "doorbench-test-key"
		switch r.Matrix.Classes[0] {
		case "Barbarian":
			barb = r
		case "Sorceress":
			sorc = r
		}
	}
	s, err := v.Apply(barb, "strong-mace")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Pre.Worn) != 2 || s.Pre.Worn[0] != (WornItem{Code: "mst", Slot: "rhand", Quality: 4}) || s.Pre.Worn[1] != (WornItem{Code: "mst", Slot: "lhand", Quality: 4}) {
		t.Fatalf("worn: %+v", s.Pre.Worn)
	}
	if len(barb.Pre.Worn) != 0 {
		t.Error("Apply changed the base row")
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckProvenance(); err != nil {
		t.Error(err)
	}
	su, err := BuildSetup(s, "Barbarian", 7500)
	if err != nil {
		t.Fatal(err)
	}
	var worn []Seed
	for _, sd := range su.Seeds {
		if sd.Kind == SeedWorn {
			worn = append(worn, sd)
		}
	}
	if len(worn) != 2 || worn[0].Give != "debug give mst pack q4" || worn[0].Slot != BodySlot["rhand"] || worn[1].Slot != BodySlot["lhand"] {
		t.Fatalf("seeds: %+v", worn)
	}
	for _, w := range worn {
		if !strings.Contains(w.Reason, "BENCH-ONLY CHEATED") {
			t.Errorf("ledger reason %q lacks BENCH-ONLY CHEATED", w.Reason)
		}
	}
	if tag := SetupTag(su.Tags); tag != SetupCheated {
		t.Errorf("tag %s, want CHEATED", tag)
	}
	// a second worn stage clashes; a non-Barbarian row is refused
	two := v
	two.Variants = map[string]DoorVariant{"strong-mace": v.Variants["strong-mace"], "other": {Note: "x", SeedBlock: "baseline", Stage: &DoorStage{Items: []WornItem{{Code: "hax", Slot: "rhand"}}}}}
	if _, err := two.Apply(barb, "strong-mace", "other"); err == nil || !strings.Contains(err.Error(), "items") {
		t.Errorf("two item stages must clash: %v", err)
	}
	if _, err := v.Apply(sorc, "strong-mace"); err == nil || !strings.Contains(err.Error(), "only for Barbarian") {
		t.Errorf("Sorceress row must refuse strong-mace: %v", err)
	}
	bad := []byte(`{"version":"didle.doorbench.variants/1","variants":{"baseline":{"seed_block":"baseline"},"x":{"note":"n","seed_block":"baseline","stage":{"items":[{"code":"mst","slot":"rhand"},{"code":"mst","slot":"rhand"}]}}}}`)
	path := filepath.Join(t.TempDir(), "v.json")
	if err := os.WriteFile(path, bad, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDoorVariants(path); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("duplicate slot not refused: %v", err)
	}
}

// potions-high-clean and strong-mace-clean (card doorpotclean) put clear_kit and the gives in ONE stage; the clear verbs come before every give.
func TestDoorCleanVariants(t *testing.T) {
	v, err := LoadDoorVariants(doorVariantsFile)
	if err != nil {
		t.Fatal(err)
	}
	f, err := LoadFile("../../tools/provingground/scenarios/doorbench.json")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]Scenario{}
	for _, r := range f.Scenarios {
		r.Pre.FromSave = "doorbench-test-key"
		rows[r.Matrix.Classes[0]] = r
	}
	first := func(su Setup, line string) int {
		for i, vb := range su.Verbs {
			if vb.Line == line {
				return i
			}
		}
		return -1
	}
	for _, c := range []struct{ name, class string }{{"potions-high-clean", "Barbarian"}, {"potions-high-clean", "Sorceress"}, {"strong-mace-clean", "Barbarian"}} {
		s, err := v.Apply(rows[c.class], c.name)
		if err != nil {
			t.Fatalf("%s %s: %v", c.name, c.class, err)
		}
		if !s.Pre.ClearKit || !s.Pre.BenchStage || s.ExpectLabel != "Unverified" {
			t.Errorf("%s: clear_kit/bench_stage/label %+v %s", c.name, s.Pre, s.ExpectLabel)
		}
		if err := s.Validate(); err != nil {
			t.Fatal(err)
		}
		su, err := BuildSetup(s, c.class, 7500)
		if err != nil {
			t.Fatal(err)
		}
		clr := first(su, "debug clearinv")
		if clr < 0 {
			t.Fatalf("%s: no debug clearinv in %+v", c.name, su.Verbs)
		}
		for i, vb := range su.Verbs {
			if strings.HasPrefix(vb.Line, "debug give") && i < clr {
				t.Errorf("%s: %q before clearinv", c.name, vb.Line)
			}
		}
		if c.name == "potions-high-clean" {
			if len(s.Pre.Belt) != 8 || len(s.Pre.Pack) != 2 || first(su, "debug give mp5 pack") < clr {
				t.Errorf("belt/pack: %+v %+v", s.Pre.Belt, s.Pre.Pack)
			}
		} else if len(s.Pre.Worn) != 2 {
			t.Errorf("worn: %+v", s.Pre.Worn)
		}
	}
	if _, err := v.Apply(rows["Sorceress"], "strong-mace-clean"); err == nil || !strings.Contains(err.Error(), "only for Barbarian") {
		t.Errorf("Sorceress row must refuse strong-mace-clean: %v", err)
	}
	if _, err := v.Apply(rows["Barbarian"], "no-kit", "potions-high-clean"); err == nil {
		t.Error("no-kit + potions-high-clean must still clash on clear_kit")
	}
}
