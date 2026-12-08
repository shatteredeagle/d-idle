package questboard

import (
	"strings"
	"testing"
)

// DropRequires removes one Requires entry for one quest and nothing else (knob quests.staffNeedsRadament 0): the
// Horadric Staff chunks no longer wait for Radament, every other lock stands, and the default (nil) is unchanged.
func TestDropRequiresStaffRadament(t *testing.T) {
	b := mustBoard(t)
	f := facts{0: {"act1_done": done(TierSave)}}
	in := Input{Facts: f, Ready: map[string]Word{}}

	c := chunk(view(t, b, in)["horadric_staff"], "cube")
	if c.State != Locked || !strings.Contains(c.Why, "Radament") {
		t.Fatalf("default: cube = %s %q, want locked until Radament", c.State, c.Why)
	}

	in.DropRequires = map[string][]string{"horadric_staff": {"radament"}}
	if c := chunk(view(t, b, in)["horadric_staff"], "cube"); c.State == Locked {
		t.Errorf("dropped: cube = %s %q, want not locked", c.State, c.Why)
	}
	// The drop is per quest: Radament's own lock and the Summoner's locks are untouched.
	if c := chunk(view(t, b, in)["seven_tombs"], "duriel"); c.State != Locked {
		t.Errorf("seven_tombs duriel = %s, want still locked", c.State)
	}
	// A drop for another quest does nothing here.
	in.DropRequires = map[string][]string{"seven_tombs": {"radament"}}
	if c := chunk(view(t, b, in)["horadric_staff"], "cube"); c.State != Locked {
		t.Errorf("other quest's drop: cube = %s, want locked", c.State)
	}
}
