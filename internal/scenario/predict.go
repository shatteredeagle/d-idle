package scenario

import (
	"fmt"
	"strings"
)

// NeedsRuntime lists the basis facts no offline check can know: the runner's verdict, a registered seed, a clean tree on
// origin/main, and (for a declared kit) the worn-set confirmation. A prediction assumes them true and says so.
var NeedsRuntime = []string{"runner judgment", "seed_registered", "tree_clean", "on_main", "worn_start_ok"}

// Prediction is the best label a row can reach given only its data.
type Prediction struct {
	Class string
	Best  string // Earned, Verified from gate, Verified or Unverified
	Why   string // what blocks the next tier ("" for Earned)
}

// labelRank orders the display labels; Verified from gate sits below strict Verified (docs/process/run-labels.md).
func labelRank(l string) int {
	switch l {
	case RunEarned:
		return 3
	case RunVerified:
		return 2
	case RunVerifiedFromGate:
		return 1
	}
	return 0
}

// PredictLabel computes the best label of one row and class with the same RunLabelOf the runner uses: it builds the row's
// setup tags, hands RunLabelOf a result that is clean in every runtime fact (NeedsRuntime), and takes the knobs from the
// row's trigger. Env overrides at run time (D2SCEN_KNOBS) are runtime too and not seen here.
func PredictLabel(s Scenario, class string, seed int64) (Prediction, error) {
	su, err := BuildSetup(s, class, seed)
	if err != nil {
		return Prediction{}, err
	}
	b := &RunBasis{
		GearDecisions:  KnobOn(s.Trigger.Knobs, KnobGearDecisions, true),
		GearScore:      KnobOn(s.Trigger.Knobs, KnobGearScore, false),
		SeedRegistered: true, TreeClean: true, OnMain: true,
	}
	worn := true
	r := Result{Run: Run{ID: s.ID, Class: class, Seed: seed}, Status: Green, Tags: su.Tags, Basis: b, WornStartOK: &worn,
		State: &State{Version: StateVersion, Source: "d2d"}}
	label, why := RunLabelOf(r)
	return Prediction{Class: class, Best: label, Why: why}, nil
}

// CheckExpectLabel fails when the row declares a label higher than its best case. An unknown label word is an error too.
func CheckExpectLabel(s Scenario) error {
	if s.ExpectLabel == "" {
		return nil
	}
	switch s.ExpectLabel {
	case RunEarned, RunVerified, RunVerifiedFromGate, RunUnverified:
	default:
		return fmt.Errorf("scenario %s: expect_label %q is not one of Earned, Verified, Verified from gate, Unverified", s.ID, s.ExpectLabel)
	}
	var bad []string
	for _, c := range s.Matrix.Classes {
		p, err := PredictLabel(s, c, s.Matrix.Seeds[0])
		if err != nil {
			return err
		}
		if labelRank(p.Best) < labelRank(s.ExpectLabel) {
			bad = append(bad, fmt.Sprintf("%s reaches only %s (%s)", c, p.Best, p.Why))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("scenario %s declares expect_label %s but %s", s.ID, s.ExpectLabel, strings.Join(bad, "; "))
	}
	return nil
}
