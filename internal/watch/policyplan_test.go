package watch

import "testing"

// The Policy page plan card names the build that owns the hero's plan table and shows its play style, not the class's
// first catalogue build (card setupwire).
func TestPolicyPlanCardFollowsTable(t *testing.T) {
	for _, c := range []struct{ class, table, name, style string }{
		{"paladin", "paladin-normal30-v2", "Paladin Hammerdin", "Fights up close with hammers that circle the hero."},
		{"sorceress", "sorceress_normal30", "Sorceress Blizzard", ""},
	} {
		r := newPolRig(t, c.class, false)
		table := c.table
		r.sheet.SetPlanTable(func() string { return table })
		v, err := r.sheet.View()
		if err != nil {
			t.Fatal(err)
		}
		if v.Plan == nil || v.Plan.Name != c.name || v.Plan.Style == "" || (c.style != "" && v.Plan.Style != c.style) {
			t.Errorf("%s: plan card %+v", c.class, v.Plan)
		}
		if want := "Proof: written for this class, not yet measured on a played hero."; v.Plan != nil && v.Plan.Proof != want {
			t.Errorf("%s: proof %q", c.class, v.Plan.Proof)
		}
		table = "no-such-table"
		if v, _ = r.sheet.View(); v.Plan != nil {
			t.Errorf("%s: unknown table still shows %+v", c.class, v.Plan)
		}
		table = map[string]string{"paladin": "sorceress_normal30", "sorceress": "paladin-normal30-v2"}[c.class]
		if v, _ = r.sheet.View(); v.Plan != nil {
			t.Errorf("%s: a table of another class named %+v", c.class, v.Plan)
		}
	}
}
