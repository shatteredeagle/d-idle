package leveler

import (
	"fmt"
	"strings"
)

// The gear trigger of a respec step (TASK-1905, idea from docs/research/sololeveling-deep-read-2026-12-05.md): a step may
// name items the hero must own before it fires, besides the level. Both tests are greater-or-equal, so a hero that
// passed AtClvl without the item still respecs on the visit after the item arrives, and one that owns the item early
// still waits for the level. The step ships dark with the respec driver; nothing here talks to the game.

// GearNeed is one required item: Item is a name or an item class as the caller's inventory scan reports it (a name
// like "Grief", a class like "runeword:enigma"; data, never a Go literal), Min the count owned (stash, inventory and worn
// together) that satisfies it.
type GearNeed struct {
	Item string
	Min  int
}

type rawGearNeed struct {
	Item string `json:"item"`
	Min  int    `json:"min"`
}

func parseGearNeeds(raws []rawGearNeed) ([]GearNeed, error) {
	var out []GearNeed
	for _, r := range raws {
		if strings.TrimSpace(r.Item) == "" || r.Min < 0 {
			return nil, fmt.Errorf("when_owned entry %q min %d: %w", r.Item, r.Min, ErrRespecBad)
		}
		out = append(out, GearNeed{Item: strings.ToLower(r.Item), Min: max(r.Min, 1)})
	}
	return out, nil
}

// GearMet reports whether every need is satisfied by owned (counts by lower-case item key). A step without needs is
// always met. Missing names the first unmet one.
func GearMet(needs []GearNeed, owned map[string]int) (ok bool, missing string) {
	for _, n := range needs {
		if owned[n.Item] < n.Min {
			return false, n.Item
		}
	}
	return true, ""
}

// RespecDue is the pure level-and-gear test of one step: the hero level is at least AtClvl and every owned-item need is
// met. Why names the first failing test when not due.
func RespecDue(s RespecStep, clvl int, owned map[string]int) (due bool, why string) {
	if clvl < s.AtClvl {
		return false, fmt.Sprintf("clvl %d below %d", clvl, s.AtClvl)
	}
	if ok, m := GearMet(s.WhenOwned, owned); !ok {
		return false, "not owned: " + m
	}
	return true, ""
}
