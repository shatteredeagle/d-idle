package sweep

import (
	"fmt"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
)

// jl builds one bot log line in the shape of the real log (slog JSON; shapes copied from the nav-sweep bot logs 2026-12-04).
func jl(msg string, kv ...any) string {
	s := fmt.Sprintf(`{"time":"2026-12-04T02:33:18.3Z","level":"INFO","msg":%q`, msg)
	for i := 0; i+1 < len(kv); i += 2 {
		switch v := kv[i+1].(type) {
		case string:
			s += fmt.Sprintf(`,%q:%q`, kv[i], v)
		default:
			s += fmt.Sprintf(`,%q:%v`, kv[i], v)
		}
	}
	return s + "}\n"
}

func red(vmin float64) *scenario.Result {
	return &scenario.Result{Status: scenario.Red, VirtualMin: vmin, Reason: "log_line: wanted 1, got 0"}
}

func classify(t *testing.T, res *scenario.Result, log string, mod func(*Input)) Outcome {
	t.Helper()
	in := Input{Segment: "a1.andariel", Class: "Paladin", Seed: 700, GoalPattern: `^boss run .*\bboss=Andariel\b.*\bkilled=true\b`,
		StartBy: "auto", BudgetMin: 360, Result: res, Log: strings.NewReader(log)}
	if mod != nil {
		mod(&in)
	}
	return Classify(in)
}

func TestClassifyTable(t *testing.T) {
	nav := jl("action failed", "what", "travel to Cathedral", "err", "exit to Barracks: nav: no exit to that level: level 28 from 27") + jl("nav: failure map written")
	cases := []struct {
		name string
		res  *scenario.Result
		log  string
		mod  func(*Input)
		want string
	}{
		{"goal line wins over a red result", red(300), jl("boss run", "boss", "Andariel", "killed", true), nil, ClsDone},
		{"green", &scenario.Result{Status: scenario.Green, VirtualMin: 50}, "", nil, ClsDone},
		{"sweep stopped on the goal", &scenario.Result{Status: scenario.Blocked, Reason: "stopped by request (signal)"}, "", func(i *Input) { i.GoalStop = true }, ClsDone},
		{"blocked is harness", &scenario.Result{Status: scenario.Blocked, Reason: "setup not buildable"}, "", nil, ClsHarness},
		{"no result is harness", nil, "", nil, ClsHarness},
		{"runner reason is harness", red(1), "", func(i *Input) { i.Harness = "wall cap 25 min" }, ClsHarness},
		{"no exit is nav", red(120), nav, nil, ClsNav},
		{"park by a nav cause is nav", red(120), jl("quest board: sisters_to_the_slaughter/andariel parked: gave up after 3 tries: needs_attention: quest.sisters_to_slaughter/to-catacombs: exit to Barracks: nav: no exit to that level: level 28 from 27"), nil, ClsNav},
		{"kit gate park", red(120), jl("quest board: sisters_to_the_slaughter/andariel parked: gave up after 3 tries: needs_attention: quest.sisters_to_slaughter/to-catacombs: not ready: 0 antidotes < 2"), nil, ClsPark},
		{"finished-read park is a quest bug", red(120), jl("quest board: x/y parked: gave up after 3 tries: all steps done but the quest does not read as finished (waiting for the save or memory)"), nil, ClsQuest},
		{"hand-in failure is a quest bug", red(200), jl("action failed", "what", "hand in", "err", "town: the item did not change after the pick: Chain Boots"), nil, ClsQuest},
		{"death loop", red(200), strings.Repeat(jl("death overlay: pressed Esc to continue"), DeathLoopMin), nil, ClsDeathLoop},
		{"a few deaths are not a failure", red(360), jl("quest board: starting chunk a/b") + strings.Repeat(jl("death overlay: pressed Esc to continue"), DeathLoopMin-1), nil, ClsTimeout},
		{"auto start never happened", red(360), jl("quest auto-start held back"), nil, ClsQuest},
		{"auto start happened, ran out", red(350), jl("quest board: starting chunk sisters_to_the_slaughter/andariel"), nil, ClsTimeout},
		{"tap never made", red(90), "", func(i *Input) { i.StartBy = "tap"; i.Result.Taps = nil }, ClsQuest},
		{"ended early no cause", red(40), jl("quest board: starting chunk a/b"), nil, ClsTimeout},
	}
	for _, c := range cases {
		got := classify(t, c.res, c.log, c.mod)
		if got.Result != c.want {
			t.Errorf("%s: %s (%s), want %s", c.name, got.Result, got.Detail, c.want)
		}
	}
}

func TestClassifyCollectsFacts(t *testing.T) {
	log := jl("Entered Rogue Encampment") + jl("Entered Blood Moor") + jl("Entered Blood Moor") + jl("nav: failure map written") + jl("nav: failure map written") +
		jl("action failed", "what", "x", "err", "nav: no exit to that level") + jl("death overlay: pressed Esc to continue")
	o := classify(t, red(100), log, func(i *Input) { i.DumpFiles = []string{"d/nav-27-to28-1.json.gz"} })
	if o.NavMaps != 2 || o.Deaths != 1 || len(o.Areas) != 2 || len(o.Dumps) != 1 || o.Result != ClsNav {
		t.Errorf("%+v", o)
	}
}

func TestClassifyBadLogIsNotACrash(t *testing.T) {
	o := classify(t, red(10), "not json\n{broken\n\n", nil)
	if o.Result == "" {
		t.Error("no class")
	}
}
