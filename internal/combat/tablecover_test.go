package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/leveler"
)

// tableGapNotes is why each entry of knownTableGaps (barbshouts_test.go, the generic coverage test over all seven
// classes) is still open, and which card owns the fix. Test-side data only: closing a gap is a plan table or profile
// change on its own card; then the entry leaves knownTableGaps and this map in the same commit (shrink-only).
// Reasons are S (read from the cards and docs named) or U where marked; no live run backs them.
var tableGapNotes = map[string]string{
	"necromancer/Bone Spirit": "the sololeveling_necromancer_start default table (card necroslstart) buys no Bone Spirit point by clvl 30; the bonespear profile names it only in its clvl-30 band, so the band stays inert until a table buys it; " +
		"needs card if a table should buy it (U)",
	"paladin/Holy Shield": "task-1293 skb-paladin-dead: kept on purpose, only the endgame tables learn it (Izual quest point, past clvl 30); " +
		"owner: task-1293 decision, a clvl-30 point for it needs card (U)",
	"sorceress/Charged Bolt": "inert on the default fire hero (sorceress_normal30_atk, fire profile: its table buys no point); live as the fallback and on the cold and sololeveling tables; " +
		"kept on purpose, docs/probes/sorc-table-gap-2026-12-18.md (KEEP verdict); needs card only if a table should buy it (U)",
}

// Every known gap carries a reason and an owner (a card id or "needs card"), and no note outlives its gap.
func TestKnownTableGapsAreExplained(t *testing.T) {
	listed := map[string]bool{}
	for class, names := range knownTableGaps {
		for _, n := range names {
			key := class + "/" + n
			listed[key] = true
			note, ok := tableGapNotes[key]
			if !ok {
				t.Errorf("known gap %s has no note in tableGapNotes", key)
				continue
			}
			if !strings.Contains(note, "task-") && !strings.Contains(note, "needs card") {
				t.Errorf("known gap %s note names neither an owner card nor \"needs card\": %q", key, note)
			}
		}
	}
	for key := range tableGapNotes {
		if !listed[key] {
			t.Errorf("tableGapNotes has %s but knownTableGaps does not: the gap is closed, drop the note", key)
		}
	}
}

// No Sorceress profile names a skill that none of the Sorceress tables buys, apart from the explicit known gaps
// (card sorcarmordrop: the Shiver and Chilling Armor rows were dropped, Frozen Armor stays first and alone).
func TestSorceressProfilesNameOnlyBoughtSkills(t *testing.T) {
	bought := map[string]bool{}
	for _, name := range leveler.TableNames() {
		lb, err := leveler.LoadBuild(name, "")
		if err != nil {
			t.Errorf("table %q: %v", name, err)
			continue
		}
		if lb.Class != "sorceress" {
			continue
		}
		for _, r := range lb.Rows {
			for _, s := range r.Skills {
				bought[s.Skill] = true
			}
		}
	}
	known := map[string]bool{}
	for _, n := range knownTableGaps["sorceress"] {
		known[n] = true
	}
	// Energy Shield and Thunder Storm are named by the non-default profiles and bought by no table either; outside
	// this card, listed here so the test still guards every other row (U: no card owns them yet).
	known["Energy Shield"], known["Thunder Storm"] = true, true
	for _, p := range Profiles() {
		if p.Class != "sorceress" {
			continue
		}
		for n := range profileSkillNames(&p) {
			if !bought[n] && !known[n] {
				t.Errorf("profile %s names %q, which no Sorceress table buys", p.ProfileID(), n)
			}
		}
		for _, g := range p.Buffs {
			for _, n := range g {
				if n == "Shiver Armor" || n == "Chilling Armor" {
					t.Errorf("profile %s still names %q in a buff group", p.ProfileID(), n)
				}
			}
		}
	}
}
