package main

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const base = "# d2dctl journal v1 every=100\n>\t0\tstate\taaaa\n>\t50\tstep 50\ttick=50\n>\t50\tmonsters\tbbbb\n>\t100\tstep 50\ttick=100\nC\t100\tcccc\n>\t100\tcmd move 1 2\tdddd\n"

func TestCompareIdenticalAndPrefix(t *testing.T) {
	a := write(t, "a", base)
	b := write(t, "b", base+">\t100\tstate\teeee\n")
	if got := compare(a, a, 2, nil, 1); got != 0 {
		t.Fatalf("identical: exit %d", got)
	}
	if got := compare(a, b, 2, nil, 1); got != exitRefused {
		t.Fatalf("prefix: exit %d want %d", got, exitRefused)
	}
}

func TestCompareRefusesEmptyAndBelowFloor(t *testing.T) {
	a := write(t, "a", base)
	empty := write(t, "e", "# d2dctl journal v1 every=100\n")
	if got := compare(empty, empty, 2, nil, 0); got != exitRefused {
		t.Fatalf("both empty: exit %d", got)
	}
	if got := compare(a, empty, 2, nil, 0); got != exitRefused {
		t.Fatalf("one empty: exit %d", got)
	}
	// base holds one checkpoint: floor 2 refuses, floor 1 and 0 accept.
	if got := compare(a, a, 2, nil, 2); got != exitRefused {
		t.Fatalf("below floor: exit %d", got)
	}
	if got := compare(a, a, 2, nil, 1); got != 0 {
		t.Fatalf("at floor: exit %d", got)
	}
	if got := compare(a, a, 2, nil, 0); got != 0 {
		t.Fatalf("floor off: exit %d", got)
	}
}

func TestCompareFindsCommandDivergence(t *testing.T) {
	a := write(t, "a", base)
	b := write(t, "b", "# d2dctl journal v1 every=100\n>\t0\tstate\taaaa\n>\t50\tstep 50\ttick=50\n>\t50\tmonsters\tbbbb\n>\t100\tstep 50\ttick=100\nC\t100\tcccc\n>\t100\tcmd move 3 4\tdddd\n")
	if got := compare(a, b, 2, nil, 1); got != 1 {
		t.Fatalf("exit %d want 1", got)
	}
	ra, _ := load(a, nil)
	rb, _ := load(b, nil)
	if c := classify(ra[5], rb[5]); c[:7] != "COMMAND" {
		t.Fatalf("classify: %s", c)
	}
	if c := classify(rec{kind: "C", val: "1"}, rec{kind: "C", val: "2"}); c[:10] != "STATE HASH" {
		t.Fatalf("classify: %s", c)
	}
	if c := classify(rec{kind: ">", cmd: "step 5", val: "tick=5"}, rec{kind: ">", cmd: "step 7", val: "tick=7"}); c[:10] != "STEP BATCH" {
		t.Fatalf("classify: %s", c)
	}
}

func TestIgnoreDropsVerb(t *testing.T) {
	a := write(t, "a", base)
	b := write(t, "b", base+">\t100\tdebug portals\tffff\n")
	if got := compare(a, b, 2, map[string]bool{"debug portals": true}, 1); got != 0 {
		t.Fatalf("exit %d", got)
	}
}
