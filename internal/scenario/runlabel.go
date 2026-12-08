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
	GearScore     bool `json:"gear_score"`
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
	if !b.GearDecisions || !b.GearScore {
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
