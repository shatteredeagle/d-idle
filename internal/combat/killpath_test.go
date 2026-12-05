package combat

import "testing"

// A boss kill says which path killed it: the leveler's plain clear unless a board boss run set the flag (card bosslog).
func TestKillPath(t *testing.T) {
	f := &Fighter{}
	if got := f.killPath(); got != "leveler" {
		t.Fatalf("default path %q", got)
	}
	f.SetBoard(true)
	if got := f.killPath(); got != "board" {
		t.Fatalf("during a board run %q", got)
	}
	f.SetBoard(false)
	if got := f.killPath(); got != "leveler" {
		t.Fatalf("after the run %q", got)
	}
}
