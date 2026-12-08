package bot

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Default tuning drops nothing; knob 0 drops exactly the Staff-on-Radament lock (two classes make no difference: the
// board data is class-free).
func TestQuestDropRequires(t *testing.T) {
	r := &Runner{e: &env.Env{Tune: &env.Tuning{}}}
	r.e.Tune.Quests = env.DefaultQuestsTuning()
	if got := r.questDropRequires(); got != nil {
		t.Fatalf("default = %v, want nil", got)
	}
	r.e.Tune.Quests.StaffNeedsRadament = 0
	got := r.questDropRequires()
	if len(got) != 1 || len(got["horadric_staff"]) != 1 || got["horadric_staff"][0] != "radament" {
		t.Fatalf("knob 0 = %v", got)
	}
}
