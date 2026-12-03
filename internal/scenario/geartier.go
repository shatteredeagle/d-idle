package scenario

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	geartiersdata "d2lod-bot/data/gearTiers"
)

// Fixed gear tiers (card gearsetup, ADR 0033, docs/research/fixed-loadouts-2026-12-02.md). `pre.gear_tier: "<class>/T18"`
// makes BuildSetup wear the items of data/gearTiers/<class>.json before the start and nothing else. The data is the only
// source: no item code and no class check lives in Go.

const (
	// GearTierVersion is the format of data/gearTiers/<class>.json.
	GearTierVersion = "didle.geartiers/1"
	// SetupEquipped is the ledger tag of a run whose only setup writes are the gear of a fixed tier (user decision 2026-12-02):
	// it sits between EARNED and SETUP and is reported as "kills X wearing the fixed <class>/T<n> kit (setup-equipped)",
	// never as uncheated or earned gear.
	SetupEquipped = "SETUP-EQUIPPED"
	// ProvSetupEquipped is the hero save provenance of a save that went through a gear verb: it maps to SETUP-EQUIPPED and
	// the earned chain never accepts it.
	ProvSetupEquipped = "setup-equipped"
	// GearTierTagPrefix starts the setup tag that records the tier: gear_tier=<class>/T<n>.
	GearTierTagPrefix = "gear_tier="
	gearTierTag       = "gear-tier"
)

// GearItem is one worn item of a tier. Quality 0 is the code's normal quality.
type GearItem struct {
	Slot    string `json:"slot"`
	Code    string `json:"code"`
	Name    string `json:"name,omitempty"`
	Quality int    `json:"quality,omitempty"`
}

// GearTier is one tier of one class.
type GearTier struct {
	Clvl  int        `json:"clvl"`
	Items []GearItem `json:"items"`
	// Gaps are what the tier names but no verb can set (runewords, rings, merc gear): documented, never worn.
	Gaps []string `json:"gaps,omitempty"`
}

// GearTierFile is data/gearTiers/<class>.json.
type GearTierFile struct {
	Version string              `json:"version"`
	Class   string              `json:"class"`
	Source  string              `json:"source,omitempty"`
	Note    string              `json:"note,omitempty"`
	Tiers   map[string]GearTier `json:"tiers"`
}

var itemCode = regexp.MustCompile(`^[a-z0-9]{3}$`)

// LoadGearTierFile reads and validates the table of one class. A class without a table is an error naming it.
func LoadGearTierFile(class string) (GearTierFile, error) {
	b, err := fs.ReadFile(geartiersdata.Files, strings.ToLower(class)+".json")
	if err != nil {
		return GearTierFile{}, fmt.Errorf("no gear tier table for class %q (data/gearTiers/%s.json)", class, strings.ToLower(class))
	}
	var f GearTierFile
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return GearTierFile{}, fmt.Errorf("gear tiers %s: %w", class, err)
	}
	if f.Version != GearTierVersion || !strings.EqualFold(f.Class, class) || len(f.Tiers) == 0 {
		return GearTierFile{}, fmt.Errorf("gear tiers %s: version %q class %q tiers %d", class, f.Version, f.Class, len(f.Tiers))
	}
	for name, t := range f.Tiers {
		seen := map[string]bool{}
		for _, it := range t.Items {
			if _, ok := BodySlot[it.Slot]; !ok || !itemCode.MatchString(it.Code) || it.Quality < 0 || it.Quality > 9 || seen[it.Slot] {
				return GearTierFile{}, fmt.Errorf("gear tiers %s/%s: bad item %+v (slot, 3-character code, quality, one item per slot)", class, name, it)
			}
			seen[it.Slot] = true
		}
	}
	return f, nil
}

// ResolveGearTier turns "<class>/T18" into the tier for the class the run plays. A reference to another class is an
// error: the tier never falls back silently.
func ResolveGearTier(ref, class string) (GearTier, string, error) {
	c, tier, ok := strings.Cut(ref, "/")
	if !ok || c == "" || tier == "" {
		return GearTier{}, "", fmt.Errorf("pre.gear_tier %q: want <class>/T<n>", ref)
	}
	if !strings.EqualFold(c, class) {
		return GearTier{}, "", fmt.Errorf("pre.gear_tier %q is for %s but the run plays %s", ref, c, class)
	}
	f, err := LoadGearTierFile(class)
	if err != nil {
		return GearTier{}, "", err
	}
	t, ok := f.Tiers[tier]
	if !ok {
		return GearTier{}, "", fmt.Errorf("pre.gear_tier %q: %s has no tier %q", ref, f.Class, tier)
	}
	return t, f.Class + "/" + tier, nil
}

// inTier reports whether a worn item is exactly a table item of its slot.
func (t GearTier) inTier(w WornItem) bool {
	for _, it := range t.Items {
		if it.Slot == w.Slot && it.Code == w.Code && it.Quality == w.Quality {
			return true
		}
	}
	return false
}

// gearSeeds are the worn seeds of a tier, in table order. They use the worn seed of cmd/d2scenario (give, find the unit,
// wear), so a tier never needs a verb of its own.
func (t GearTier) gearSeeds(label string, reason func(string) string) []Seed {
	var out []Seed
	for _, it := range t.Items {
		out = append(out, Seed{Kind: SeedWorn, Code: it.Code, Slot: BodySlot[it.Slot], SlotName: it.Slot, Give: GiveLine(it.Code, it.Quality, false),
			Reason: reason(fmt.Sprintf("gear tier %s: %s in %s", label, it.Code, it.Slot))})
	}
	return out
}

// GearTierOf returns the tier a ledger record's tags name ("" when none).
func GearTierOf(tags []string) string {
	for _, t := range tags {
		if v, ok := strings.CutPrefix(t, GearTierTagPrefix); ok {
			return v
		}
	}
	return ""
}

// EquippedSentence is the only honest wording of a SETUP-EQUIPPED result.
func EquippedSentence(what string, tags []string) string {
	return fmt.Sprintf("%s wearing the fixed %s kit (setup-equipped)", what, GearTierOf(tags))
}
