package delivery

import "testing"

func TestAttackWhen(t *testing.T) {
	two := 2
	w := AttackWhen{TargetIs: []string{"elite"}, CrowdWithin: &Crowd{N: 3, Radius: 4}, TargetLifeAbovePct: map[string]int{"hell": 50}, MaxCastsPerTarget: &two}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
	if !w.TargetOK(true, false) || !w.TargetOK(false, true) || w.TargetOK(false, false) {
		t.Error("elite covers boss and elite, not trash")
	}
	if (AttackWhen{TargetIs: []string{"boss"}}).TargetOK(false, true) {
		t.Error("boss-only passed an elite")
	}
	if !(AttackWhen{}).TargetOK(false, false) || !(AttackWhen{}).CrowdOK(0) {
		t.Error("an empty condition must hold")
	}
	if v, ok := w.LifeAbove("hell"); !ok || v != 50 {
		t.Error("hell floor")
	}
	if _, ok := w.LifeAbove("normal"); ok {
		t.Error("normal has no floor: the knob stays")
	}
	if w.CrowdOK(2) || !w.CrowdOK(3) {
		t.Error("crowd of 3")
	}
	for _, bad := range []AttackWhen{{TargetIs: []string{"trash"}}, {CrowdWithin: &Crowd{N: 0, Radius: 4}}, {TargetLifeAbovePct: map[string]int{"hell": 101}}, {TargetLifeAbovePct: map[string]int{"easy": 1}}} {
		if bad.Validate() == nil {
			t.Errorf("%+v validated", bad)
		}
	}
}
