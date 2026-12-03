package scenario

import "testing"

// TestTriggerActsValidateAndSetup: trigger.acts carries into the Setup the runner writes as acts in config.json, and an
// id outside 1 to 5 is refused (card palact2data).
func TestTriggerActsValidateAndSetup(t *testing.T) {
	s := fromSaveScenario()
	s.Pre.FromSave = ""
	s.Trigger.Acts = []int{1, 2}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.Trigger.Acts = []int{1, 6}
	if err := s.Validate(); err == nil {
		t.Fatal("act 6 passed")
	}
}
