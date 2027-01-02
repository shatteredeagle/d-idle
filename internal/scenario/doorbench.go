package scenario

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// DoorVariantsVersion is the version string of data/doorbench/variants.json.
const DoorVariantsVersion = "didle.doorbench.variants/1"

// DoorSeedBlock is the seed block every door variant uses, so two variants of one key are same-seed pairs.
const DoorSeedBlock = "baseline"

// doorRepeatBlock is the one other block allowed: the repeat arm of the no-op trust test (noop-b) runs new seeds.
const doorRepeatBlock = "slot2"

// DoorSeedsKey is the register entry of data/seeds/heldout.d/doorbench.json that holds the door bench seed blocks.
const DoorSeedsKey = "doorbench_andariel"

// SplitDoorRef splits VARIANT@BLOCK: the variant unchanged, only its seed block replaced by the registered BLOCK. A plain
// VARIANT has block "".
func SplitDoorRef(ref string) (variant, block string, err error) {
	variant, block, at := strings.Cut(ref, "@")
	if at && (block == "" || !validID(block) || strings.ContainsAny(block, ".-")) {
		return "", "", fmt.Errorf("doorbench: %q: block name %q is not a block name", ref, block)
	}
	return variant, block, nil
}

// LoadDoorSeedBlocks reads the registered seed blocks of the door bench (block name to seeds). The register must carry
// registered_before_any_run, as the driver requires.
func LoadDoorSeedBlocks(path string) (map[string][]int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f map[string]struct {
		Registered bool             `json:"registered_before_any_run"`
		Seeds      map[string][]int `json:"seeds"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	e := f[DoorSeedsKey]
	if !e.Registered || len(e.Seeds) == 0 {
		return nil, fmt.Errorf("%s: no registered %s seeds", path, DoorSeedsKey)
	}
	return e.Seeds, nil
}

// DoorVariants is data/doorbench/variants.json: the switches of the Andariel door bench (card doorvariants), one row of
// the bench replayed with one variant applied. No variant adds a knob (lever freeze, owner 2026-12-20): a variant only
// sets scenario fields and existing knobs the runner already reads.
type DoorVariants struct {
	Version  string                 `json:"version"`
	Note     string                 `json:"note,omitempty"`
	Variants map[string]DoorVariant `json:"variants"`
	// SeedBlocks is the register of LoadDoorSeedBlocks; Apply needs it for VARIANT@BLOCK names and refuses them without it.
	SeedBlocks map[string][]int `json:"-"`
}

// DoorVariant is one switch setting.
type DoorVariant struct {
	Note string `json:"note,omitempty"`
	// Build replaces trigger.build: the plan table (its attack bands) the bot plays from the door onwards.
	Build string `json:"build,omitempty"`
	// Knobs are existing knobs set per row, merged over trigger.knobs.
	Knobs map[string]any `json:"knobs,omitempty"`
	// Stage is the hero state written at the door (potions, merc): SETUP, so the row is CHEATED and bench-only.
	Stage *DoorStage `json:"stage,omitempty"`
	// SeedBlock names the block of data/seeds/heldout.d/doorbench.json the variant runs. Every variant names "baseline" so
	// two variants of one key are same-seed pairs.
	SeedBlock string `json:"seed_block"`
	// Classes, when set, limits the variant to rows of those matrix classes (a build is one class's plan table).
	Classes []string `json:"classes,omitempty"`
	// Blocked says why no existing knob or setup op can do this variant; Apply refuses it.
	Blocked string `json:"blocked,omitempty"`
}

// DoorStage maps onto the Pre fields of the same name.
type DoorStage struct {
	Belt      []string `json:"belt,omitempty"`
	Pack      []Item   `json:"pack,omitempty"`
	Merc      *int     `json:"merc,omitempty"`
	MercLevel int      `json:"merc_level,omitempty"`
	// LifePct starts the fight at this life percentage (Pre.LifePct, `debug hit` after the verbs).
	LifePct int `json:"life_pct,omitempty"`
	// ClearKit empties belt and pack first (Pre.ClearKit); an empty Belt/Pack list means "write nothing", so this is how no-kit is said.
	ClearKit bool `json:"clear_kit,omitempty"`
	// ClearGold zeroes purse and stash gold (Pre.ClearGold) so the bot cannot restock in town.
	ClearGold bool `json:"clear_gold,omitempty"`
	// Items are worn at the door (Pre.Worn: `debug give` into the pack, then `item equip` to the slot, the path of
	// barbdualdrill.json). The quality is the give verb's, so the mods are random: bench-only, CHEATED.
	Items []WornItem `json:"items,omitempty"`
}

// LoadDoorVariants reads and checks the variants file; unknown fields are an error.
func LoadDoorVariants(path string) (DoorVariants, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return DoorVariants{}, err
	}
	var v DoorVariants
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return DoorVariants{}, fmt.Errorf("%s: %w", path, err)
	}
	if v.Version != DoorVariantsVersion {
		return DoorVariants{}, fmt.Errorf("%s: version %q, want %q", path, v.Version, DoorVariantsVersion)
	}
	if _, ok := v.Variants["baseline"]; !ok {
		return DoorVariants{}, fmt.Errorf("%s: no baseline variant", path)
	}
	for name, dv := range v.Variants {
		if !validID(name) {
			return DoorVariants{}, fmt.Errorf("%s: variant name %q", path, name)
		}
		if dv.SeedBlock != DoorSeedBlock && !(dv.SeedBlock == doorRepeatBlock && name == "noop-b") {
			return DoorVariants{}, fmt.Errorf("%s: variant %s seed_block %q, want %q (same-seed pairs)", path, name, dv.SeedBlock, DoorSeedBlock)
		}
		if dv.Blocked != "" && (dv.Build != "" || len(dv.Knobs) > 0 || dv.Stage != nil) {
			return DoorVariants{}, fmt.Errorf("%s: variant %s is blocked and also sets fields", path, name)
		}
		if dv.Stage != nil {
			seen := map[string]bool{}
			for _, w := range dv.Stage.Items {
				if err := w.Validate(); err != nil {
					return DoorVariants{}, fmt.Errorf("%s: variant %s stage.items: %w", path, name, err)
				}
				if seen[w.Slot] {
					return DoorVariants{}, fmt.Errorf("%s: variant %s stage.items: slot %s twice", path, name, w.Slot)
				}
				seen[w.Slot] = true
			}
		}
		if dv.Blocked == "" && dv.Note == "" && name != "baseline" {
			return DoorVariants{}, fmt.Errorf("%s: variant %s has no note", path, name)
		}
	}
	return v, nil
}

// AllowsClasses reports whether every given class is one the variant may run on (no Classes list: all).
func (dv DoorVariant) AllowsClasses(classes []string) bool {
	if len(dv.Classes) == 0 {
		return true
	}
	for _, c := range classes {
		ok := false
		for _, a := range dv.Classes {
			ok = ok || a == c
		}
		if !ok {
			return false
		}
	}
	return true
}

// Names lists the variant names, sorted.
func (v DoorVariants) Names() []string {
	n := make([]string, 0, len(v.Variants))
	for k := range v.Variants {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// Apply returns a copy of base with the named variants applied in order (one variant per switch group; two variants that
// set the same build, knob or stage field are an error, so a row never hides which one won). The row id gains
// ".door.<names joined by dots>". Apply does not validate: a stage write on a from_save row sets pre.bench_stage, the one earned-rule
// exemption (earned.go): the row is CHEATED and bench-only, so its label is Unverified.
func (v DoorVariants) Apply(base Scenario, names ...string) (Scenario, error) {
	if len(names) == 0 {
		return Scenario{}, fmt.Errorf("doorbench: no variant named")
	}
	s := base
	s.Trigger.Knobs = make(map[string]any, len(base.Trigger.Knobs))
	for k, x := range base.Trigger.Knobs {
		s.Trigger.Knobs[k] = x
	}
	pre := base.Pre
	setKnob := map[string]string{}
	var build, stageBy string
	var stages []string
	var ids []string
	for _, ref := range names {
		n, block, err := SplitDoorRef(ref)
		if err != nil {
			return Scenario{}, err
		}
		dv, ok := v.Variants[n]
		if !ok {
			return Scenario{}, fmt.Errorf("doorbench: unknown variant %q (have %s)", n, strings.Join(v.Names(), ", "))
		}
		if block != "" && len(v.SeedBlocks[block]) == 0 {
			return Scenario{}, fmt.Errorf("doorbench: %s: seed block %q is not registered (have %s)", ref, block, blockNames(v.SeedBlocks))
		}
		ids = append(ids, strings.Replace(ref, "@", "_at_", 1))
		if dv.Blocked != "" {
			return Scenario{}, fmt.Errorf("doorbench: variant %s is blocked: %s", n, dv.Blocked)
		}
		if !dv.AllowsClasses(base.Matrix.Classes) {
			return Scenario{}, fmt.Errorf("doorbench: variant %s is only for %s, row %s is %s", n, strings.Join(dv.Classes, ", "), base.ID, strings.Join(base.Matrix.Classes, ", "))
		}
		if dv.Build != "" {
			if build != "" && build != dv.Build {
				return Scenario{}, fmt.Errorf("doorbench: variants set two builds (%s and %s)", build, dv.Build)
			}
			build = dv.Build
			s.Trigger.Build = dv.Build
		}
		for k, x := range dv.Knobs {
			if by, dup := setKnob[k]; dup {
				return Scenario{}, fmt.Errorf("doorbench: knob %s set by both %s and %s", k, by, n)
			}
			setKnob[k] = n
			s.Trigger.Knobs[k] = x
		}
		if st := dv.Stage; st != nil {
			if err := mergeStage(&pre, st, stageBy, n); err != nil {
				return Scenario{}, err
			}
			stageBy = n
			stages = append(stages, n)
		}
	}
	s.Pre = pre
	s.ID = base.ID + ".door." + strings.Join(ids, ".")
	s.Variant = strings.Join(names, ".")
	if len(stages) > 0 {
		s.Pre.BenchStage = s.Pre.FromSave != ""
		s.ExpectLabel = "Unverified"
		s.Provenance = strings.TrimSpace(base.Provenance) + " BENCH-ONLY CHEATED: door variant " + strings.Join(stages, ", ") + " writes hero state at the door (potions, merc or worn weapons, SETUP); never evidence about play, only a comparison between variants of the same snapshot."
	}
	return s, nil
}

func mergeStage(pre *Pre, st *DoorStage, prev, name string) error {
	clash := func(field string) error {
		return fmt.Errorf("doorbench: stage field %s set by both %s and %s", field, prev, name)
	}
	if len(st.Belt) > 0 {
		if len(pre.Belt) > 0 {
			return clash("belt")
		}
		pre.Belt = append([]string(nil), st.Belt...)
	}
	if len(st.Pack) > 0 {
		if len(pre.Pack) > 0 {
			return clash("pack")
		}
		pre.Pack = append([]Item(nil), st.Pack...)
	}
	if st.LifePct > 0 {
		if pre.LifePct > 0 {
			return clash("life_pct")
		}
		pre.LifePct = st.LifePct
	}
	if st.ClearKit {
		if pre.ClearKit {
			return clash("clear_kit")
		}
		pre.ClearKit = true
	}
	if st.ClearGold {
		if pre.ClearGold {
			return clash("clear_gold")
		}
		pre.ClearGold = true
	}
	if len(st.Items) > 0 {
		if len(pre.Worn) > 0 {
			return clash("items")
		}
		pre.Worn = append([]WornItem(nil), st.Items...)
	}
	if st.Merc != nil {
		if pre.Merc != nil {
			return clash("merc")
		}
		m := *st.Merc
		pre.Merc = &m
		pre.MercLevel = st.MercLevel
	}
	return nil
}

func blockNames(m map[string][]int) string {
	n := make([]string, 0, len(m))
	for k := range m {
		n = append(n, k)
	}
	sort.Strings(n)
	return strings.Join(n, ", ")
}
