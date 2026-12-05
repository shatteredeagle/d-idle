package merc

import (
	"fmt"
	"strings"

	"d2lod-bot/internal/d2"
)

// The merc aura plan (TASK-1906, idea from docs/research/sololeveling-deep-read-2026-12-05.md): in Normal a cheap
// temporary merc, at the later hire difficulty the aura merc the build wants, the old merc's gear taken off first.
// It is a pure plan over data (AuraPlanData); no hire code reads it yet (wiring is a follow-up card), so the live
// hire rules in policy.go (AuraPrefs, ShouldHire, ShouldReplace) are unchanged. U: the gold floors and the Prayer
// temporary are the research's numbers, not measured here.

// PlanStep is the verdict of AuraPlan.
type PlanStep int

const (
	PlanKeep     PlanStep = iota // the merc stays (right aura, or no better one is planned here)
	PlanHireTemp                 // no merc: hire the temporary aura
	PlanHire                     // no merc at a difficulty with a wanted aura: hire it
	PlanReplace                  // swap for the wanted aura; Strip lists what to take off first
	PlanWait                     // a hire is due but gold is short
)

func (p PlanStep) String() string {
	return [...]string{"keep", "hire temp", "hire", "replace", "wait"}[max(0, min(int(p), 4))]
}

// AuraPlanData is the plan table. Wanted maps a role (caster or melee, from the class traits) to the aura per
// difficulty; a difficulty with no row has no plan and the merc is kept. Floors are gold the hero must hold.
type AuraPlanData struct {
	Temp      string // aura of the Normal stopgap
	TempGold  int
	SwapGold  int
	TempUntil Difficulty // the stopgap is hired up to and including this difficulty
	Wanted    map[string]map[Difficulty]string
}

// Plan roles.
const (
	RoleCaster = "caster"
	RoleMelee  = "melee"
)

// DefaultAuraPlan: Prayer as the Normal temporary, Holy Freeze for casters and Might for the rest at Nightmare
// (S: the research source and docs/progression/merc.md; Hell rows have neither, so no Hell row).
func DefaultAuraPlan() AuraPlanData {
	return AuraPlanData{
		Temp: "Prayer", TempGold: 10000, SwapGold: 100000, TempUntil: Normal,
		Wanted: map[string]map[Difficulty]string{
			RoleCaster: {Nightmare: "Holy Freeze"},
			RoleMelee:  {Nightmare: "Might"},
		},
	}
}

// PlanCtx is what the caller reads.
type PlanCtx struct {
	Class      string // d2 class name; unknown is an error
	Difficulty Difficulty
	Owned      bool
	Aura       string // current merc's aura, "" unknown
	Gold       int
	Gear       [NumSlots]*Item // what the merc wears (GearKnown false in the caller means do not trust it)
}

// AuraPlanResult is the plan step with its reason and, for a replace, the slots to unequip.
type AuraPlanResult struct {
	Step   PlanStep
	Want   string
	Strip  []Slot
	Reason string
}

// AuraPlan says what to do with the merc at this difficulty. Pure.
func AuraPlan(d AuraPlanData, c PlanCtx) (AuraPlanResult, error) {
	t, err := d2.TraitsByName(c.Class)
	if err != nil {
		return AuraPlanResult{}, fmt.Errorf("merc aura plan: %w", err)
	}
	role := RoleMelee
	if t.Caster {
		role = RoleCaster
	}
	want, planned := d.Wanted[role][c.Difficulty]
	if !planned {
		if c.Difficulty <= d.TempUntil && !c.Owned && d.Temp != "" {
			return d.hire(PlanHireTemp, d.Temp, d.TempGold, c), nil
		}
		return AuraPlanResult{Step: PlanKeep, Reason: "no plan row for " + c.Difficulty.String()}, nil
	}
	if c.Owned && strings.EqualFold(c.Aura, want) {
		return AuraPlanResult{Step: PlanKeep, Want: want, Reason: "has the wanted aura"}, nil
	}
	if c.Owned && c.Aura == "" {
		return AuraPlanResult{Step: PlanKeep, Want: want, Reason: "current aura unknown"}, nil // never replace blind (as ShouldReplace)
	}
	if !c.Owned {
		return d.hire(PlanHire, want, d.SwapGold, c), nil
	}
	r := d.hire(PlanReplace, want, d.SwapGold, c)
	if r.Step == PlanReplace {
		for s := Slot(0); s < NumSlots; s++ {
			if c.Gear[s] != nil {
				r.Strip = append(r.Strip, s)
			}
		}
	}
	return r, nil
}

// hire is the gold gate shared by the temporary hire, the first hire and the swap.
func (d AuraPlanData) hire(step PlanStep, aura string, floor int, c PlanCtx) AuraPlanResult {
	if c.Gold < floor {
		return AuraPlanResult{Step: PlanWait, Want: aura, Reason: fmt.Sprintf("gold %d under %d", c.Gold, floor)}
	}
	return AuraPlanResult{Step: step, Want: aura, Reason: "ok"}
}
