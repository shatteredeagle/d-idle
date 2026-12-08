package watch

import (
	"encoding/json"
	"testing"

	"d2lod-bot/internal/plandata"
)

// /api/hero carries the additive plan block: absent without a source or table, named by the catalogue build otherwise.
func TestHeroPlanBlock(t *testing.T) {
	for _, c := range []struct{ build, table, name string }{
		{"paladin", "paladin-normal30-v2", "Paladin Hammerdin"},
		{"sorceress", "sorceress_normal30", "Sorceress Blizzard"},
	} {
		r := newRig(t, c.build)
		var raw map[string]json.RawMessage
		r.get(HeroRoute, &raw)
		if _, ok := raw["plan"]; ok {
			t.Errorf("%s: plan without a source", c.build)
		}
		r.sim.Hub.SetPlanSource(func() string { return "" })
		r.get(HeroRoute, &raw)
		if _, ok := raw["plan"]; ok {
			t.Errorf("%s: plan without a table", c.build)
		}
		r.sim.Hub.SetPlanSource(func() string { return c.table })
		var v HeroView
		r.get(HeroRoute, &v)
		if v.Plan == nil || v.Plan.Name != c.name || v.Plan.Style == "" || v.Plan.Proof != "" {
			t.Errorf("%s: plan %+v", c.build, v.Plan)
		}
	}
}

func TestPlanForTableClassMismatchAndStyles(t *testing.T) {
	if p := PlanForTable("sorceress_normal30", "Paladin"); p != nil {
		t.Errorf("table of another class named the plan: %+v", p)
	}
	if PlanForTable("no-such-table", "") != nil {
		t.Error("unknown table gave a plan")
	}
	doc, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range doc.Builds {
		if b.PlayStyle == "" {
			t.Errorf("build %s has no playStyle", b.ID)
		}
	}
}
