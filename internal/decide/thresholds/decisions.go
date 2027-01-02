package thresholds

import (
	"encoding/json"
	"fmt"
	"strings"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/town"
)

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// survival is M1 (leave the field) and M3 (fight, flee, potion): the drink and chicken lines, the crowd numbers and the
// early portal line. The Fighter applies knobs -> drink row -> safety rule (mode overlay) -> bandhealth row; the band rows
// are level dependent, so the cell states that the table sets nothing at any level (or the cell is an error).
func survival(h Hero, pr *combat.Profile, t, def env.Tuning) ([]Cell, error) {
	lines, err := combat.ResolveDrink(h.Class, h.Build, t.Combat)
	if err != nil {
		return nil, err
	}
	for clvl := 1; clvl <= 99; clvl++ {
		b, err := combat.BandedTuning(t.Combat, clvl, h.Diff)
		if err != nil {
			return nil, err
		}
		if b != t.Combat {
			return nil, fmt.Errorf("thresholds: bandhealth row for clvl %d %s sets a line; the golden has no level axis (unexplained)", clvl, h.Diff)
		}
	}
	var out []Cell
	add := func(c Cell, err error) error {
		if err != nil {
			return err
		}
		out = append(out, c)
		return nil
	}
	var rl, rr, rm int // the profile's drink row; 0 = the row does not set the line
	if dr := pr.Drink; dr != nil {
		rl, rr, rm = dr.LifePct, dr.RejuvPct, dr.ManaPct
	}
	// The knob-path life line (the "invariants" read of DrinkReads, the bot's own accessor) at the default and at t.
	var knobLife [2]int
	for i, base := range []env.CombatTuning{def.Combat, t.Combat} {
		rs, err := combat.DrinkReads(h.Class, h.Build, base)
		if err != nil {
			return nil, err
		}
		for _, r := range rs {
			if r.Purpose == "invariants" {
				knobLife[i] = r.Life
			}
		}
	}
	c, d := t.Combat, def.Combat
	steps := func(defv, got, pv int) []step {
		return append(knobSteps(defv, got), step{LProfile, pv, pv > 0})
	}
	for _, e := range []struct {
		dec, key string
		got      int
		st       []step
	}{
		{"M3", "combat.drinkLifePct", lines.Life, steps(knobLife[0], knobLife[1], rl)},
		{"M3", "combat.drinkRejuvPct", lines.Rejuv, steps(d.DrinkRejuvPct, c.DrinkRejuvPct, rr)},
		{"M3", "combat.drinkManaPct", lines.Mana, steps(d.DrinkManaPct, c.DrinkManaPct, rm)},
		{"M1", "combat.chickenPct", lines.Chicken, knobSteps(d.ChickenPct, c.ChickenPct)},
		{"M1", "combat.chickenHellPct", lines.ChickenHell, knobSteps(d.ChickenHellPct, c.ChickenHellPct)},
		{"M1", "combat.portalEarlyPct", c.PortalEarlyPct, knobSteps(d.PortalEarlyPct, c.PortalEarlyPct)},
	} {
		if err := add(chain(e.dec, e.key, e.got, e.st...)); err != nil {
			return nil, err
		}
	}

	// The crowd numbers: the profile's safety rule, its hardcore overlay when the hero is hardcore (ForMode, the call the
	// Fighter makes), over the knobs.
	rule, err := pr.Safety.ForMode(h.Mode())
	if err != nil {
		return nil, fmt.Errorf("thresholds: %s: %w", pr.ProfileID(), err)
	}
	crowd := func(pick func(*combat.SafetyRule) int, ov func(*combat.SafetyOverride) *int, knob, defv int) (int, []step) {
		got := knob
		if rule != nil && pick(rule) > 0 {
			got = pick(rule)
		}
		pv, hv := 0, 0
		if pr.Safety != nil {
			pv = pick(pr.Safety)
			if m := pr.Safety.Modes; m != nil && m.Hardcore != nil && ov(m.Hardcore) != nil && h.Hardcore {
				hv = *ov(m.Hardcore)
			}
		}
		st := knobSteps(defv, knob)
		st = append(st, step{LProfile, pv, pv > 0}, step{LHardcore, hv, hv > 0})
		return got, st
	}
	n, stN := crowd(func(r *combat.SafetyRule) int { return r.CrowdN }, func(o *combat.SafetyOverride) *int { return o.CrowdN }, c.CrowdN, d.CrowdN)
	if err := add(chain("M1", "combat.crowdN", n, stN...)); err != nil {
		return nil, err
	}
	p, stP := crowd(func(r *combat.SafetyRule) int { return r.CrowdPortalPct }, func(o *combat.SafetyOverride) *int { return o.CrowdPortalPct }, c.CrowdPortalPct, d.CrowdPortalPct)
	if err := add(chain("M1", "combat.crowdPortalPct", p, stP...)); err != nil {
		return nil, err
	}
	return out, nil
}

// supply is M2 (the supply trip). town.SupplyPolicy is the call the trip reasons make; with town.classSupply 0, the
// default, it is the global knobs. A class row that holds the same number as the knob cannot be told apart from the
// knob by the call, so it shows as the knob (U, only when town.classSupply is on).
func supply(h Hero, _ *combat.Profile, t, def env.Tuning) ([]Cell, error) {
	belt, minHP := town.SupplyPolicy(&t.Town, h.Class)
	first := town.PotionsFirstGold(&t.Town, h.Class)
	cs := t.Town.ClassSupply != 0
	var out []Cell
	for _, e := range []struct {
		key      string
		got      int
		defv     int
		knob     int
		classRow bool
	}{
		{"town.beltTrigger", b2i(belt), b2i(def.Town.BeltTrigger > 0), b2i(t.Town.BeltTrigger > 0), cs},
		{"town.tripMinHPPotions", minHP, def.Town.TripMinHPPotions, t.Town.TripMinHPPotions, cs},
	} {
		c, err := chain("M2", e.key, e.got, append(knobSteps(e.defv, e.knob), step{LClassRow, e.got, e.classRow && e.got != e.knob})...)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	c, err := chain("M2", "town.tripMinMPPotions", t.Town.TripMinMPPotions, knobSteps(def.Town.TripMinMPPotions, t.Town.TripMinMPPotions)...)
	if err != nil {
		return nil, err
	}
	out = append(out, c)
	// potionsFirstGold has no knob value: 0 (off) is its default, a class row sets it.
	c, err = chain("M2", "supplypolicy.potionsFirstGold", first, step{LDefault, 0, true}, step{LClassRow, first, first > 0})
	if err != nil {
		return nil, err
	}
	return append(out, c), nil
}

// merc is M4: the revive and potion numbers are knobs only (no class or build layer exists today).
func merc(_ Hero, _ *combat.Profile, t, def env.Tuning) ([]Cell, error) {
	var out []Cell
	for _, e := range []struct {
		key      string
		got, def int
	}{
		{"merc.potionLifePct", t.Merc.PotionLifePct, def.Merc.PotionLifePct},
		{"merc.reviveGoldMult", t.Merc.ReviveGoldMult, def.Merc.ReviveGoldMult},
		{"merc.kitReservePct", t.Merc.KitReservePct, def.Merc.KitReservePct},
		{"merc.revivePursePct", t.Merc.RevivePursePct, def.Merc.RevivePursePct},
	} {
		c, err := chain("M4", e.key, e.got, knobSteps(e.def, e.got)...)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// gear is M5: the shopping gold numbers are knobs only.
func gear(_ Hero, _ *combat.Profile, t, def env.Tuning) ([]Cell, error) {
	var out []Cell
	for _, e := range []struct {
		key      string
		got, def int
	}{
		{"bot.gearMinGold", t.Bot.GearMinGold, def.Bot.GearMinGold},
		{"bot.gearBudgetPct", t.Bot.GearBudgetPct, def.Bot.GearBudgetPct},
		{"bot.gearReserve", t.Bot.GearReserve, def.Bot.GearReserve},
	} {
		c, err := chain("M5", e.key, e.got, knobSteps(e.def, e.got)...)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// gateRows reads which classes have their own row per difficulty in actgates.json. It only explains the winner of
// plandata.ActGateFor (the call the board makes); it never produces a value.
func gateRows(gate string) (map[string]map[string]bool, error) {
	b, err := plandata.FS.ReadFile("actgates.json")
	if err != nil {
		return nil, err
	}
	var f struct {
		Gates map[string]map[string]struct {
			Classes map[string]json.RawMessage `json:"classes"`
		} `json:"gates"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("thresholds: actgates.json: %w", err)
	}
	out := map[string]map[string]bool{}
	for diff, d := range f.Gates[gate] {
		out[diff] = map[string]bool{}
		for c := range d.Classes {
			out[diff][c] = true
		}
	}
	return out, nil
}

// bossStart is M6: the act gate the board reads before it starts the Andariel quest by itself (the boss level row of the
// campaign is the same decision, left out until the one-owner card). A difficulty without a row is the cell "-".
func bossStart(h Hero, _ *combat.Profile, t, def env.Tuning) ([]Cell, error) {
	class := strings.ToLower(h.Class.String())
	diff := strings.ToLower(h.Diff.String())
	rows, err := gateRows(plandata.GateAndariel)
	if err != nil {
		return nil, err
	}
	keys := []string{"actgates.andariel.level", "actgates.andariel.levelMerc", "actgates.andariel.potions", "actgates.andariel.holdPotions"}
	var out []Cell
	knobc, err := chain("M6", "quests.andarielGateLevel", t.Quests.AndarielGateLevel, knobSteps(def.Quests.AndarielGateLevel, t.Quests.AndarielGateLevel)...)
	if err != nil {
		return nil, err
	}
	out = append(out, knobc)
	if _, ok := rows[diff]; !ok {
		for _, k := range keys {
			out = append(out, Cell{Decision: "M6", Key: k, Value: "-", Layer: LNoRow, Set: []string{LNoRow}})
		}
		return out, nil
	}
	fams, err := questboard.Load()
	if err != nil {
		return nil, err
	}
	fam, err := fams.Families.Family(class)
	if err != nil {
		return nil, err
	}
	row, err := plandata.ActGateFor(plandata.GateAndariel, diff, fam, class)
	if err != nil {
		return nil, err
	}
	g := row.WithLevel(t.Quests.AndarielGateLevel)                         // the board's call (bot/actgate.go)
	arch, err := plandata.ActGateFor(plandata.GateAndariel, diff, fam, "") // no class row of that name: the archetype row
	if err != nil {
		return nil, err
	}
	hasClass := rows[diff][class]
	lv := t.Quests.AndarielGateLevel
	for _, e := range []struct {
		key          string
		got, a, clsv int
		levelKnob    bool
	}{
		{keys[0], g.Level, arch.Level, row.Level, true},
		{keys[1], g.LevelMerc, arch.LevelMerc, row.LevelMerc, true},
		{keys[2], g.Potions, arch.Potions, row.Potions, false},
		{keys[3], g.HoldPotions, arch.HoldPotions, row.HoldPotions, false},
	} {
		c, err := chain("M6", e.key, e.got,
			step{LArchetype, e.a, true},
			step{LClassRow, e.clsv, hasClass},
			step{LKnob, lv, e.levelKnob && lv > 0})
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// build is M7: which combat table the hero is on. The cell is the profile id the lookup resolves; the layer says whether
// the build named a profile or the class default answered. Catalogue and desk plan choice are the bot's (U, not covered).
func build(h Hero, pr *combat.Profile, _, _ env.Tuning) ([]Cell, error) {
	layer := LClassRow
	if pr.Build != "" {
		layer = LProfile
	}
	if h.Build == "" && pr.Build != "" {
		return nil, fmt.Errorf("thresholds: M7: class default of %s resolved to build %q (unexplained)", h.Class, pr.Build)
	}
	return []Cell{{Decision: "M7", Key: "combat.profile", Value: pr.ProfileID(), Layer: layer, Set: []string{layer}}}, nil
}
