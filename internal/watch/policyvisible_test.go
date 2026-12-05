package watch

import "testing"

// The launch sheet is capped: six rows and one dial, at most three options each (owner decision 2026-12-05).
func TestPolicyVisibleCap(t *testing.T) {
	if len(policyVisible) != 7 {
		t.Fatalf("want six rows and one dial, got %d", len(policyVisible))
	}
	for i, r := range policyVisible {
		if len(r.Options) == 0 || len(r.Options) > 3 {
			t.Errorf("%s: %d options", r.ID, len(r.Options))
		}
		if i == 6 && r.ID != "stance" {
			t.Errorf("the dial is stance, got %s", r.ID)
		}
	}
}

// Both builds see the same capped sheet.
func TestPolicyViewIsCapped(t *testing.T) {
	for _, b := range []string{"sorceress", "paladin"} {
		p := newPolRig(t, b, true).sheet
		v, err := p.View()
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Rows) != 7 || !v.Rows[6].Dial || v.Rows[6].ID != "stance" {
			t.Errorf("%s: rows %d", b, len(v.Rows))
		}
		for _, r := range v.Rows {
			if len(r.Options) > 3 {
				t.Errorf("%s/%s: %d options on the page", b, r.ID, len(r.Options))
			}
		}
	}
}
