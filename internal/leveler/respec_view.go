package leveler

import (
	"fmt"
	"strings"
)

// EffectiveRows returns the rows the hero really walks when src has an enabled respec step for difficulty ("" means
// normal): the source rows below the step's AtClvl, then the table after the reset (RespecStep.After). reset is the
// index of the pool row, the first row whose skill points are the whole re-spent allocation (rows before it were
// refunded); -1 and src.Rows unchanged when no enabled step applies. Pure; load fetches the target by name.
func EffectiveRows(src *Build, difficulty string, load func(name string) (*Build, error)) (rows []Row, reset int, err error) {
	if difficulty == "" {
		difficulty = "normal"
	}
	for _, st := range src.RespecSteps {
		if !st.Enabled || st.Difficulty != difficulty {
			continue
		}
		to, err := load(st.To)
		if err != nil {
			return nil, -1, err
		}
		after, err := st.After(to, src.Class)
		if err != nil {
			return nil, -1, err
		}
		for _, r := range src.Rows {
			if r.Clvl < st.AtClvl {
				rows = append(rows, r)
			}
		}
		return append(rows, after.Rows...), len(rows), nil
	}
	return src.Rows, -1, nil
}

// RespecNote is the line plan export carries for an enabled respec step: the exported rows are the source table only,
// the respec is a game event the build file cannot express.
func RespecNote(s RespecStep) string {
	return fmt.Sprintf("a free respec at Akara happens at clvl %d (%s) to target %s; the exported rows follow the source table only, the target's rows are not included", s.AtClvl, s.Difficulty, s.To)
}

// RespecNotes lists RespecNote for every enabled step of b (none for a build without one).
func RespecNotes(b *Build) []string {
	var out []string
	for _, s := range b.RespecSteps {
		if s.Enabled {
			out = append(out, RespecNote(s))
		}
	}
	return out
}

// RespecAskText is the Needs-you row for a due respec the hero may not take on its own (RespecDecision.Ask, design
// 3.5): locked and autoSpend are what the caller read. It says what is missing and what to do, never that the respec
// happened. Pure; the caller decides where the row is shown.
func RespecAskText(s RespecStep, locked, autoSpend bool) (title, detail string) {
	var missing []string
	if !locked {
		missing = append(missing, "the build is not locked yet")
	}
	if !autoSpend {
		missing = append(missing, "Auto-spend is off")
	}
	title = fmt.Sprintf("Free respec ready at clvl %d", s.AtClvl)
	detail = fmt.Sprintf("Akara's free reset is unused and the hero is at the planned respec point (to %s). It runs by itself only with a locked build and Auto-spend on, but %s. Lock the build and turn Auto-spend on, or spend the points yourself.",
		s.To, strings.Join(missing, " and "))
	if len(missing) == 0 {
		detail = fmt.Sprintf("Akara's free reset is unused and the hero is at the planned respec point (to %s).", s.To)
	}
	return title, detail
}
