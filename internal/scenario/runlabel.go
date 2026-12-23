package scenario

import (
	"encoding/json"
	"fmt"
	"strings"
)

// The display labels of a run (owner decision 2026-12-06, docs/process/run-labels.md). They are derived from fields the
// result already holds; the internal enums (EARNED, SETUP-EQUIPPED, CHEATED, the OFFICIAL label) stay as they are so old
// results and ledger lines still parse.
const (
	// RunUnverified: no runner judgment, or any write, or an unregistered seed, a dirty tree or a commit off origin/main.
	RunUnverified = "Unverified"
	// RunVerified (kit): clean, runner-judged, zero writes after start, registered seed, a declared gear tier.
	RunVerified = "Verified"
	// RunVerifiedFromGate: clean like Verified, but the setup is a declared fixed gate-state profile (SETUP-GATE: tier plus level,
	// purse, merc, quest words, waypoints, belt, all before the start). Below Verified, above Unverified; never counted as
	// strict Verified (owner decision 2026-12-08, docs/process/run-labels.md section 6).
	RunVerifiedFromGate = "Verified from gate"
	// RunEarned (play): the same clean conditions, a played hero and the bot's own scored equip decisions.
	RunEarned = "Earned"
)

// Policy knobs that decide whether the bot equips by a scored comparison.
const (
	KnobGearDecisions = "resource.gearDecisions"
	KnobGearScore     = "leveler.gearScore"
)

// RunBasis is what the runner knew about a run beyond the result's own fields: the equip policy it ran with, whether its
// seed is in a register and the state of the tree. It is nil on results written before the labels existed, and such a
// result can only be Unverified (nothing says the tree was clean or the seed registered).
type RunBasis struct {
	// GearDecisions and GearScore are the effective equip policy: the bot decides gear (resource.gearDecisions) and rates
	// items with the scored comparison of internal/gearscore (leveler.gearScore).
	GearDecisions bool `json:"gear_decisions"`
	GearScore     bool `json:"-"`
	// GearScoreMode is the leveler.gearScore value (0 default equip, 1 SoloLeveling-weights score, 2 derived score). It is
	// the record's gear_score field (an int; old records hold a bool, true reads 1). GearScore stays the on/off view the
	// label reads; the runner sets only GearScore today (follow-up outside this card's owns: set the mode from the knob).
	GearScoreMode int `json:"-"`
	// SeedRegistered: the seed is listed in a block of data/seeds (heldout.json, heldout.d); the range alone does not count.
	SeedRegistered bool `json:"seed_registered"`
	TreeClean      bool `json:"tree_clean"`
	OnMain         bool `json:"on_main"`
	// Source is "git" (the runner asked git) or "mirror" (MIRROR_FACTS.json of a mirror without .git); Note says why a
	// mirror basis is not clean (stale or edited facts, dirty or off-main dispatch).
	Source string `json:"source,omitempty"`
	Note   string `json:"note,omitempty"`
}

func (b *RunBasis) noteSuffix() string {
	if b.Note == "" {
		return ""
	}
	return ": " + b.Note
}

// KnobOn reads a tuning override as a switch: numbers other than 0 and true are on; absent returns def.
func KnobOn(k map[string]any, key string, def bool) bool {
	v, ok := k[key]
	if !ok {
		return def
	}
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	}
	return def
}

// SeedRegistered reports whether a seed is listed in the register file (bytes of data/seeds/heldout.json merged with
// heldout.d): any block's `seeds` list. The numeric range (HeldOutFrom) does NOT register a seed here (owner decision
// 2026-12-06): an unlisted four-digit seed is Unverified. Exploratory seeds that no block names are not registered
// either (seed 13 and the pre-decision seeds). Without register bytes nothing is registered. This is independent of the
// OFFICIAL axis, which keeps its own range rule (SeedRegisterOf).
func SeedRegistered(register []byte, seed int64) bool {
	var f any
	if len(register) == 0 || json.Unmarshal(register, &f) != nil {
		return false
	}
	return seedListed(f, false, float64(seed))
}

// seedListed walks the register: under any `seeds` key every number, at any depth, is a registered seed (blocks list them
// as a flat list or as named lists per class and arm). The `results` records are not registers and are skipped.
func seedListed(v any, inSeeds bool, seed float64) bool {
	switch x := v.(type) {
	case float64:
		return inSeeds && x == seed
	case []any:
		for _, e := range x {
			if seedListed(e, inSeeds, seed) {
				return true
			}
		}
	case map[string]any:
		for k, e := range x {
			if k != "results" && seedListed(e, inSeeds || k == "seeds", seed) {
				return true
			}
		}
	}
	return false
}

// RunLabelOf derives the display label of a finished result and, for Unverified, the first reason. A run is Verified or
// Earned only when every clean condition holds; the kit decides which of the two.
func RunLabelOf(r Result) (label, why string) {
	un := func(f string, a ...any) (string, string) { return RunUnverified, fmt.Sprintf(f, a...) }
	verdict := r.Status
	if r.Official != nil && r.Official.Verdict != "" {
		verdict = r.Official.Verdict
	}
	if verdict != Green && verdict != Red {
		return un("no runner judgment (status %q)", verdict)
	}
	tag := SetupTag(r.Tags)
	switch tag {
	case SetupEarned, SetupEquipped, SetupGate:
	default:
		return un("setup %q is not EARNED, SETUP-EQUIPPED or SETUP-GATE (CHEATED, IMPOSSIBLE, SETUP and unbuilt runs carry no weight)", tag)
	}
	if r.State == nil || r.State.Source == "none" {
		return un("no state was observed, so writes after start are unknown")
	}
	if r.State.WritesAfterStart != 0 {
		return un("writes after start: %d", r.State.WritesAfterStart)
	}
	b := r.Basis
	switch {
	case b == nil:
		return un("seed register and tree state not recorded")
	case !b.SeedRegistered:
		return un("seed not registered (seed %d)%s", r.Seed, b.noteSuffix())
	case !b.TreeClean || (r.Prov != nil && r.Prov.BotDirty):
		return un("dirty tree%s", b.noteSuffix())
	case !b.OnMain:
		return un("commit is not on origin/main%s", b.noteSuffix())
	}
	if tag == SetupGate {
		switch {
		case GearTierOf(r.Tags) == "" || GateProfileOf(r.Tags) == "":
			return un("SETUP-GATE without a declared gear tier and gate profile")
		case r.WornStartOK == nil || !*r.WornStartOK:
			return un("the declared kit was not confirmed worn at the run start")
		}
		return RunVerifiedFromGate, ""
	}
	if tag == SetupEquipped {
		if GearTierOf(r.Tags) == "" && r.FromSave == "" {
			return un("SETUP-EQUIPPED without a declared gear tier")
		}
		if GearTierOf(r.Tags) != "" && (r.WornStartOK == nil || !*r.WornStartOK) {
			return un("the declared kit was not confirmed worn at the run start")
		}
		return RunVerified, ""
	}
	for _, t := range r.Tags {
		if IsGearTag(t) {
			return un("a gear verb ran (%s): a declared kit is Verified, never Earned", t)
		}
	}
	if !b.GearDecisions || b.GearScoreValue() == 0 {
		return un("an earned hero needs the bot to equip by a scored comparison (%s and %s on)", KnobGearDecisions, KnobGearScore)
	}
	return RunEarned, ""
}

// OfficialAxis is the separate OFFICIAL/EXPLORATORY word of a result ("" when the row is not an official row).
func OfficialAxis(r Result) string {
	if r.Official == nil {
		return ""
	}
	return r.Official.Label
}

// DisplayLabel is the label every report prints: the run label, then the official axis when the row has one
// ("Verified, OFFICIAL").
func DisplayLabel(r Result) string {
	l, _ := RunLabelOf(r)
	if a := OfficialAxis(r); a != "" {
		return l + ", " + a
	}
	return l
}

// LabelWhy is DisplayLabel with the reason appended for an Unverified run.
func LabelWhy(r Result) string {
	l, why := RunLabelOf(r)
	d := DisplayLabel(r)
	if l == RunUnverified && why != "" {
		d += " (" + strings.TrimSpace(why) + ")"
	}
	return d
}

// GearScoreValue is the gear_score mode: GearScoreMode, or 1 when only the bool is set.
func (b *RunBasis) GearScoreValue() int {
	if b.GearScoreMode != 0 {
		return b.GearScoreMode
	}
	if b.GearScore {
		return 1
	}
	return 0
}

type runBasisAlias RunBasis

type runBasisWire struct {
	*runBasisAlias
	GearScore json.RawMessage `json:"gear_score"`
}

// MarshalJSON writes gear_score as the int 0/1/2.
func (b RunBasis) MarshalJSON() ([]byte, error) {
	a := runBasisAlias(b)
	n, _ := json.Marshal(b.GearScoreValue())
	return json.Marshal(runBasisWire{runBasisAlias: &a, GearScore: n})
}

// UnmarshalJSON reads gear_score as an int or, in old records, a bool (true is 1).
func (b *RunBasis) UnmarshalJSON(data []byte) error {
	a := runBasisAlias{}
	w := runBasisWire{runBasisAlias: &a}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*b = RunBasis(a)
	b.GearScore, b.GearScoreMode = false, 0
	if len(w.GearScore) == 0 || string(w.GearScore) == "null" {
		return nil
	}
	var n int
	var t bool
	switch {
	case json.Unmarshal(w.GearScore, &n) == nil:
	case json.Unmarshal(w.GearScore, &t) == nil:
		if t {
			n = 1
		}
	default:
		return fmt.Errorf("gear_score: want an int 0..2 or a bool, got %s", w.GearScore)
	}
	if n < 0 || n > 2 {
		return fmt.Errorf("gear_score: %d is not 0, 1 or 2", n)
	}
	b.GearScoreMode, b.GearScore = n, n > 0
	return nil
}
