package leveler

import (
	"errors"
	"fmt"
	"strings"
)

// The free Akara respec (docs/design/respec-2026-11-30.md, slice 1: data and planner only, no game driver).
// One token per difficulty (Den of Evil reward), a step never moves to another difficulty's token (D2), the step is
// data per build (D1 narrow: fixed difficulty, `to`, pool, stats) and acts only on a locked build with Auto-spend on (D4).

var (
	// ErrRespecBoth: a file carries both `respec` and `respec_steps`.
	ErrRespecBoth = errors.New("leveler: build has both respec and respec_steps")
	// ErrRespecDuplicate: two steps for one difficulty.
	ErrRespecDuplicate = errors.New("leveler: two respec steps for one difficulty")
	// ErrRespecBad: a respec step that cannot work (unknown difficulty, no target, empty or negative pool).
	ErrRespecBad = errors.New("leveler: bad respec step")
)

// Difficulties in play order. A `first` difficulty (token of whichever difficulty the hero is in) is not supported in
// slice 1: no shipped build needs it, and its per-step state is not designed yet.
var respecDifficulties = []string{"normal", "nightmare", "hell"}

func difficultyRank(d string) int {
	for i, n := range respecDifficulties {
		if n == d {
			return i
		}
	}
	return -1
}

// RespecStep is one free respec of a build. After the reset at AtClvl the hero follows table To: Pool (level points,
// skills.txt names) and Stats (base points above the class start, per attribute) are what it owns once the re-spend
// is done; the rows of To after AtClvl follow.
type RespecStep struct {
	Difficulty string
	AtClvl     int
	To         string
	Pool       []SkillPts
	Stats      [numAttr]int
	// Enabled is the per-build switch (D3, ships on): only an explicit true acts, an absent key never does.
	Enabled bool
	Why     string
	// Refund is "both" (the game's Akara reset, the default), "skills" or "stats". Only "both" is game behaviour; the other two exist
	// only through the fork's `debug respec` verb and the Akara dialog can never do them (docs/respec-driver.md).
	Refund string
	// WhenOwned are items the hero must own (>= count) besides reaching AtClvl; empty means level only (respecwhen.go).
	WhenOwned []GearNeed
}

// Refund scopes of a respec step.
const (
	RefundBoth   = "both"
	RefundSkills = "skills"
	RefundStats  = "stats"
)

// GameBehaviour says whether the step is the game's own reset (refund both).
func (s RespecStep) GameBehaviour() bool { return s.Refund == RefundBoth }

// parseRespec fills out.Respec, out.RespecPool (the old documentation shape, unchanged) and out.RespecSteps.
func parseRespec(rb *rawBuild, out *Build) error {
	if rb.Respec != nil && len(rb.RespecSteps) > 0 {
		return fmt.Errorf("build %s: %w", rb.Build, ErrRespecBoth)
	}
	// A step with a target lives only in RespecSteps: Respec/RespecPool describe an in-path respec (one table, rows
	// after the reset continue the same table), which is not what `to` means (buildfile.CheckTable reads them so).
	if rb.Respec != nil && rb.Respec.To == "" {
		out.Respec = rb.Respec.AtClvl
		for _, s := range rb.Respec.Pool {
			out.RespecPool = append(out.RespecPool, SkillPts{Skill: s.Skill, Points: s.Points})
		}
	}
	raws := rb.RespecSteps
	if rb.Respec != nil {
		raws = []rawRespec{*rb.Respec}
	}
	seen := map[string]bool{}
	for i, r := range raws {
		if r.To == "" {
			if len(rb.RespecSteps) > 0 {
				return fmt.Errorf("build %s: respec_steps[%d] has no `to`: %w", rb.Build, i, ErrRespecBad)
			}
			continue // old shape: a documented pool the planner ignores
		}
		st, err := r.step()
		if err != nil {
			return fmt.Errorf("build %s: %w", rb.Build, err)
		}
		if seen[st.Difficulty] {
			return fmt.Errorf("build %s: difficulty %s: %w", rb.Build, st.Difficulty, ErrRespecDuplicate)
		}
		seen[st.Difficulty] = true
		out.RespecSteps = append(out.RespecSteps, st)
	}
	return nil
}

func (r rawRespec) step() (RespecStep, error) {
	st := RespecStep{Difficulty: strings.ToLower(r.Difficulty), AtClvl: r.AtClvl, To: r.To, Enabled: r.Enabled != nil && *r.Enabled, Why: r.Why, Refund: strings.ToLower(r.Refund)}
	switch st.Refund {
	case "":
		st.Refund = RefundBoth
	case RefundBoth, RefundSkills, RefundStats:
	default:
		return st, fmt.Errorf("respec to %s: refund %q (want both, skills or stats): %w", r.To, r.Refund, ErrRespecBad)
	}
	if st.Difficulty == "" {
		st.Difficulty = "normal"
	}
	if difficultyRank(st.Difficulty) < 0 {
		return st, fmt.Errorf("respec to %s: difficulty %q (want normal, nightmare or hell): %w", r.To, r.Difficulty, ErrRespecBad)
	}
	if st.AtClvl < 2 {
		return st, fmt.Errorf("respec to %s: at_clvl %d: %w", r.To, st.AtClvl, ErrRespecBad)
	}
	var gerr error
	if st.WhenOwned, gerr = parseGearNeeds(r.WhenOwned); gerr != nil {
		return st, fmt.Errorf("respec to %s: %w", r.To, gerr)
	}
	st.Stats = [numAttr]int{r.Stats.Strength, r.Stats.Dexterity, r.Stats.Vitality, r.Stats.Energy}
	for _, v := range st.Stats {
		if v < 0 {
			return st, fmt.Errorf("respec to %s: negative stat points: %w", r.To, ErrRespecBad)
		}
	}
	for _, s := range r.Pool {
		if s.Skill == "" || s.Points <= 0 {
			return st, fmt.Errorf("respec to %s: pool entry %q x%d: %w", r.To, s.Skill, s.Points, ErrRespecBad)
		}
		st.Pool = append(st.Pool, SkillPts{Skill: s.Skill, Points: s.Points})
	}
	if st.Enabled && len(st.Pool) == 0 {
		return st, fmt.Errorf("respec to %s: enabled without a respend_pool: %w", r.To, ErrRespecBad)
	}
	return st, nil
}

// Free-respec status of one difficulty in the hero file (`freeRespecs`); empty means unused.
const (
	RespecUnused = ""
	RespecDone   = "done"
	RespecMissed = "missed"
)

// RespecState is what the planner needs to decide, all read by the caller (memory, hero file, config).
type RespecState struct {
	Clvl       int
	Difficulty string // the active difficulty
	// TokenOpen: quest word 41 of the ACTIVE difficulty reads open (design 3.1). Never infer it from the clvl.
	TokenOpen bool
	// Status per difficulty from the hero file; a missing key is unused.
	Status map[string]string
	// Locked and AutoSpend: the hero follows a locked build with Auto-spend on (D4).
	Locked, AutoSpend bool
	// Owned counts items the hero holds (stash, inventory, worn) by lower-case key, for steps with when_owned.
	Owned map[string]int
}

// RespecDecision is the planner's answer for one town arrival.
type RespecDecision struct {
	// Step is the respec to run now, nil when none.
	Step *RespecStep
	// Missed are due steps whose difficulty has passed unused (D2: never go back, never moved to another token).
	Missed []RespecStep
	// Ask: a step is due and the token is open but the agency rule (locked build, Auto-spend on) is not met; the caller
	// raises a Needs-you question instead of acting (design 3.5).
	Ask bool
	// Due is the step behind Ask (nil otherwise), for the Needs-you text (RespecAskText).
	Due *RespecStep
	// Why is a short reason when Step is nil (empty when nothing is configured).
	Why string
}

// NextRespec decides whether the hero should respec now. It is pure: no game, no clock.
func (b *Build) NextRespec(st RespecState) RespecDecision {
	var d RespecDecision
	cur := difficultyRank(strings.ToLower(st.Difficulty))
	if len(b.RespecSteps) > 0 && cur < 0 {
		d.Why = fmt.Sprintf("unknown difficulty %q", st.Difficulty)
		return d
	}
	for i := range b.RespecSteps {
		s := b.RespecSteps[i]
		if !s.Enabled || st.Status[s.Difficulty] != RespecUnused {
			continue
		}
		rank := difficultyRank(s.Difficulty)
		if rank < cur {
			d.Missed = append(d.Missed, s)
			continue
		}
		if rank > cur {
			continue
		}
		if due, _ := RespecDue(s, st.Clvl, st.Owned); !due {
			continue
		}
		switch {
		case !st.TokenOpen:
			d.Why = "token not open"
		case !st.Locked || !st.AutoSpend:
			d.Why, d.Ask, d.Due = "needs a locked build with Auto-spend on", true, &b.RespecSteps[i]
		default:
			d.Step = &b.RespecSteps[i]
			d.Why = ""
		}
		return d
	}
	return d
}

// After returns the table the hero follows from the respec on: one row at AtClvl with Pool and Stats, then the rows of
// `to` after AtClvl. The quest-tagged points `to` holds up to AtClvl are carried into that row (Plan buys a tagged
// point only while the quest points exist, so a quest not done yet does not shift the later rows), which makes Pool
// level points only: AtClvl-1 in total.
func (s RespecStep) After(to *Build, class string) (*Build, error) {
	if to == nil || to.Name == "" {
		return nil, fmt.Errorf("leveler: respec target %q not loaded: %w", s.To, ErrRespecBad)
	}
	if to.Class != class {
		return nil, fmt.Errorf("%w: respec target %q is for %s, hero is a %s", ErrWrongClass, to.Name, to.Class, class)
	}
	if last := to.Rows[len(to.Rows)-1].Clvl; last < s.AtClvl {
		return nil, fmt.Errorf("leveler: respec target %q ends at clvl %d, before %d: %w", to.Name, last, s.AtClvl, ErrRespecBad)
	}
	row := Row{Clvl: s.AtClvl, Attr: s.Stats, Skills: append([]SkillPts(nil), s.Pool...)}
	var rest []Row
	for _, r := range to.Rows {
		for _, sp := range r.Skills {
			if r.Clvl <= s.AtClvl && sp.Quest != "" {
				row.Skills = append(row.Skills, sp)
			}
		}
		if r.Clvl > s.AtClvl {
			rest = append(rest, r)
		}
	}
	out := *to
	out.Rows = append([]Row{row}, rest...)
	out.RespecSteps, out.Respec, out.RespecPool = nil, 0, nil
	return &out, nil
}
