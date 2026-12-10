package charsel

import (
	"strings"

	"d2lod-bot/internal/plandata"
)

// planTable resolves the optional plan of a new hero: a catalogue build id of the chosen class (it returns the build's
// default plan table) or an order id, a plan table of one of the class's builds (a community order from GET /api/plans;
// it returns that table itself). "" is no plan. An unknown id or one of another class is a plain 400 naming it.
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
		ob, oerr := cat.BuildForTable(plan)
		if oerr != nil {
			return "", no(400, "bad_plan", "there is no plan named "+plan)
		}
		if !strings.EqualFold(ob.Class, cl.ID) {
			return "", no(400, "bad_plan", "the order "+plan+" is for the "+ob.Class+", not the "+cl.Name)
		}
		if _, verr := ob.Variant(plan); verr != nil {
			return "", no(400, "bad_plan", "there is no plan named "+plan)
		}
		return plan, nil
	}
	if !strings.EqualFold(b.Class, cl.ID) {
		return "", no(400, "bad_plan", "the plan "+b.Name+" is for the "+b.Class+", not the "+cl.Name)
	}
	return b.DefaultVariant, nil
}
