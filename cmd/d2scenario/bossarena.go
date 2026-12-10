package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/scenario"
)

// The boss Testing Ground (card bossarena, user idea 2026-12-03): rows that start the hero AT a boss with a declared level,
// gear tier, potions and merc, so a boss tactic is iterated in minutes. Every setup write is a ledgered Proving Ground
// verb; the runs are CHEATED/IMPOSSIBLE-setup and prove MECHANICS only (docs/process/boss-arena.md).
//
//	d2scenario bossarena plan   -class Paladin -axis level -values 15,17,19 [-build NAME] -out DIR   writes DIR/scenarios, DIR/cells.json
//	d2scenario bossarena report DIR                                                    table (and -json) from the run output
//
// One attempt is one run (a fresh game at the boss); N attempts per cell are `run -repeat N` (tools/provingground/bossarena.sh).

// arenaAxes are the parameters a sweep may vary, one per sweep.
var arenaAxes = []string{"level", "gear", "merc", "retreat", "chicken"}

// arenaRetreatKnob is the knob the staging-retreat adapter must provide (U: agent/bossadapter is not merged). Without it
// in docs/knobs.md a sweep cell with retreat on is refused, and retreat off writes nothing (the encounter row is inert).
const arenaRetreatKnob = "boss.retreat"

// arenaBoss is what the arena needs to know about a boss.
type arenaBoss struct {
	Name string
	Area int
}

// arenaBosses: Andariel is the first row. Area 37 is the Catacombs Level 4 of internal/boss/encounters.json (V, the
// staging row); the others are stubs there until their staging points are read live (U).
var arenaBosses = map[string]arenaBoss{"andariel": {"Andariel", 37}}

// arenaParams is one cell's full parameter set.
type arenaParams struct {
	Level   int    `json:"level"`
	Gear    string `json:"gear"` // "T18"
	Merc    bool   `json:"merc"`
	Retreat bool   `json:"retreat"`
	Chicken int    `json:"chicken,omitempty"` // combat.chickenPct, 0 = the bot's default
	Belt    string `json:"belt"`
	// Strength is a SETUP write of the strength stat (0 = leave it): the T10 leather armor needs 15 and a Sorceress starts
	// at 10 (V smoke: `item equip: requirements level, strength or dexterity too low`). The value is data of the sweep, not a class check.
	Strength int    `json:"strength,omitempty"`
	Build    string `json:"build,omitempty"` // leveler table by name (trigger.build), "" = the class default
	// Gold is the purse written at the start (0: arenaGold). The earned Paladin of 2026-12-03 held 3,231 gold at clvl 20
	// (docs/research/testing-methodology-review-2026-12-04.md finding 2), so the faithful default is 3000, not 5000.
	Gold int `json:"gold,omitempty"`
	// Seeds are the independent seeds of one cell (card arenagates): one run per seed. Empty: the plan's single seed.
	Seeds []int64 `json:"-"`
	// KitHP1 is the number of healing potions the tier kit and the belt do not already give (pre.kit_extra, after the pack clear).
	KitHP1 int `json:"kit_hp1,omitempty"`
	// KitAntidotes are antidotes given after the tier kit (pre.kit_extra, code yps), on top of the tier's own (card antidotestack).
	KitAntidotes int `json:"kit_antidotes,omitempty"`
	// KitHP2 is the number of Light Healing potions given to the pack after the tier kit (pre.kit_extra, card beltgrade; SETUP, declared in the run record).
	KitHP2 int `json:"kit_hp2,omitempty"`
	// Budget is the virtual minutes of one run (0: 20). The boss is decided in the first minutes; a shorter budget saves wall time
	// (the bot plays on after the kill until the budget ends); a run that reaches no boss decision in it is VOID.
	Budget float64 `json:"budget_min,omitempty"`
	// Tag names the arm in the scenario id (ids, hero names and ledger lines of two arms must differ): `-tag pal-on-merc`.
	Tag string `json:"tag,omitempty"`
	// FromTown starts the hero in town with the board's Start tap on the boss chunk: the boss run itself walks to the boss, clears
	// the door crowd, stages the portal and pulls (card bossbehaviour: a field start in the lair ends in ordinary combat before
	// the board can start the chunk, 0 `boss run` lines). No clear_spare then: the crowd of the level is part of the fight.
	FromTown bool `json:"from_town,omitempty"`
	// Goal replaces the trigger goal (default reach:45). A goal the hero already meets (reach:<level>) keeps the level planner
	// from walking and banning areas before the board's Start tap runs (V smoke of this card: the planner's failed walks banned
	// Catacombs 2 as "gate" and the chunk was parked as too_weak).
	Goal string `json:"goal,omitempty"`
	// Behaviour is "" (knob untouched), "on" or "off": knob boss.behaviour (the arms of the behaviour measurement).
	Behaviour string `json:"behaviour,omitempty"`
	// Knobs are extra tuning overrides of the cell ("group.key" to a number; -knob k=v, repeatable): the arms of a
	// tuning experiment (card palexp: combat.holyFireMinMonsters). Each key must be a knob in docs/knobs.md.
	Knobs map[string]float64 `json:"knobs,omitempty"`
	// Rings is "" (knob untouched), "on" or "off": knob boss.holdRings (the stairs-room ring clear of the encounter row).
	Rings string `json:"rings,omitempty"`
	// Needs are the d2d capabilities the cell's scenario declares (scenario.Needs). arenaBuild fills read.minions for a hero whose
	// combat profile has a minions or necro block (card necroneeds): without it the bot's census is blind on d2d, the golem is
	// recast every tick and Corpse Explosion never fires (V docs/probes/necro-summons-2026-12-01.md).
	Needs []string `json:"needs,omitempty"`
}

// arenaGold is the faithful starting purse (see arenaParams.Gold). arenaHealing is the gate's healing potion count
// (internal/plandata actgates `potions`, 6 for Andariel Normal): belt plus pack plus the tier kit.
const (
	arenaGold    = 3000
	arenaHealing = 6
	// GearAuto in -gear picks, per level, the highest tier of the class table whose clvl is at most the level.
	gearAuto = "AUTO"
)

// arenaCell is one scenario of a sweep.
type arenaCell struct {
	ID     string      `json:"id"`
	Value  string      `json:"value"`
	Params arenaParams `json:"params"`
}

// arenaPlan is DIR/cells.json: what the report needs to find and read the runs.
type arenaPlan struct {
	Boss     string      `json:"boss"`
	Area     int         `json:"area"`
	Class    string      `json:"class"`
	Seed     int64       `json:"seed"`
	Axis     string      `json:"axis"`
	Attempts int         `json:"attempts"`
	Seeds    []int64     `json:"seeds,omitempty"` // one run per seed per cell (independent samples)
	Judge    string      `json:"judge,omitempty"` // "runner": the report reads the runner's result file per run
	Cells    []arenaCell `json:"cells"`
}

func cmdBossArena(args []string, w io.Writer) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: bossarena plan|report ...")
	}
	switch args[0] {
	case "plan":
		return arenaPlanCmd(args[1:], w)
	case "report":
		return arenaReportCmd(args[1:], w)
	}
	return fmt.Errorf("bossarena: unknown subcommand %q (plan, report)", args[0])
}

func arenaPlanCmd(args []string, w io.Writer) error {
	fs := newFlags("bossarena plan")
	boss := fs.String("boss", "andariel", "boss row (andariel)")
	class := fs.String("class", "Paladin", "class")
	axis := fs.String("axis", "level", "the one parameter the sweep varies: "+strings.Join(arenaAxes, ", "))
	values := fs.String("values", "", "comma list of the axis values (level 15,17,19; gear T10,T18; merc on,off; retreat on,off; chicken 10,25)")
	level := fs.Int("level", 17, "hero level unless the axis is level")
	gear := fs.String("gear", "T10", "gear tier unless the axis is gear; auto = the highest tier of the class table at or below the level")
	merc := fs.String("merc", "on", "merc on or off unless the axis is merc")
	retreat := fs.String("retreat", "off", "staging retreat on or off unless the axis is retreat")
	chicken := fs.Int("chicken", 0, "combat.chickenPct unless the axis is chicken (0 keeps the default)")
	belt := fs.String("belt", "hp1,hp1,hp1,hp1", "belt potion codes in order (a caster: hp1,hp1,mp1,mp1)")
	packHP2 := fs.Int("packhp2", 0, "Light Healing potions given to the pack after the tier kit (pre.kit_extra, SETUP)")
	antidotes := fs.Int("antidotes", 0, "antidote potions given after the tier kit (pre.kit_extra), on top of the tier's own")
	strength := fs.Int("strength", 0, "strength stat written by SETUP so the gear tier can be worn (0 leaves it; a Sorceress needs 15 for leather armor)")
	build := fs.String("build", "", "leveler build (skill and stat table) by name, e.g. an opt-in table such as sorceress_normal30_atk; empty keeps the class default")
	fromTown := fs.Bool("from-town", false, "start in town and let the board's Start tap run the boss (the boss run), instead of a field start at the boss")
	goal := fs.String("goal", "", "trigger goal (default reach:45); reach:<level> with the hero's own level keeps the planner idle until the tap")
	rings := fs.String("rings", "", "knob boss.holdRings on or off (empty leaves it): the ring clear from the stairs room")
	behaviour := fs.String("behaviour", "", "knob boss.behaviour on or off (empty leaves it): the arms of card bossbehaviour")
	var knobFlags knobList
	fs.Var(&knobFlags, "knob", "extra tuning override group.key=number, repeatable (the key must be in docs/knobs.md)")
	seed := fs.Int64("seed", 11, "seed")
	attempts := fs.Int("attempts", 3, "attempts (runs) per cell; the same seed again is a replay under lockstep, not a new sample")
	seeds := fs.String("seeds", "", "comma list of independent seeds, one run each per cell (overrides -seed and -attempts; card arenagates)")
	budget := fs.Float64("budget", 0, "virtual minutes per run (0: 20)")
	tag := fs.String("tag", "", "arm name appended to every cell id, so two sweeps of one class never share ids, hero names or ledger keys")
	gold := fs.Int("gold", 0, "purse written at the start (0: the faithful default, "+strconv.Itoa(arenaGold)+")")
	out := fs.String("out", "provingground-out/bossarena", "output directory")
	knobsDoc := fs.String("knobs", "docs/knobs.md", "knob list the retreat knob is looked up in")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	b, ok := arenaBosses[strings.ToLower(*boss)]
	if !ok {
		return fmt.Errorf("bossarena: no arena row for boss %q", *boss)
	}
	base := arenaParams{Level: *level, Gear: *gear, Belt: *belt, Chicken: *chicken, Strength: *strength, KitAntidotes: *antidotes, KitHP2: *packHP2, Build: *build, Gold: *gold, Tag: *tag, Budget: *budget, FromTown: *fromTown, Goal: *goal, Behaviour: *behaviour, Rings: *rings}
	base.Knobs = knobFlags.m
	var err error
	if *seeds != "" {
		for _, f := range splitList(*seeds) {
			n, perr := strconv.ParseInt(f, 10, 64)
			if perr != nil || n < 1 {
				return fmt.Errorf("bossarena: -seeds %q: %q is not a seed", *seeds, f)
			}
			base.Seeds = append(base.Seeds, n)
		}
	}
	if base.Merc, err = onOff(*merc, "merc"); err != nil {
		return err
	}
	if base.Retreat, err = onOff(*retreat, "retreat"); err != nil {
		return err
	}
	var known []byte
	if bs, err := os.ReadFile(*knobsDoc); err == nil {
		known = bs
	}
	plan, scs, err := arenaBuild(b, *class, *seed, *attempts, *axis, splitList(*values), base, known)
	if err != nil {
		return err
	}
	dir := filepath.Join(*out, "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := writeJSONFile(filepath.Join(dir, "arena.json"), scenario.File{Version: scenario.Version, Scenarios: scs}); err != nil {
		return err
	}
	if err := writeJSONFile(filepath.Join(*out, "cells.json"), plan); err != nil {
		return err
	}
	for _, n := range []string{"behaviours.json", "tiers.json"} { // the cross-file checks and the tier map read them from the scenario dir
		if b, err := os.ReadFile(filepath.Join(defaultDir, n)); err == nil {
			if err := os.WriteFile(filepath.Join(dir, n), b, 0o644); err != nil {
				return err
			}
		}
	}
	for _, c := range plan.Cells {
		fmt.Fprintf(w, "%s\t%s=%s\n", c.ID, plan.Axis, c.Value)
	}
	return nil
}

func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func onOff(s, what string) (bool, error) {
	switch strings.ToLower(s) {
	case "on", "1", "true":
		return true, nil
	case "off", "0", "false":
		return false, nil
	}
	return false, fmt.Errorf("bossarena: %s %q: want on or off", what, s)
}

// arenaBuild makes the cells of one sweep and validates each one (gear tier against the class and level, the scenario itself).
// knobsMD is docs/knobs.md, used only to see whether the retreat knob exists.
func arenaBuild(b arenaBoss, class string, seed int64, attempts int, axis string, vals []string, base arenaParams, knobsMD []byte) (arenaPlan, []scenario.Scenario, error) {
	if attempts < 1 {
		return arenaPlan{}, nil, fmt.Errorf("bossarena: attempts %d", attempts)
	}
	known := false
	for _, a := range arenaAxes {
		known = known || a == axis
	}
	if !known {
		return arenaPlan{}, nil, fmt.Errorf("bossarena: axis %q: want one of %s (one parameter per sweep)", axis, strings.Join(arenaAxes, ", "))
	}
	if len(vals) == 0 {
		return arenaPlan{}, nil, fmt.Errorf("bossarena: -values is empty")
	}
	hasRetreat := bytes.Contains(knobsMD, []byte("| "+arenaRetreatKnob+" |"))
	plan := arenaPlan{Boss: b.Name, Area: b.Area, Class: class, Seed: seed, Axis: axis, Attempts: attempts, Judge: "runner"}
	if len(base.Seeds) > 0 {
		plan.Seeds, plan.Seed, plan.Attempts = base.Seeds, base.Seeds[0], len(base.Seeds)
	}
	var scs []scenario.Scenario
	for _, v := range vals {
		p := base
		var err error
		switch axis {
		case "level":
			p.Level, err = strconv.Atoi(v)
		case "gear":
			p.Gear = strings.ToUpper(v)
		case "merc":
			p.Merc, err = onOff(v, "merc")
		case "retreat":
			p.Retreat, err = onOff(v, "retreat")
		case "chicken":
			p.Chicken, err = strconv.Atoi(v)
		}
		if err != nil {
			return arenaPlan{}, nil, fmt.Errorf("bossarena: axis %s value %q: %w", axis, v, err)
		}
		for k := range p.Knobs {
			if !bytes.Contains(knobsMD, []byte("| "+k+" |")) {
				return arenaPlan{}, nil, fmt.Errorf("bossarena: -knob %s is not in docs/knobs.md: cell %s=%s refused", k, axis, v)
			}
		}
		if p.Retreat && !hasRetreat {
			return arenaPlan{}, nil, fmt.Errorf("bossarena: retreat on needs the knob %s in docs/knobs.md: cell %s=%s refused", arenaRetreatKnob, axis, v)
		}
		id := arenaID(b, class, axis, v)
		if p.Tag != "" {
			id += "." + strings.ToLower(strings.NewReplacer(" ", "-", "/", "-").Replace(p.Tag))
		}
		if strings.EqualFold(p.Gear, gearAuto) {
			if p.Gear, err = autoTier(class, p.Level); err != nil {
				return arenaPlan{}, nil, fmt.Errorf("bossarena: cell %s: %w", id, err)
			}
		}
		tier, label, err := scenario.ResolveGearTier(class+"/"+p.Gear, class)
		if err != nil {
			return arenaPlan{}, nil, fmt.Errorf("bossarena: cell %s: %w", id, err)
		}
		if err := scenario.CheckGearLevel(tier, label, p.Level); err != nil {
			return arenaPlan{}, nil, fmt.Errorf("bossarena: cell %s: %w (use a lower tier, or a level of at least the tier's)", id, err)
		}
		// every arena hero is dressed: weapon, torso, head, gloves, boots and belt come from the tier, read back from the engine's
		// equipment before the start by the runner (BLOCKED otherwise, run.go readWornAgainst)
		for _, slot := range []string{"rhand", "torso", "head", "gloves", "feet", "belt"} {
			if !tierHasSlot(tier, slot) {
				return arenaPlan{}, nil, fmt.Errorf("bossarena: cell %s: gear tier %s has no %s item: the arena hero must be dressed", id, label, slot)
			}
		}
		if p.Needs, err = arenaNeeds(class, p.Build); err != nil {
			return arenaPlan{}, nil, fmt.Errorf("bossarena: cell %s: %w", id, err)
		}
		p.KitHP1 = max(0, arenaHealing-countCode(splitList(p.Belt), "hp1")-kitCount(tier, "hp1"))
		s := arenaScenario(b, class, seed, id, p, hasRetreat)
		if err := s.Validate(); err != nil {
			return arenaPlan{}, nil, fmt.Errorf("bossarena: cell %s: %w", id, err)
		}
		plan.Cells = append(plan.Cells, arenaCell{ID: id, Value: v, Params: p})
		scs = append(scs, s)
	}
	return plan, scs, nil
}

func arenaID(b arenaBoss, class, axis, v string) string {
	r := strings.NewReplacer(" ", "-", "/", "-")
	return strings.ToLower(r.Replace(fmt.Sprintf("boss.arena.%s.%s.%s.%s", b.Name, class, axis, v)))
}

// arenaScenario is the row: a field start in the boss's area, the declared state, the goal `boss:<name>`. The level floors
// of the campaign (boss.andarielMinLevel*) are set to 1 so the row tests the fight, not the readiness gate.
func arenaScenario(b arenaBoss, class string, seed int64, id string, p arenaParams, hasRetreat bool) scenario.Scenario {
	knobs := map[string]any{"quests.board": 1, "town.bankFirst": 0, "town.plan": 1, "resource.pointsDecisions": 1, "boss.andarielHold": 0, "boss.andarielMinLevel": 1, "boss.andarielMinLevelMerc": 1}
	if p.Chicken > 0 {
		knobs["combat.chickenPct"] = p.Chicken
	}
	if hasRetreat {
		knobs[arenaRetreatKnob] = boolInt(p.Retreat)
	}
	switch p.Rings {
	case "on":
		knobs["boss.holdRings"] = 1
	case "off":
		knobs["boss.holdRings"] = 0
	}
	switch p.Behaviour {
	case "on":
		knobs["boss.behaviour"] = 1
	case "off":
		knobs["boss.behaviour"] = 0
	}
	for k, v := range p.Knobs {
		knobs[k] = v
	}
	pre := scenario.Pre{
		HeroProfile: scenario.HeroPlayed, Difficulty: "normal", Start: scenario.StartField, Area: b.Area, Level: p.Level,
		GearTier: class + "/" + p.Gear, Gold: cmpOr(p.Gold, arenaGold), FullLife: true, ClearSpare: strings.ToLower(b.Name),
		Belt: splitList(p.Belt),
		// The tier clears the pack before it gives its items (V, setup.go: `debug clearinv`), so potions or scrolls given as plain
		// items before it are wiped; the first arena sweeps wrote Items that never reached the hero (docs/probes/arena-gates-2026-12-04.md
		// section 1). The healing count the gate wants comes as pre.kit_extra, after the tier's own kit.
		KitExtra: append(append(kitExtra(p.KitHP1), kitAntidotes(p.KitAntidotes)...), kitHP2(p.KitHP2)...),
		// The Act 1 board state the drills of questdrill.json use (Andariel's chunk is offered, Den and Blood Raven done) and
		// every waypoint, so the boss script runs the way a played hero reaches it (goal `boss:` only farms the area, V smoke run).
		Quests:    []scenario.QWord{{Record: 4, Word: 8209}, {Record: 1, Word: 1}, {Record: 2, Word: 1}},
		Waypoints: []int{-1},
	}
	if p.FromTown {
		pre.Start, pre.Area, pre.ClearSpare = scenario.StartTown, 0, ""
	}
	goal := "reach:45"
	if p.Goal != "" {
		goal = p.Goal
	}
	if p.Strength > 0 {
		pre.Stats = append(pre.Stats, scenario.StatSet{Stat: 0, Value: p.Strength})
	}
	if p.Merc {
		m := 0
		pre.Merc, pre.MercLevel = &m, p.Level
	}
	merc := "no merc"
	if p.Merc {
		merc = "Rogue merc"
	}
	return scenario.Scenario{
		ID: id, Title: fmt.Sprintf("Boss arena: %s %s clvl %d, gear %s, %s, retreat %v", b.Name, class, p.Level, p.Gear, merc, p.Retreat),
		Kind: scenario.KindBehaviour, Tier: scenario.TierNightly, Build: "lab", Needs: slices.Clone(p.Needs),
		Pre:     pre,
		Trigger: scenario.Trigger{Goals: goal, Driver: scenario.DriverBoardTaps, TapQuest: "sisters_to_the_slaughter", TapTry: true, TapChunks: []string{strings.ToLower(b.Name)}, Knobs: knobs, Build: p.Build},
		Budget:  scenario.Budget{VirtualMin: float64(cmpOr(int(p.Budget), 20))},
		Matrix:  scenario.Matrix{Classes: []string{class}, Seeds: seedsOr(p.Seeds, seed)},
		Provenance: fmt.Sprintf("CHEATED/IMPOSSIBLE-setup: start at %s (area %d), level %d, fixed gear tier %s, potions and %s are SETUP writes (ledgered verbs). "+
			"Mechanics only: never evidence for what a played hero survives, for balance or for tuning (boss arena, docs/process/boss-arena.md).", b.Name, b.Area, p.Level, p.Gear, merc),
		Notes: "Boss Testing Ground row (card bossarena). Generated by `d2scenario bossarena plan`; one attempt is one run.",
		Assert: []scenario.Assert{
			{Kind: scenario.ABossKilled, Code: b.Name, Why: "the attempt's verdict: the boss died"},
			{Kind: scenario.ANoWrites},
		},
	}
}

// arenaNeeds is the capability list of a hero's cell: read.minions when the combat profile the leveler table names (table ""
// = the class default table) has a minions or necro block. Decided from the profile data, not the class name; an unknown
// class, table or profile is an error that names it (never a silent default).
func arenaNeeds(class, table string) ([]string, error) {
	if table == "" {
		if table = leveler.DefaultBuildName(class); table == "" {
			return nil, fmt.Errorf("no default table for class %q", class)
		}
	}
	cls := d2.Class(-1)
	for c := d2.Amazon; c <= d2.Assassin; c++ {
		if strings.EqualFold(c.String(), class) {
			cls = c
		}
	}
	if cls < 0 {
		return nil, fmt.Errorf("unknown class %q", class)
	}
	// a table with no combat key fights with the class default profile (LookupProfile "")
	bd, err := leveler.LoadBuild(table, "")
	if err != nil {
		return nil, fmt.Errorf("class %q: %w", class, err)
	}
	pr, err := combat.LookupProfile(cls, combat.Build(bd.Combat))
	if err != nil {
		return nil, fmt.Errorf("table %q: %w", table, err)
	}
	if pr.Necro != nil || pr.Minions != nil {
		return []string{d2dctl.CapReadMinions}, nil
	}
	return nil, nil
}

func tierHasSlot(t scenario.GearTier, slot string) bool {
	for _, it := range t.Items {
		if it.Slot == slot {
			return true
		}
	}
	return false
}

func cmpOr(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func seedsOr(s []int64, one int64) []int64 {
	if len(s) > 0 {
		return append([]int64(nil), s...)
	}
	return []int64{one}
}

func kitExtra(n int) []scenario.Item {
	if n <= 0 {
		return nil
	}
	return []scenario.Item{{Code: "hp1", Count: n}}
}

func kitHP2(n int) []scenario.Item {
	if n <= 0 {
		return nil
	}
	return []scenario.Item{{Code: "hp2", Count: n}}
}

func kitAntidotes(n int) []scenario.Item {
	if n <= 0 {
		return nil
	}
	return []scenario.Item{{Code: "yps", Count: n}}
}

func countCode(l []string, code string) int {
	n := 0
	for _, c := range l {
		if c == code {
			n++
		}
	}
	return n
}

func kitCount(t scenario.GearTier, code string) int {
	n := 0
	for _, k := range t.Kit {
		if k.Code == code {
			n += k.Count
		}
	}
	return n
}

// autoTier is the highest tier of the class table at or below the level (data/gearTiers; no class literal).
func autoTier(class string, level int) (string, error) {
	f, err := scenario.LoadGearTierFile(class)
	if err != nil {
		return "", err
	}
	best, bestClvl := "", -1
	for name, t := range f.Tiers {
		if t.Clvl <= level && t.Clvl > bestClvl {
			best, bestClvl = name, t.Clvl
		}
	}
	if best == "" {
		return "", fmt.Errorf("no gear tier of %s is at or below clvl %d", class, level)
	}
	return best, nil
}

// knobList is the repeatable -knob flag.
type knobList struct{ m map[string]float64 }

func (k *knobList) String() string { return fmt.Sprint(k.m) }
func (k *knobList) Set(v string) error {
	name, num, ok := strings.Cut(v, "=")
	if !ok || !strings.Contains(name, ".") {
		return fmt.Errorf("-knob %q: want group.key=number", v)
	}
	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return fmt.Errorf("-knob %q: %w", v, err)
	}
	if k.m == nil {
		k.m = map[string]float64{}
	}
	k.m[name] = f
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// End reasons of a boss try and of an attempt. SafetyPortal is the bot's own bail-out (the safety town portal cancels the
// fight: boss.ErrEscaped), LeaveGame its chicken exit (boss.ErrChicken); both are the bot losing, not the boss (docs/probes/paladin-andariel-2026-12-02.md).
const (
	EndKilled       = "killed"
	EndDied         = "died"
	EndSafetyPortal = "safety-portal"
	EndLeaveGame    = "leave-game"
	EndTimeout      = "timeout"
	EndOther        = "other"
)

// tryEnd maps a `boss run` line (killed flag and the err text of internal/boss/types.go) to an end reason.
func tryEnd(killed bool, err string) string {
	switch {
	case killed:
		return EndKilled
	case strings.Contains(err, "escaped to town"):
		return EndSafetyPortal
	case strings.Contains(err, "left the game"):
		return EndLeaveGame
	case strings.Contains(err, "character died"):
		return EndDied
	case strings.Contains(err, "timed out"):
		return EndTimeout
	}
	return EndOther
}

// Attempt is what one run at the boss reports. Minute resolution applies to Potions, Hits and LowestLife (the bot's
// `minute` line), the kill and the trips are exact log lines.
type Attempt struct {
	Log        string  `json:"log,omitempty"`
	Killed     bool    `json:"killed"`
	Died       bool    `json:"died"`
	TTKSec     float64 `json:"ttk_s"`       // virtual seconds from the boss run's start to the kill; -1 when not killed or not logged
	LowestLife int     `json:"lowest_life"` // percent; 0 on a death, -1 when no fight minute was logged
	Potions    int     `json:"potions"`     // drunk in the arena area (difference of the `potionsUsed` counter)
	Antidotes  int     `json:"antidotes"`   // -1: the bot does not log antidote use as its own event (U)
	Trips      int     `json:"trips"`       // `retreat` and `stage-retreat` phases of the boss run
	MercAlive  *bool   `json:"merc_alive"`  // nil: the log has no merc line either way (no merc hired)
	// Tries are the end reasons of every `boss run` line of the log, in order: one game run can make several boss tries
	// (the 2026-12-02 Paladin run made 12). End is the attempt's own verdict: killed, died, else the last try's reason, else timeout.
	Tries []string `json:"tries,omitempty"`
	End   string   `json:"end"`
	Hits  int      `json:"hits_taken"` // all hits the hero took in the arena area, not the boss alone (U: no per-attacker log)
	// Runner is what the runner's own result file says (card arenagates: the verdict is the runner's, not a hand read). Seed is the
	// run's seed, Void says why the run does not count (rerun it unchanged), Build is the leveler table the bot logged.
	Seed   int64        `json:"seed"`
	Build  string       `json:"build,omitempty"`
	Void   string       `json:"void,omitempty"`
	Runner *RunnerFacts `json:"runner,omitempty"`
	Replay bool         `json:"replay,omitempty"` // a second run of a seed already counted (lockstep replay): listed, never counted
}

// RunnerFacts are the fields of the runner's result file the arena report reads (cmd/d2scenario results, didle.scenario-result/1).
type RunnerFacts struct {
	Status      string         `json:"status"`
	Reason      string         `json:"reason,omitempty"`
	BossKilled  *bool          `json:"boss_killed"` // the boss_killed assert: nil when the file has none
	NoWrites    *bool          `json:"no_writes"`
	WornStartOK *bool          `json:"worn_start_ok"`
	WornEndOK   *bool          `json:"worn_end_ok"` // the engine's worn set at the end still equals the tier (nil: not read)
	Tags        []string       `json:"tags,omitempty"`
	BotSHA256   string         `json:"bot_sha256,omitempty"`
	D2DSHA256   string         `json:"d2d_sha256,omitempty"`
	Load1       float64        `json:"load1,omitempty"`
	Pace        float64        `json:"pace,omitempty"`
	Clvl        int            `json:"clvl_end,omitempty"`
	Stats       map[string]int `json:"stats_end,omitempty"` // str dex vit ene statpts skillpts skillsspent at the end of the run
}

// ParseAttempt reads one bot log (slog JSON lines). area is the arena's area id, boss the monster name, merc whether a merc was hired.
func ParseAttempt(r io.Reader, area int, boss string, merc bool) (Attempt, error) {
	a := Attempt{TTKSec: -1, LowestLife: -1, Antidotes: -1}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	var firstPot, lastPot int
	seenPot, mercDied := false, false
	// The bot keeps playing after the boss dies (the quest chunk walks on, V arena run: deaths in the Cathedral minutes
	// after the kill), so the attempt ends at the first killed `boss run` line.
	ended := false
	for sc.Scan() && !ended {
		l := sc.Bytes()
		if len(l) == 0 || l[0] != '{' {
			continue
		}
		var m map[string]any
		if json.Unmarshal(l, &m) != nil {
			continue
		}
		msg, _ := m["msg"].(string)
		num := func(k string) int { f, _ := m[k].(float64); return int(f) }
		str := func(k string) string { s, _ := m[k].(string); return s }
		switch msg {
		case "class-aware start":
			a.Build = str("levelerBuild")
		case "minute":
			if num("area") != area {
				continue
			}
			if p := num("potionsUsed"); !seenPot {
				firstPot, seenPot = p, true
				lastPot = p
			} else {
				lastPot = p
			}
			a.Hits += num("hitsTaken")
			if h := num("hpMinPct"); h < 100 && (a.LowestLife < 0 || h < a.LowestLife) {
				a.LowestLife = h
			}
		case "combat kill", "killtime": // any death of the boss counts in a solo game (owner 2026-12-07)
			if strings.EqualFold(str("monster"), boss) {
				a.Killed = true
			}
		case "character died":
			a.Died = true
		case "merc: died":
			mercDied = true
		case "boss run":
			if !strings.EqualFold(str("boss"), boss) {
				continue
			}
			kv, _ := m["killed"].(bool)
			a.Tries = append(a.Tries, tryEnd(kv, str("err")))
			if kv {
				a.Killed, ended = true, true
				if d, err := time.ParseDuration(str("elapsed")); err == nil {
					a.TTKSec = d.Seconds()
				}
			}
			for _, ph := range strings.Split(str("phases"), ",") {
				if ph == "retreat" || ph == "stage-retreat" {
					a.Trips++
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return a, err
	}
	a.Potions = lastPot - firstPot
	if a.Died {
		a.LowestLife = 0
	}
	switch {
	case a.Killed:
		a.End = EndKilled
	case a.Died:
		a.End = EndDied
	case len(a.Tries) > 0:
		a.End = a.Tries[len(a.Tries)-1]
	default:
		a.End = EndTimeout
	}
	if merc {
		alive := !mercDied
		a.MercAlive = &alive
	}
	return a, nil
}

// ArenaCell is one cell of the sweep with its attempts.
type ArenaCell struct {
	ID         string         `json:"id"`
	Axis       string         `json:"axis"`
	Value      string         `json:"value"`
	Attempts   []Attempt      `json:"attempts"`
	N          int            `json:"n"`
	Kills      int            `json:"kills"`
	Deaths     int            `json:"deaths"`
	KillRate   float64        `json:"kill_rate"`
	MedTTK     float64        `json:"median_ttk_s"` // over the killing attempts, -1 when none
	MinLife    int            `json:"lowest_life"`  // lowest over the attempts, -1 when none was logged
	Potions    float64        `json:"mean_potions"`
	Trips      float64        `json:"mean_trips"`
	Tries      int            `json:"boss_tries"`          // `boss run` lines over the attempts
	Ends       map[string]int `json:"ends"`                // attempts by End
	Cancels    int            `json:"safety_portal_tries"` // tries the bot's own safety town portal cancelled
	CancelRate float64        `json:"safety_cancel_rate"`  // Cancels / Tries: how much of the loss is the bot's bail-out, not the boss
	MercLive   int            `json:"merc_alive"`          // attempts with the merc alive at the end (merc cells only)
	Undressed  int            `json:"undressed_end"`       // counted runs whose worn set at the end no longer equals the tier (the bot sold or lost gear)
	Voids      int            `json:"void"`                // runs that do not count (no boss decision, BLOCKED, worn set or writes): rerun unchanged
	Replays    int            `json:"replays"`             // repeat runs of an already counted seed: listed, never counted
	Lo         float64        `json:"ci95_lo"`             // Clopper-Pearson interval of Kills of N
	Hi         float64        `json:"ci95_hi"`
	Build      string         `json:"build,omitempty"`
}

// ArenaReport is the JSON of `bossarena report`.
type ArenaReport struct {
	Header string      `json:"header"`
	Boss   string      `json:"boss"`
	Class  string      `json:"class"`
	Seed   int64       `json:"seed"`
	Axis   string      `json:"axis"`
	Judge  string      `json:"judge,omitempty"`
	Gate   *ArenaGate  `json:"gate,omitempty"`
	Cells  []ArenaCell `json:"cells"`
}

// arenaHeader is printed above every table and kept in the JSON: the runs are never solid evidence.
const arenaHeader = "BOSS ARENA: CHEATED/IMPOSSIBLE-setup (position, level, gear tier, potions and merc are SETUP writes). MECHANICS ONLY: never evidence for survival, balance or tuning, except a readiness level from a faithful hero with n >= 8 independent seeds per cell and the runner's verdict (docs/process/boss-arena.md)."

// summarize folds the attempts of one cell.
func summarize(c arenaCell, axis string, all []Attempt) ArenaCell {
	o := ArenaCell{ID: c.ID, Axis: axis, Value: c.Value, Attempts: all, MedTTK: -1, MinLife: -1, Ends: map[string]int{}}
	var at []Attempt
	for _, a := range all {
		switch {
		case a.Replay:
			o.Replays++
		case a.Void != "":
			o.Voids++
		default:
			at = append(at, a)
			if a.Runner != nil && a.Runner.WornEndOK != nil && !*a.Runner.WornEndOK {
				o.Undressed++
			}
			if o.Build == "" {
				o.Build = a.Build
			}
		}
	}
	o.N = len(at)
	var ttk []float64
	var pot, trips int
	for _, a := range at {
		if a.Killed {
			o.Kills++
			if a.TTKSec >= 0 {
				ttk = append(ttk, a.TTKSec)
			}
		}
		if a.Died {
			o.Deaths++
		}
		if a.LowestLife >= 0 && (o.MinLife < 0 || a.LowestLife < o.MinLife) {
			o.MinLife = a.LowestLife
		}
		if a.MercAlive != nil && *a.MercAlive {
			o.MercLive++
		}
		o.Ends[a.End]++
		o.Tries += len(a.Tries)
		for _, t := range a.Tries {
			if t == EndSafetyPortal {
				o.Cancels++
			}
		}
		pot += a.Potions
		trips += a.Trips
	}
	o.Lo, o.Hi = ClopperPearson(o.Kills, o.N, 0.05)
	if o.Tries > 0 {
		o.CancelRate = float64(o.Cancels) / float64(o.Tries)
	}
	if o.N > 0 {
		o.KillRate = float64(o.Kills) / float64(o.N)
		o.Potions = float64(pot) / float64(o.N)
		o.Trips = float64(trips) / float64(o.N)
	}
	if len(ttk) > 0 {
		sort.Float64s(ttk)
		o.MedTTK = ttk[len(ttk)/2]
		if len(ttk)%2 == 0 {
			o.MedTTK = (ttk[len(ttk)/2-1] + ttk[len(ttk)/2]) / 2
		}
	}
	return o
}

// ReadArena reads a sweep directory made by `plan` and run by bossarena.sh: DIR/cells.json and the bot logs under DIR/<cell id>/
// (one directory per attempt for `run -repeat N`, or the cell directory itself for one run per seed). A plan with judge
// "runner" takes the verdict from the runner's result file next to each log; without it the log decides (older sweeps).
func ReadArena(dir string) (ArenaReport, error) {
	var plan arenaPlan
	if err := readJSON(filepath.Join(dir, "cells.json"), &plan); err != nil {
		return ArenaReport{}, err
	}
	rep := ArenaReport{Header: arenaHeader, Boss: plan.Boss, Class: plan.Class, Seed: plan.Seed, Axis: plan.Axis, Judge: plan.Judge}
	for _, c := range plan.Cells {
		logs, _ := filepath.Glob(filepath.Join(dir, c.ID, "rep*", "*.bot.log"))
		redo, _ := filepath.Glob(filepath.Join(dir, c.ID, "redo*", "*.bot.log")) // a VOID run rerun unchanged lands in redoN/
		logs = append(logs, redo...)
		if more, _ := filepath.Glob(filepath.Join(dir, c.ID, "*.bot.log")); len(more) > 0 {
			logs = append(logs, more...)
		}
		sort.Strings(logs)
		var at []Attempt
		seen := map[int64]bool{}
		for _, p := range logs {
			f, err := os.Open(p)
			if err != nil {
				return rep, err
			}
			a, err := ParseAttempt(f, plan.Area, plan.Boss, c.Params.Merc)
			f.Close()
			if err != nil {
				return rep, fmt.Errorf("%s: %w", p, err)
			}
			a.Log, _ = filepath.Rel(dir, p)
			a.Seed = seedOfLog(p)
			if plan.Judge == "runner" {
				applyRunner(&a, strings.TrimSuffix(p, ".bot.log")+".json", c.Params.Gear != "")
			}
			if a.Void == "" { // a VOID run does not use up its seed: the rerun counts
				if a.Seed > 0 && seen[a.Seed] {
					a.Replay = true
				}
				seen[a.Seed] = true
			}
			at = append(at, a)
		}
		rep.Cells = append(rep.Cells, summarize(c, plan.Axis, at))
	}
	if plan.Axis == "level" && plan.Judge == "runner" {
		g := DeriveGate(rep.Cells)
		rep.Gate = &g
	}
	return rep, nil
}

// seedOfLog reads the seed from `<scenario>_<Class>_<seed>.bot.log` (0 when the name has none).
func seedOfLog(p string) int64 {
	b := strings.TrimSuffix(filepath.Base(p), ".bot.log")
	if i := strings.LastIndexByte(b, '_'); i >= 0 {
		if n, err := strconv.ParseInt(b[i+1:], 10, 64); err == nil {
			return n
		}
	}
	return 0
}

// applyRunner replaces the log's verdict with the runner's and marks the run VOID when it did not measure the cell
// (no result file, BLOCKED, the worn set not confirmed at the start, a write after the start, no boss decision, or the runner
// and the log disagree about the kill). A VOID run is rerun unchanged; it is neither a kill nor a fail.
func applyRunner(a *Attempt, path string, wantWorn bool) {
	var r struct {
		Status  string `json:"status"`
		Reason  string `json:"reason"`
		Asserts []struct {
			Kind string `json:"kind"`
			OK   bool   `json:"ok"`
		} `json:"asserts"`
		WornStartOK *bool `json:"worn_start_ok"`
		WornStart   []struct {
			Slot int    `json:"slot"`
			Code string `json:"code"`
		} `json:"worn_start"`
		Tags []string `json:"tags"`
		Prov struct {
			BotSHA string  `json:"bot_sha256"`
			D2DSHA string  `json:"d2d_sha256"`
			Load1  float64 `json:"load1"`
			Pace   float64 `json:"pace"`
		} `json:"prov"`
		State *struct {
			Level int            `json:"level"`
			Stats map[string]int `json:"stats"`
			Worn  []struct {
				Slot int    `json:"slot"`
				Code string `json:"code"`
			} `json:"worn"`
		} `json:"state"`
	}
	if err := readJSON(path, &r); err != nil {
		a.Void = "no runner result file"
		return
	}
	f := &RunnerFacts{Status: r.Status, Reason: r.Reason, WornStartOK: r.WornStartOK, Tags: r.Tags,
		BotSHA256: r.Prov.BotSHA, D2DSHA256: r.Prov.D2DSHA, Load1: r.Prov.Load1, Pace: r.Prov.Pace}
	for _, as := range r.Asserts {
		ok := as.OK
		switch as.Kind {
		case "boss_killed":
			f.BossKilled = &ok
		case "no_writes":
			f.NoWrites = &ok
		}
	}
	if r.State != nil {
		f.Clvl, f.Stats = r.State.Level, r.State.Stats
		// the engine's equipment at the end (the observer's `items` read) against the start: dressed still means every start item worn
		if len(r.WornStart) > 0 {
			ok := true
			for _, w := range r.WornStart {
				found := false
				for _, e := range r.State.Worn {
					found = found || (e.Slot == w.Slot && e.Code == w.Code)
				}
				ok = ok && found
			}
			f.WornEndOK = &ok
		}
	}
	a.Runner = f
	switch {
	case r.Status == "BLOCKED" || r.Status == "":
		a.Void = "runner status " + strings.ToLower(cmpStr(r.Status, "empty")) + ": " + r.Reason
	case wantWorn && (f.WornStartOK == nil || !*f.WornStartOK):
		a.Void = "worn set at the start not confirmed against the tier"
	case f.NoWrites == nil || !*f.NoWrites:
		a.Void = "writes after start not zero"
	case f.BossKilled == nil:
		a.Void = "the runner has no boss_killed assert"
	case *f.BossKilled != a.Killed:
		a.Void = "runner and bot log disagree about the kill"
	case !a.Killed && !a.Died && len(a.Tries) == 0:
		a.Void = "no boss decision (no boss run line, no kill, no death)"
	}
}

func cmpStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// Text prints the table.
func (r ArenaReport) Text(w io.Writer) {
	fmt.Fprintln(w, r.Header)
	fmt.Fprintf(w, "boss %s, %s, seed %d, sweep over %s, judge %s\n", r.Boss, r.Class, r.Seed, r.Axis, cmpStr(r.Judge, "bot log"))
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "%s\tn\tkills\tkill rate\t95%% CI\tdeaths\tvoid\tmedian ttk s\tlowest life %%\tpotions\ttrips\ttries\tsafety cancel\tends\tmerc alive\tundressed end\tbuild\n", r.Axis)
	for _, c := range r.Cells {
		ttk, low := "-", "-"
		if c.MedTTK >= 0 {
			ttk = fmt.Sprintf("%.0f", c.MedTTK)
		}
		if c.MinLife >= 0 {
			low = strconv.Itoa(c.MinLife)
		}
		fmt.Fprintf(tw, "%s\t%d\t%d\t%.0f%%\t%.0f-%.0f%%\t%d\t%d\t%s\t%s\t%.1f\t%.1f\t%d\t%.0f%%\t%s\t%d/%d\t%d\t%s\n", c.Value, c.N, c.Kills, c.KillRate*100, c.Lo*100, c.Hi*100, c.Deaths, c.Voids, ttk, low, c.Potions, c.Trips, c.Tries, c.CancelRate*100, endsText(c.Ends), c.MercLive, c.N, c.Undressed, c.Build)
	}
	tw.Flush()
	if g := r.Gate; g != nil {
		switch {
		case g.Level == 0:
			fmt.Fprintf(w, "gate: none in the tested range (%s)", g.Rule)
		default:
			fmt.Fprintf(w, "gate: level %d, %d of %d kills, 95%% CI %.0f-%.0f%% (%s)", g.Level, g.Kills, g.N, g.Lo*100, g.Hi*100, g.Rule)
		}
		if !g.Valid {
			fmt.Fprintf(w, " NOT VALID: %s", g.Reason)
		}
		fmt.Fprintln(w)
	}
}

func arenaReportCmd(args []string, w io.Writer) error {
	fs := newFlags("bossarena report")
	asJSON := fs.Bool("json", false, "print the JSON instead of the table")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if pos == "" {
		pos = fs.Arg(0)
	}
	if pos == "" || fs.NArg() > 1 {
		return fmt.Errorf("usage: bossarena report [-json] DIR")
	}
	rep, err := ReadArena(pos)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(w).Encode(rep)
	}
	rep.Text(w)
	return nil
}

func endsText(m map[string]int) string {
	var k []string
	for e, n := range m {
		k = append(k, fmt.Sprintf("%s:%d", e, n))
	}
	sort.Strings(k)
	return strings.Join(k, " ")
}
