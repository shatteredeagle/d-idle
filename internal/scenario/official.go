package scenario

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Certification rows (card officialrows, review 2026-12-04 findings 3, 4, 6 and 9). A row whose id starts with "official."
// is a certification: it lives in official.json, the runner refuses to judge it from a scratch directory, a dirty tree or a
// commit that is not on origin/main, and the run ends itself (budget.stop_on) and writes GREEN, RED or VOID.
const (
	OfficialPrefix = "official."
	OfficialFile   = "official.json"
	// StopOnBossKilled ends the run StopGraceS virtual seconds after the kill line of the row's boss_killed assert.
	StopOnBossKilled = "boss_killed"
	// StopOnBossKilledOrDeath is StopOnBossKilled that also ends the run StopGraceS after the first player death or the first
	// board park of the boss chunk (card stoponfight: the door bench measures ONE fight from a saved hero, a lost first fight
	// must not grind to the virtual cap). Needs a from_save start; never an official row.
	StopOnBossKilledOrDeath = "boss_killed_or_death"
	// FirstFightLoss prefixes OfficialRecord.StoppedOn when the run ended on that loss.
	FirstFightLoss = "first_fight_loss"
	// StopOnLevel ends the run the moment the bot log's minute line reads the clvl of the row's level_at_least assert (card
	// levelfresh: the fresh-to-clvl leveling measurement). The virtual budget stays the cap; a run that hits it is RED
	// (censored: it did not reach the level), never VOID.
	StopOnLevel       = "level_at_least"
	DefaultStopGraceS = 90
	// MaxStopGraceS is the validation cap of budget.stop_grace_s (virtual seconds).
	MaxStopGraceS = 1800
	// Void is a run without the measured event (no boss decision, aborted start, harness or signal stop, wall cap): neither
	// a pass nor a fail. The same seed is run again with the same code; a VOID run never spends a seed.
	Void = "VOID"
	// Labels of a result under the official rules: OFFICIAL (guards held, fresh held-out seed), DRYRUN (guards held, an
	// exploratory seed: the mandatory dry run of the exact row) and EXPLORATORY (a guard failed and the override flag was given).
	LabelOfficial    = "OFFICIAL"
	LabelDryRun      = "DRYRUN"
	LabelExploratory = "EXPLORATORY"
)

// Causes a run can carry when it ended without judging the measured event.
const (
	CauseWallCap   = "wall_cap"
	CauseSignal    = "signal"
	CauseHarness   = "harness_stop"
	CausePreflight = "preflight"
)

//go:embed bossquests.json
var bossQuestsJSON []byte

// BossQuest is the quest word that says a boss is done.
type BossQuest struct {
	Record   int    `json:"record"`
	DoneMask uint16 `json:"done_mask"`
	Source   string `json:"source,omitempty"`
}

// BossQuests is the table of internal/scenario/bossquests.json, keyed by lower-case boss name.
func BossQuests() map[string]BossQuest {
	var f struct {
		Bosses map[string]BossQuest `json:"bosses"`
	}
	if err := json.Unmarshal(bossQuestsJSON, &f); err != nil {
		panic("bossquests.json: " + err.Error())
	}
	return f.Bosses
}

// StopsOnBoss reports whether the run ends itself on the boss kill (stop_on boss_killed or boss_killed_or_death).
func (b Budget) StopsOnBoss() bool {
	return b.StopOn == StopOnBossKilled || b.StopOn == StopOnBossKilledOrDeath
}

// IsOfficial reports whether a scenario id is a certification row.
func IsOfficial(id string) bool { return strings.HasPrefix(id, OfficialPrefix) }

// StopGrace is the grace after the kill line in virtual seconds.
func (b Budget) StopGrace() int {
	if b.StopGraceS > 0 {
		return b.StopGraceS
	}
	return DefaultStopGraceS
}

// LevelAssert is the row's first level_at_least assertion that has a min.
func (s Scenario) LevelAssert() (Assert, bool) {
	for _, a := range s.Assert {
		if a.Kind == ALevelAtLeast && a.Min > 0 {
			return a, true
		}
	}
	return Assert{}, false
}

// BossAssert is the row's first boss_killed assertion.
func (s Scenario) BossAssert() (Assert, bool) {
	for _, a := range s.Assert {
		if a.Kind == ABossKilled {
			return a, true
		}
	}
	return Assert{}, false
}

func (s Scenario) validateOfficial() error {
	at := "scenario " + s.ID
	if err := s.Budget.validateStall(at); err != nil {
		return err
	}
	if w := s.Witness; w != nil && (w.Commit == "") == (w.Arm == "") {
		return fmt.Errorf("%s: witness needs exactly one of commit or arm", at)
	}
	if s.Budget.StopOn != "" && s.Budget.StopOn != StopOnBossKilled && s.Budget.StopOn != StopOnBossKilledOrDeath && s.Budget.StopOn != StopOnLevel {
		return fmt.Errorf("%s: budget.stop_on %q (want %s, %s or %s)", at, s.Budget.StopOn, StopOnBossKilled, StopOnBossKilledOrDeath, StopOnLevel)
	}
	if s.Budget.StopOn == StopOnLevel {
		if _, ok := s.LevelAssert(); !ok {
			return fmt.Errorf("%s: budget.stop_on level_at_least needs a level_at_least assertion with min", at)
		}
		if s.Budget.StopGraceS != 0 {
			return fmt.Errorf("%s: budget.stop_grace_s is for boss_killed only (a level stop is immediate)", at)
		}
		if IsOfficial(s.ID) {
			return fmt.Errorf("%s: an official row ends on boss_killed", at)
		}
		return nil
	}
	if s.Budget.StopGraceS < 0 || s.Budget.StopGraceS > MaxStopGraceS || s.Budget.StopGraceS > 0 && s.Budget.StopOn == "" {
		return fmt.Errorf("%s: budget.stop_grace_s %d (0 to %d, and only with stop_on)", at, s.Budget.StopGraceS, MaxStopGraceS)
	}
	boss, hasBoss := s.BossAssert()
	if s.Budget.StopOn == StopOnBossKilled && !hasBoss {
		return fmt.Errorf("%s: budget.stop_on boss_killed needs a boss_killed assertion", at)
	}
	if s.Budget.StopOn == StopOnBossKilledOrDeath {
		if !hasBoss {
			return fmt.Errorf("%s: budget.stop_on %s needs a boss_killed assertion", at, StopOnBossKilledOrDeath)
		}
		if s.Pre.FromSave == "" {
			return fmt.Errorf("%s: budget.stop_on %s needs pre.from_save (one fight from a saved hero)", at, StopOnBossKilledOrDeath)
		}
		if IsOfficial(s.ID) {
			return fmt.Errorf("%s: an official row ends on boss_killed", at)
		}
	}
	if !IsOfficial(s.ID) || s.Pending() {
		return nil
	}
	switch {
	case s.Budget.StopOn != StopOnBossKilled:
		return fmt.Errorf("%s: an official row needs budget.stop_on boss_killed (the run ends itself, no hand stop)", at)
	case s.Pre.GearTier == "":
		return fmt.Errorf("%s: an official row is a kit run: pre.gear_tier", at)
	case s.Pre.FromSave == "" && !(s.Pre.HeroProfile == HeroPlayed && s.Pre.Level > 0 && s.Pre.Start == StartTown):
		// the from-town form (card officialtown): a fresh played hero at the gate level, SETUP-equipped, started in town
		return fmt.Errorf("%s: an official row stages a clone (pre.from_save) or declares a from-town played hero (hero_profile played, pre.level, pre.start town)", at)
	}
	if _, ok := BossQuests()[strings.ToLower(boss.Code)]; !ok {
		return fmt.Errorf("%s: no quest word known for boss %q (internal/scenario/bossquests.json)", at, boss.Code)
	}
	noWrites := false
	for _, a := range s.Assert {
		noWrites = noWrites || a.Kind == ANoWrites
	}
	if !noWrites {
		return fmt.Errorf("%s: an official row asserts no_writes (the CRUTCH RULE line)", at)
	}
	return nil
}

// CheckOfficialFile refuses an official id outside official.json (the guard keys on the id, so the file is the one place).
func CheckOfficialFile(id, path string) error {
	if IsOfficial(id) && filepath.Base(path) != OfficialFile {
		return fmt.Errorf("scenario %s: official rows live in %s only (found in %s)", id, OfficialFile, filepath.Base(path))
	}
	return nil
}

// WitnessReport lists the rows that carry no witness (report-only: no CI failure yet). A pending row is not listed.
func WitnessReport(scs []Scenario) (with, without []string) {
	for _, s := range scs {
		switch {
		case s.Pending():
		case s.Witness != nil:
			with = append(with, s.ID)
		default:
			without = append(without, s.ID)
		}
	}
	sort.Strings(with)
	sort.Strings(without)
	return with, without
}

// TargetsDone lists the targets of the row's quest_bits (set) and boss_killed assertions that the quest words already
// meet: running the row would measure nothing (finding 4). A boss with no table row is returned in unknown.
func TargetsDone(asserts []Assert, quests map[int]uint16) (done, unknown []string) {
	bosses := BossQuests()
	for _, a := range asserts {
		switch a.Kind {
		case AQuestBits:
			if a.Set != 0 && quests[a.Record]&a.Set == a.Set && (a.SetAny == 0 || quests[a.Record]&a.SetAny != 0) {
				done = append(done, fmt.Sprintf("quest record %d already has bits 0x%x", a.Record, a.Set))
			} else if a.Set == 0 && a.SetAny != 0 && quests[a.Record]&a.SetAny != 0 {
				done = append(done, fmt.Sprintf("quest record %d already has one of bits 0x%x", a.Record, a.SetAny))
			}
		case ABossKilled:
			b, ok := bosses[strings.ToLower(a.Code)]
			switch {
			case !ok:
				unknown = append(unknown, a.Code)
			case quests[b.Record]&b.DoneMask == b.DoneMask:
				done = append(done, fmt.Sprintf("boss %s: quest record %d already done (0x%x)", a.Code, b.Record, quests[b.Record]))
			}
		}
	}
	return done, unknown
}

// TargetDoneReason is the BLOCKED text of a clone that already meets the target.
func TargetDoneReason(done []string) string {
	return "target already done in the clone: " + strings.Join(done, "; ") + " (the seed is not spent)"
}

// OfficialRecord is what a result under the official rules carries (finding 3 c, finding 6): the label, the runner's own
// verdict and everything that must be equal between runs to compare them.
type OfficialRecord struct {
	Label   string `json:"label"`
	Why     string `json:"why,omitempty"` // guard failures that made the label EXPLORATORY
	Verdict string `json:"verdict"`       // the runner's word: GREEN, RED, VOID or BLOCKED
	// SeedSpent is true only for GREEN and RED: a VOID or BLOCKED run leaves the seed fresh.
	SeedSpent    bool   `json:"seed_spent"`
	SeedRegister string `json:"seed_register,omitempty"` // held-out, held-out-spent or exploratory
	CodeCommit   string `json:"code_commit,omitempty"`   // the repo commit the row and the runner came from
	CodeOnMain   bool   `json:"code_on_main"`
	BotSHA256    string `json:"bot_sha256,omitempty"`
	BotCommit    string `json:"bot_commit,omitempty"`
	D2DSHA256    string `json:"d2d_sha256,omitempty"`
	EngineCommit string `json:"engine_commit,omitempty"` // the fork commit of the d2d build (D2D_ENGINE_COMMIT)
	GameData     string `json:"game_data,omitempty"`     // the game data version (D2D_DATA_VERSION)
	RowSHA256    string `json:"row_sha256,omitempty"`
	Kit          string `json:"kit,omitempty"`
	// Host and clock (finding 6): load before and after, the speed-up (virtual seconds per wall second) and the slots busy.
	LoadStart float64      `json:"load_start"`
	LoadEnd   float64      `json:"load_end"`
	Speedup   float64      `json:"speedup,omitempty"`
	Parallel  int          `json:"parallel,omitempty"`
	StoppedOn string       `json:"stopped_on,omitempty"` // "boss_killed + 90 s" when the run ended itself
	Entry     *EntryRecord `json:"entry,omitempty"`
}

// EntryRecord is the hero's entry state as the runner read it (finding 2).
type EntryRecord struct {
	Clvl       int    `json:"clvl"`
	GoldBefore int    `json:"gold_before"`
	GoldAfter  int    `json:"gold_after"`
	Merc       bool   `json:"merc"`
	Tier       string `json:"tier"`
}

var (
	bossRunLine = regexp.MustCompile(`"msg":"boss run"`)
	bossFields  = regexp.MustCompile(`"boss":"([^"]*)"`)
)

// BossDecision reports whether the bot log shows a decision for the boss: a `boss run` line naming it (killed true or
// false) or a kill line. A run without one never reached the measured event.
func BossDecision(botLog []byte, boss string) bool {
	for _, l := range bytes.Split(botLog, []byte{'\n'}) {
		if bossRunLine.Match(l) {
			if m := bossFields.FindSubmatch(l); m != nil && strings.EqualFold(string(m[1]), boss) {
				return true
			}
		}
		if IsBossDeathLine(l, boss) {
			return true
		}
	}
	return false
}

// IsBossDeathLine reports whether a bot log line (JSON) records the death of boss: the hero's `combat kill` line or the
// observer's `killtime` line, which follows the monster table and so also sees deaths by minions, a mercenary, traps or damage
// over time. In a solo game any death of the target monster counts as our kill (owner 2026-12-07); the killer is not looked at
// and no class is special-cased. Another monster's line never counts.
func IsBossDeathLine(l []byte, boss string) bool {
	if !bytes.Contains(l, []byte(`"monster"`)) {
		return false
	}
	var v struct {
		Msg     string `json:"msg"`
		Monster string `json:"monster"`
	}
	if json.Unmarshal(l, &v) != nil {
		return false
	}
	return (v.Msg == "combat kill" || v.Msg == "killtime") && strings.EqualFold(v.Monster, boss)
}

// KillPathBoard and KillPathLeveler are the path values of a boss kill line (docs/journal.md, internal/attempt).
const (
	KillPathBoard   = "board"
	KillPathLeveler = "leveler"
)

// BossKillPath says how the bot log shows the boss dying: "board" when a boss run line of it says killed=true or a kill line
// carries path=board, "leveler" when only kill lines with path=leveler name it (the leveler's plain clear met the boss; it is
// labelled and never counts for an official result), "" when the log shows no labelled kill (also every log recorded before
// the field existed, which keeps its old reading).
func BossKillPath(botLog []byte, boss string) string {
	var leveler bool
	for _, l := range bytes.Split(botLog, []byte{'\n'}) {
		if !bytes.Contains(l, []byte(`"boss`)) && !bytes.Contains(l, []byte(`"monster`)) {
			continue
		}
		var v struct {
			Msg     string `json:"msg"`
			Boss    any    `json:"boss"`
			Monster string `json:"monster"`
			Killed  any    `json:"killed"`
			Path    string `json:"path"`
		}
		if json.Unmarshal(l, &v) != nil {
			continue
		}
		switch v.Msg {
		case "boss run":
			if b, _ := v.Boss.(string); strings.EqualFold(b, boss) && v.Killed == true {
				return KillPathBoard
			}
		case "combat kill":
			if !strings.EqualFold(v.Monster, boss) {
				continue
			}
			switch v.Path {
			case KillPathBoard:
				return KillPathBoard
			case KillPathLeveler:
				leveler = true
			}
		}
	}
	if leveler {
		return KillPathLeveler
	}
	return ""
}

// ClassifyMeasured applies decision 5 (virtual-minute budgets, VOID against FAIL) to the result of a row that has a measured
// event (budget.stop_on). BLOCKED because the run ended or never started (a wall cap, a signal, a harness stop, an aborted
// start) becomes VOID, except a preflight refusal, which stays BLOCKED. A RED whose only failed assertion is the boss kill,
// with no boss decision in the log, becomes VOID: the bot never fought, so it did not fail the fight. A failed no_writes is
// RED whatever else happened. GREEN is kept, except a GREEN whose boss kill came from the leveler's plain clear (path=leveler
// and no board boss run killed it): that is VOID, the measured event was not the board's. The reason keeps the original text.
func ClassifyMeasured(res Result, s Scenario, botLog []byte) Result {
	if s.Budget.StopOn == "" {
		return res
	}
	if s.Budget.StopOn == StopOnLevel { // no boss: a blocked run is VOID, a RED (level not reached by the cap) is a censored data point
		if res.Status == Blocked && res.Cause != CausePreflight {
			res.Status, res.Reason = Void, fmt.Sprintf("no measured event at game minute %.0f: %s", res.VirtualMin, res.Reason)
		}
		return res
	}
	boss, _ := s.BossAssert()
	switch res.Status {
	case Green:
		if BossKillPath(botLog, boss.Code) == KillPathLeveler {
			why := fmt.Sprintf("%s was killed by the leveler's plain clear (path=leveler), not a board boss run: it does not count", boss.Code)
			if res.Reason != "" {
				why += " (" + res.Reason + ")"
			}
			res.Status, res.Reason = Void, why
		}
	case Blocked:
		if res.Cause == CausePreflight {
			return res
		}
		res.Status, res.Reason = Void, fmt.Sprintf("no measured event at game minute %.0f: %s", res.VirtualMin, res.Reason)
	case Red:
		kill, other := false, false
		for _, a := range res.Asserts {
			if a.OK || a.Unobserved {
				continue
			}
			if a.Kind == ABossKilled {
				kill = true
			} else {
				other = true
			}
		}
		if kill && !other && !BossDecision(botLog, boss.Code) {
			res.Status, res.Reason = Void, fmt.Sprintf("no boss decision for %s in %.0f game minutes (the bot never fought): %s", boss.Code, res.VirtualMin, res.Reason)
		}
	}
	return res
}

// EntryCheck is the entry-state rule of a tier plan (finding 2): the clone's level against the tier's entry level plus margin.
// An empty answer means the clone may enter. Gold above gold_max is not a refusal here: the runner writes it down and reads
// it back (a purse still above the cap after the write is a refusal).
func (p GearPlan) EntryCheck(clvl int, merc bool) []string {
	e, label := p.Entry, p.Label
	if e == nil {
		return []string{fmt.Sprintf("gear tier %s has no entry state in data/gearTiers (an official run needs one)", label)}
	}
	var out []string
	if clvl > e.Clvl+e.ClvlMargin {
		out = append(out, fmt.Sprintf("the clone is clvl %d, the %s entry is clvl %d (+%d margin): it would enter the boss segment above the gate", clvl, label, e.Clvl, e.ClvlMargin))
	}
	if e.Merc == "off" && merc {
		out = append(out, fmt.Sprintf("the clone has a merc, the %s entry says merc off", label))
	}
	if e.Merc == "on" && !merc {
		out = append(out, fmt.Sprintf("the clone has no merc, the %s entry says merc on", label))
	}
	return out
}

// GoldTarget is the purse the entry state allows given the clone's: the smaller of the two.
func (e GearEntry) GoldTarget(have int) int { return min(have, e.GoldMax) }

// StalledPrefix starts the Reason of a run the stall stop ended (verdict RED); the state signature "state|step|area" follows.
const StalledPrefix = "stalled: "

// StallSignalNames are the values budget.stall_signals accepts.
var StallSignalNames = []string{"xp", "kills", "gold", "area"}

func (b Budget) validateStall(at string) error {
	if b.StallLines < 0 || b.StallLines > 100000 {
		return fmt.Errorf("%s: budget.stall_lines %d (0 is off, at most 100000)", at, b.StallLines)
	}
	if b.StallSignals != "" && b.StallLines == 0 {
		return fmt.Errorf("%s: budget.stall_signals needs stall_lines", at)
	}
	for _, sg := range b.StallSignalList() {
		if !slices.Contains(StallSignalNames, sg) {
			return fmt.Errorf("%s: budget.stall_signals %q (want one of %s)", at, sg, strings.Join(StallSignalNames, ", "))
		}
	}
	return nil
}

// StallSignalList is StallSignals split at commas; nil means the default (xp).
func (b Budget) StallSignalList() []string {
	if b.StallSignals == "" {
		return nil
	}
	return strings.Split(b.StallSignals, ",")
}
