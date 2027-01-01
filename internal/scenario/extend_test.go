package scenario

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/unlock"
)

const unitsDoc = `{"units":[{"id":1,"target":false,"lifePct":100},{"id":2,"target":true,"lifePct":80.5,"name":"Zombie"}],"n":2}`

func TestJSONPathFilter(t *testing.T) {
	for path, want := range map[string]any{
		"units[target=true].lifePct": 80.5,
		"units[id=1].lifePct":        100.0,
		"units[name=\"Zombie\"].id":  2.0,
		"units[name=Zombie].id":      2.0,
		"units[lifePct=80.5].id":     2.0,
		"units.1.name":               "Zombie",
	} {
		got, ok := JSONPath([]byte(unitsDoc), path)
		if !ok || got != want {
			t.Errorf("%s = %v %v, want %v", path, got, ok, want)
		}
	}
	for _, bad := range []string{"units[target=maybe].id", "units[id=9].id", "n[id=1].x", "units[target].id", "units[target=true.id", "nope[a=1].b"} {
		if v, ok := JSONPath([]byte(unitsDoc), bad); ok {
			t.Errorf("%s found %v", bad, v)
		}
	}
}

func TestFilterInAPIReplyAssert(t *testing.T) {
	idx := 0
	st := State{APIReplies: []APIReply{{Index: 0, Body: json.RawMessage(unitsDoc)}}}
	a := Assert{Kind: AAPIReply, Index: &idx, Path: "units[target=true].lifePct", Max: &[]int{90}[0]}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if r := Evaluate([]Assert{a}, st)[0]; !r.OK {
		t.Fatalf("%+v", r)
	}
}

func fallsState(pcts ...string) State {
	var st State
	for i, p := range pcts {
		body := `{"units":[{"target":true,"lifePct":` + p + `}]}`
		if p == "" {
			body = `{"units":[]}`
		}
		st.APIReplies = append(st.APIReplies, APIReply{Index: i, Body: json.RawMessage(body)})
	}
	return st
}

func TestAPIFalls(t *testing.T) {
	i0, i3, i9 := 0, 3, 9
	a := Assert{Kind: AAPIFalls, Index: &i0, ToIndex: &i3, Path: "units[target=true].lifePct"}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		st   State
		a    Assert
		ok   bool
		unob bool
	}{
		{"falls", fallsState("100", "70", "40", "10"), a, true, false},
		{"gone unit skipped", fallsState("100", "", "40", ""), a, true, false},
		{"flat", fallsState("100", "100", "100", "100"), a, false, false},
		{"rises", fallsState("10", "40", "70", "100"), a, false, false},
		{"one reading", fallsState("100", "", "", ""), a, false, false},
		{"no replies in range", fallsState("100", "50"), Assert{Kind: AAPIFalls, Index: &i3, ToIndex: &i9, Path: "units[target=true].lifePct"}, false, true},
		{"min met", fallsState("100", "90", "80", "70"), Assert{Kind: AAPIFalls, Index: &i0, ToIndex: &i3, Path: a.Path, Min: 30}, true, false},
		{"min missed", fallsState("100", "90", "80", "70"), Assert{Kind: AAPIFalls, Index: &i0, ToIndex: &i3, Path: a.Path, Min: 31}, false, false},
	} {
		r := Evaluate([]Assert{c.a}, c.st)[0]
		if r.OK != c.ok || r.Unobserved != c.unob {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
	for i, bad := range []Assert{
		{Kind: AAPIFalls, Index: &i0, Path: "x"},
		{Kind: AAPIFalls, Index: &i3, ToIndex: &i0, Path: "x"},
		{Kind: AAPIFalls, Index: &i0, ToIndex: &i3},
		{Kind: AAPIFalls, ToIndex: &i3, Path: "x"},
	} {
		if bad.Validate() == nil {
			t.Errorf("bad %d validated", i)
		}
	}
}

func TestSensesSeed(t *testing.T) {
	for _, bad := range []SensesSeed{{Tier: 0}, {Tier: 5}, {Tier: 3}, {Tier: 2, Codex: []string{" "}}} {
		if bad.Validate() == nil {
			t.Errorf("%+v validated", bad)
		}
	}
	now := func() time.Time { return time.Unix(1_700_000_000, 0) }
	dir := t.TempDir()
	s := SensesSeed{Tier: 3, Codex: []string{"Zombie"}}
	if err := s.Seed(dir, "p", nil, now); err != nil {
		t.Fatal(err)
	}
	e, err := unlock.Open(dir, "p", mustShipped(t), now)
	if err != nil {
		t.Fatal(err)
	}
	if !e.SenseTier(3) || !e.Met("monster", "Zombie") || e.Met("monster", "Fallen") || e.SenseTier(4) {
		t.Fatal("seeded state wrong")
	}
	if _, err := os.Stat(unlock.Path(dir, "p")); err != nil {
		t.Fatal(err)
	}
	dir4 := t.TempDir()
	if err := (SensesSeed{Tier: 4, Codex: []string{"Zombie"}}).Seed(dir4, "p", nil, now); err != nil {
		t.Fatal(err)
	}
}

func TestPreSensesValidates(t *testing.T) {
	s := baseScenario()
	s.Pre.Senses = &SensesSeed{Tier: 3, Codex: []string{"Zombie"}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.Pre.Senses = &SensesSeed{Tier: 9}
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "pre.senses") {
		t.Fatalf("tier 9: %v", err)
	}
}

func mustShipped(t *testing.T) *unlock.Ladder {
	l, err := unlock.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	return l
}
