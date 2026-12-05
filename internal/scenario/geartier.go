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

// StatMove raises the base attribute To to at least Min by moving the shortfall from the attribute From (str, dex, vit,
// ene), the per-level stat total unchanged: a tier whose body armour needs more Strength than the hero has says so as data
// (owner decision 2026-12-03). It is a ledgered SETUP stat write before the run start, none when the hero already has Min,
// and keeps the label SETUP-EQUIPPED; the tag records the need and the points actually moved.
type StatMove struct {
	From string `json:"from"`
	To   string `json:"to"`
	Min  int    `json:"min"`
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
	// Entry is the state a hero enters the boss segment in when it wears this tier (review 2026-12-04 finding 2): the level
	// the gate is set at, a capped purse, the merc and the potion count. Nil: the tier is not certified (official rows refuse it).
	Entry *GearEntry `json:"entry,omitempty"`
}

// GearEntry is GearTier.Entry. Clvl is the level the tier's gate is set at (not the level its items need: T10 items are worn
// from clvl 10, the Paladin gate is clvl 15), ClvlMargin how far above it a clone may be, GoldMax the purse the runner writes
// the clone down to (a ledgered SETUP write inside SETUP-EQUIPPED), Merc "on" or "off", Potions the gate's potion count.
type GearEntry struct {
	Clvl       int    `json:"clvl"`
	ClvlMargin int    `json:"clvl_margin"`
	GoldMax    int    `json:"gold_max"`
	Merc       string `json:"merc"`
	Potions    int    `json:"potions"`
	Source     string `json:"source,omitempty"`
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
	return parseGearTierFile(b, class)
}

// requiredGearSlots are the slots every tier fills: a tier is a whole kit (weapon in the right hand, body armour, helm,
// gloves, boots, belt), never a partial one whose missing slot would read as a bare hero. A class that cannot wear a slot
// says so in gaps and stays out of the arena until the data is complete.
var requiredGearSlots = []string{"rhand", "torso", "head", "gloves", "feet", "belt"}

func parseGearTierFile(b []byte, class string) (GearTierFile, error) {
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
		for _, slot := range requiredGearSlots {
			if !seen[slot] {
				return GearTierFile{}, fmt.Errorf("gear tiers %s/%s: no %s item (a tier needs %s)", class, name, slot, strings.Join(requiredGearSlots, ", "))
			}
		}
		for _, m := range t.Stats {
			_, okF := StatIDs[m.From]
			_, okT := StatIDs[m.To]
			if !okF || !okT || m.From == m.To || m.Min < 1 || m.Min > 200 {
				return GearTierFile{}, fmt.Errorf("gear tiers %s/%s: bad stat move %+v (from and to one of str, dex, vit, ene, different, a minimum of 1 to 200)", class, name, m)
			}
		}
		if e := t.Entry; e != nil {
			if e.Clvl < t.Clvl || e.Clvl > 99 || e.ClvlMargin < 0 || e.ClvlMargin > 5 || e.GoldMax < 0 || e.GoldMax > 100000 ||
				e.Merc != "on" && e.Merc != "off" || e.Potions < 0 || e.Potions > 16 {
				return GearTierFile{}, fmt.Errorf("gear tiers %s/%s: bad entry %+v (clvl at least the tier's, margin 0 to 5, gold_max 0 to 100000, merc on or off, potions 0 to 16)", class, name, *e)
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
		out = append(out, Seed{Kind: SeedStat, StatFrom: StatIDs[m.From], StatTo: StatIDs[m.To], Points: m.Min,
			Reason: reason(fmt.Sprintf("gear tier %s: %s at least %d, the shortfall moved from %s (stat total unchanged, within the 5 points per level budget)", label, m.To, m.Min, m.From))})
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
		what += " (setup stat: " + mv + ")"
	}
	if wornAtEndOK != nil && *wornAtEndOK {
		return fmt.Sprintf("%s wearing the fixed %s kit (setup-equipped)", what, GearTierOf(tags))
	}
	return fmt.Sprintf("%s having started in the fixed %s kit (setup-equipped; the worn set at the end was not confirmed)", what, GearTierOf(tags))
}

// StatMoveTagPrefix starts the setup tag that records a tier's stat need: gear_stat=<to>>=<min>, for example str>=12.
const StatMoveTagPrefix = "gear_stat="

// StatMoveOf returns the stat needs of the tags ("str>=12"), "" when the tier has none.
func StatMoveOf(tags []string) string {
	var out []string
	for _, t := range tags {
		if v, ok := strings.CutPrefix(t, StatMoveTagPrefix); ok {
			out = append(out, v)
		}
	}
	return strings.Join(out, ", ")
}
