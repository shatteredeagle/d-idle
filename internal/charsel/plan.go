package charsel

import (
	"strings"

	"d2lod-bot/internal/plandata"
)

// planTable resolves the optional plan of a new hero: a catalogue build id of the chosen class. It returns the build's
// default plan table ("" for no plan). An unknown id or a build of another class is a plain 400 naming it.
func planTable(cl Class, plan string) (string, *Refusal) {
	plan = strings.TrimSpace(plan)
	if plan == "" {
		return "", nil
	}
	cat, err := plandata.Catalog()
	if err != nil {
		return "", no(500, "plan_failed", "the plan catalogue is not available")
	}
	b, err := cat.Build(plan)
	if err != nil {
		return "", no(400, "bad_plan", "there is no plan named "+plan)
	}
	if !strings.EqualFold(b.Class, cl.ID) {
		return "", no(400, "bad_plan", "the plan "+b.Name+" is for the "+b.Class+", not the "+cl.Name)
	}
	return b.DefaultVariant, nil
}
