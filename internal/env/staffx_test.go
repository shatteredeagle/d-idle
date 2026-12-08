package env

import "testing"

// quests.staffNeedsRadament defaults to 1 (zero-diff: the shipped order keeps its lock) and takes 0 and 1 only.
func TestStaffNeedsRadamentDefault(t *testing.T) {
	if DefaultQuestsTuning().StaffNeedsRadament != 1 {
		t.Fatal("default must be 1")
	}
	for _, k := range questsKnobs() {
		if k.Key == "quests.staffNeedsRadament" {
			if k.Default != 1 || k.Min != 0 || k.Max != 1 {
				t.Fatalf("knob = %+v", k)
			}
			return
		}
	}
	t.Fatal("knob missing")
}
