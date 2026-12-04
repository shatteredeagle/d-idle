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

// KitItem is Count of the item Code given into the pack after the tier's gear.
type KitItem struct {
	Code  string `json:"code"`
	Name  string `json:"name,omitempty"`
	Count int    `json:"count"`
}

// StatMove moves Points attribute points From one attribute To another (str, dex, vit, ene), the per-level stat total
// unchanged: a tier whose body armour needs more Strength than the plan has says so as data (owner decision 2026-12-03).
// It is a ledgered SETUP stat write before the run start and keeps the label SETUP-EQUIPPED, with the move in the tag.
type StatMove struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Points int    `json:"points"`
}

// StatIDs maps the attribute names of a StatMove to the stat ids of stats.txt (str 0, ene 1, dex 2, vit 3).
var StatIDs = map[string]int{"str": 0, "ene": 1, "dex": 2, "vit": 3}

// GearTier is one tier of one class.
type GearTier struct {
	Clvl  int        `json:"clvl"`
	Items []GearItem `json:"items"`
	// Gaps are what the tier names but no verb can set (runewords, rings, merc gear): documented, never worn.
	Gaps []string `json:"gaps,omitempty"`
	// Kit is the consumables the tier is staged with after the gear (the staging clear removed the clone's own): what the
	// Andariel kit gate checks (antidotes, a portal scroll). Data, never a Go literal.
	Kit []KitItem `json:"kit,omitempty"`
	// Stats are attribute moves staged before the gear (so an item that needs the moved attribute can be worn).
	Stats []StatMove `json:"stats,omitempty"`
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
		for _, m := range t.Stats {
			_, okF := StatIDs[m.From]
			_, okT := StatIDs[m.To]
			if !okF || !okT || m.From == m.To || m.Points < 1 || m.Points > 10 {
				return GearTierFile{}, fmt.Errorf("gear tiers %s/%s: bad stat move %+v (from and to one of str, dex, vit, ene, different, 1 to 10 points)", class, name, m)
			}
		}
		for _, k := range t.Kit {
			if !itemCode.MatchString(k.Code) || k.Count < 1 || k.Count > 10 {
				return GearTierFile{}, fmt.Errorf("gear tiers %s/%s: bad kit item %+v (3-character code, count 1 to 10)", class, name, k)
			}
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
	for _, m := range t.Stats {
		out = append(out, Seed{Kind: SeedStat, StatFrom: StatIDs[m.From], StatTo: StatIDs[m.To], Points: m.Points,
			Reason: reason(fmt.Sprintf("gear tier %s: move %d attribute points from %s to %s (stat total unchanged, within the per-level budget)", label, m.Points, m.From, m.To))})
	}
	for _, it := range t.Items {
		out = append(out, Seed{Kind: SeedWorn, Code: it.Code, Slot: BodySlot[it.Slot], SlotName: it.Slot, Give: GiveLine(it.Code, it.Quality, false),
			Reason: reason(fmt.Sprintf("gear tier %s: %s in %s", label, it.Code, it.Slot))})
	}
	for _, k := range t.Kit {
		for i := 0; i < k.Count; i++ {
			out = append(out, Seed{Kind: SeedKit, Code: k.Code, Give: GiveLine(k.Code, 0, false),
				Reason: reason(fmt.Sprintf("gear tier %s: kit %s (%d of %d)", label, k.Code, i+1, k.Count))})
		}
	}
	return out
}

// IsGearTag reports whether a setup tag says the hero went through a gear verb: SETUP-EQUIPPED, the gear-tier marker or a
// gear_tier=<class>/T<n> tag, in any letter case (the earned-chain guards compare cases, which once never matched).
func IsGearTag(t string) bool {
	u := strings.ToLower(strings.TrimSpace(t))
	return u == strings.ToLower(SetupEquipped) || u == gearTierTag || u == ProvSetupEquipped || strings.HasPrefix(u, GearTierTagPrefix)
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

// CheckGearLevel refuses a tier the hero is too low for: a hero below the tier's clvl cannot wear it by the game's own
// requirements, so the label would describe a state play cannot reach (review 2026-12-03 F2). level is the hero's level at
// the moment the gear is written.
func CheckGearLevel(t GearTier, label string, level int) error {
	if level < t.Clvl {
		return fmt.Errorf("gear tier %s is for clvl %d, the hero is clvl %d: a hero below the tier's level cannot carry its tag", label, t.Clvl, level)
	}
	return nil
}

// WornRead is one worn item as the game reports it (`items` with loc=1: slot, code, quality), read by the runner at
// the run start and again at the end. Quality 0 is "not reported".
type WornRead struct {
	Slot    int    `json:"slot"`
	Code    string `json:"code"`
	Quality int    `json:"quality,omitempty"`
}

// CompareWorn lists what differs between the tier table and a worn read: every table item must be worn in its body slot
// with its code and, when the table names a quality and the read reports one, that quality. Items worn beside the table
// are not a difference (the hero keeps whatever the tier does not name). An empty answer is a match.
func (t GearTier) CompareWorn(read []WornRead) []string {
	var diffs []string
	for _, it := range t.Items {
		slot := BodySlot[it.Slot]
		var got *WornRead
		for i := range read {
			if read[i].Slot == slot {
				got = &read[i]
				break
			}
		}
		switch {
		case got == nil:
			diffs = append(diffs, fmt.Sprintf("%s: %s expected, nothing worn", it.Slot, it.Code))
		case got.Code != it.Code:
			diffs = append(diffs, fmt.Sprintf("%s: %s expected, %s worn", it.Slot, it.Code, got.Code))
		case it.Quality > 0 && got.Quality > 0 && got.Quality != it.Quality:
			diffs = append(diffs, fmt.Sprintf("%s: %s quality %d expected, %d worn", it.Slot, it.Code, it.Quality, got.Quality))
		}
	}
	return diffs
}

// EquippedSentence is the only honest wording of a SETUP-EQUIPPED result. "wearing the fixed kit" needs the worn read at
// the end of the run to match the table too; otherwise (mismatch, or not read) the run only "started in" the kit.
func EquippedSentence(what string, tags []string, wornAtEndOK *bool) string {
	if mv := StatMoveOf(tags); mv != "" {
		what += " (setup stat move " + mv + ")"
	}
	if wornAtEndOK != nil && *wornAtEndOK {
		return fmt.Sprintf("%s wearing the fixed %s kit (setup-equipped)", what, GearTierOf(tags))
	}
	return fmt.Sprintf("%s having started in the fixed %s kit (setup-equipped; the worn set at the end was not confirmed)", what, GearTierOf(tags))
}

// StatMoveTagPrefix starts the setup tag that records a tier's stat move: gear_stat=<n><from>><to>, for example 2ene>str.
const StatMoveTagPrefix = "gear_stat="

// StatMoveOf returns the readable stat moves of the tags ("2 ene to str"), "" when the tier moved none.
func StatMoveOf(tags []string) string {
	var out []string
	for _, t := range tags {
		if v, ok := strings.CutPrefix(t, StatMoveTagPrefix); ok {
			n := strings.TrimRight(v, "abcdefghijklmnopqrstuvwxyz>")
			rest := strings.TrimPrefix(v, n)
			from, to, _ := strings.Cut(rest, ">")
			out = append(out, fmt.Sprintf("%s %s to %s", n, from, to))
		}
	}
	return strings.Join(out, ", ")
}
