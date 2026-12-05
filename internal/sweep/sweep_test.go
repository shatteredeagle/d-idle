package sweep

import (
	"regexp"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/splits"
)

func load(t *testing.T) (*Coverage, *Segments) {
	t.Helper()
	c, s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return c, s
}

// The matrix and the segments agree with the quest board, questspec, campaign, Act 2 plan, areas and waypoint tables.
func TestDataIsConsistent(t *testing.T) {
	c, s := load(t)
	for _, p := range Check(c, s) {
		t.Error(p)
	}
}

// Check is not vacuous: each of these broken inputs is reported.
func TestCheckCatchesBreakage(t *testing.T) {
	cases := map[string]func(c *Coverage, s *Segments){
		"quest word anchor":     func(c *Coverage, s *Segments) { c.Quests[0].Word = 9 },
		"area not on the board": func(c *Coverage, s *Segments) { c.Quests[0].Areas = append(c.Quests[0].Areas, 999) },
		"start vs autoStart":    func(c *Coverage, s *Segments) { c.Quests[2].Start = "board_auto" },
		"missing quest":         func(c *Coverage, s *Segments) { c.Quests = c.Quests[1:] },
		"area evidence":         func(c *Coverage, s *Segments) { c.Areas[0].Evidence = EvU },
		"unsupported no reason": func(c *Coverage, s *Segments) {
			s.Segments[len(s.Segments)-1].Status, s.Segments[len(s.Segments)-1].Reason = "unsupported", ""
		},
		"unknown goal":            func(c *Coverage, s *Segments) { s.Segments[0].Goal.Kind = "vibes" },
		"tap without start_by":    func(c *Coverage, s *Segments) { s.Segments[0].StartBy = "auto" },
		"waypoint not a waypoint": func(c *Coverage, s *Segments) { s.Segments[0].Start.Waypoints = []int{2} },
	}
	for name, mut := range cases {
		c, s := load(t)
		mut(c, s)
		if len(Check(c, s)) == 0 {
			t.Errorf("%s: Check passed a broken input", name)
		}
	}
}

func TestLevelSpecAndTier(t *testing.T) {
	_, s := load(t)
	g, _ := s.Get("a1.den")
	if n, _ := g.Start.Level.For("Sorceress"); n != 6 {
		t.Errorf("sorceress den level %d", n)
	}
	if n, _ := g.Start.Level.For("Paladin"); n != 4 {
		t.Errorf("paladin den level %d", n)
	}
	for lvl, want := range map[int]string{4: "", 10: "T10", 17: "T10", 18: "T18", 24: "T24", 29: "T24", 30: "T30"} {
		if got := s.TierFor(lvl); got != want {
			t.Errorf("TierFor(%d)=%q want %q", lvl, got, want)
		}
	}
}

// Every supported segment becomes a valid, buildable row for both classes; none writes anything the ledger would call after-start.
func TestEverySegmentBuildsForTwoClasses(t *testing.T) {
	c, s := load(t)
	for _, g := range s.Segments {
		if g.Status != "supported" {
			if _, err := g.Scenario(c, s, "Paladin", []int64{700}); err == nil {
				t.Errorf("%s: unsupported segment produced a row", g.ID)
			}
			continue
		}
		for _, class := range s.Classes {
			sc, err := g.Scenario(c, s, class, []int64{700, 701})
			if err != nil {
				t.Fatalf("%s/%s: %v", g.ID, class, err)
			}
			if err := sc.Validate(); err != nil {
				t.Errorf("%s/%s: %v", g.ID, class, err)
			}
			su, err := scenario.BuildSetup(sc, class, 700)
			if err != nil {
				t.Errorf("%s/%s: BuildSetup: %v", g.ID, class, err)
				continue
			}
			if len(su.Unsupported) > 0 {
				t.Errorf("%s/%s: setup not buildable: %v", g.ID, class, su.Unsupported)
			}
			if want := s.TierFor(sc.Pre.Level); g.Tier && (want == "") != (sc.Pre.GearTier == "") || (want != "" && g.Tier && sc.Pre.GearTier != class+"/"+want) {
				t.Errorf("%s/%s: gear tier %q for level %d", g.ID, class, sc.Pre.GearTier, sc.Pre.Level)
			}
		}
	}
}

// The two classes differ where the data says so (Den of Evil is clvl 4 for the Paladin, 6 for the Sorceress).
func TestClassChangesTheStartNotTheCode(t *testing.T) {
	c, s := load(t)
	g, _ := s.Get("a1.den")
	p, _ := g.Scenario(c, s, "Paladin", []int64{1})
	o, _ := g.Scenario(c, s, "Sorceress", []int64{1})
	if p.Pre.Level != 4 || o.Pre.Level != 6 {
		t.Errorf("levels %d %d", p.Pre.Level, o.Pre.Level)
	}
}

func TestGoalPatterns(t *testing.T) {
	c, s := load(t)
	lines := map[string]string{
		"a1.den":      "Quest done: den_of_evil",
		"a1.andariel": "boss run boss=Andariel killed=true",
		"a2.radament": "Quest done: radament",
		"a2.arrival":  "Entered Rocky Waste",
	}
	for id, line := range lines {
		g, _ := s.Get(id)
		p, ok := c.GoalPattern(g)
		if !ok || !regexp.MustCompile(p).MatchString(line) {
			t.Errorf("%s: pattern %q does not match %q", id, p, line)
		}
	}
	g, _ := s.Get("a1.den")
	p, _ := c.GoalPattern(g)
	if regexp.MustCompile(p).MatchString("Quest done: den_of_evil_x") || regexp.MustCompile(p).MatchString("Quest done: sisters_burial") {
		t.Errorf("pattern %q is too loose", p)
	}
}

func TestSelect(t *testing.T) {
	_, s := load(t)
	all := s.Select(nil, 0)
	for _, g := range all {
		if g.Status != "supported" {
			t.Errorf("default selection took %s", g.ID)
		}
	}
	if n := len(s.Select([]string{"a1."}, 0)); n != 8 {
		t.Errorf("a1. selected %d, want 8", n)
	}
	if n := len(s.Select([]string{"a2.duriel"}, 0)); n != 1 {
		t.Errorf("named unsupported segment selects %d", n)
	}
	if n := len(s.Select(nil, 2)); n < 5 {
		t.Errorf("act 2 selected %d", n)
	}
}

func TestSummarizeTrendAndAlarms(t *testing.T) {
	outs := []Outcome{
		{Segment: "a1.den", Class: "Paladin", Seed: 700, Result: ClsDone},
		{Segment: "a1.den", Class: "Paladin", Seed: 701, Result: ClsNav, Detail: "no exit to that level: level 28 from 27", Dumps: []string{"d/x.gz"}},
		{Segment: "a1.den", Class: "Paladin", Seed: 702, Result: ClsHarness},
		{Segment: "a1.den", Class: "Sorceress", Seed: 700, Result: ClsDone},
	}
	rows := Summarize("2026-12-05", "abc", outs)
	if len(rows) != 2 || rows[0].Class != "Paladin" || rows[0].N != 2 || rows[0].Done != 1 || rows[0].Void != 1 || rows[0].Rate != 0.5 || rows[0].Failed["nav"] != 1 {
		t.Fatalf("%+v", rows)
	}
	if rows[0].Seeds != [2]int64{700, 702} {
		t.Errorf("seeds %v", rows[0].Seeds)
	}
	var buf strings.Builder
	if err := WriteTrend(&buf, rows); err != nil {
		t.Fatal(err)
	}
	back, err := ReadTrend(strings.NewReader(buf.String()))
	if err != nil || len(back) != 2 || back[0].Segment != "a1.den" {
		t.Fatalf("round trip %v %+v", err, back)
	}
	if _, err := ReadTrend(strings.NewReader("{\n")); err == nil {
		t.Error("a damaged trend line was accepted")
	}
	prev := []TrendLine{{Date: "2026-12-04", Commit: "old", Segment: "a1.den", Class: "Paladin", N: 20, Done: 19, Rate: 0.95}}
	al := Alarms(prev, rows)
	if len(al) != 1 || !strings.Contains(al[0], "a1.den Paladin") {
		t.Errorf("alarms %v", al)
	}
	if al := Alarms(prev, []TrendLine{{Segment: "a1.den", Class: "Paladin", N: 20, Done: 18, Rate: 0.9}}); len(al) != 0 {
		t.Errorf("a 5 point dip alarmed: %v", al)
	}
	rep := RenderReport("2026-12-05", "abc", rows, prev, outs)
	for _, want := range []string{"| a1.den | Paladin | 1 / 2 | 50% |", "REGRESSION", "**nav** `a1.den`", "Pal/701", "d/x.gz"} {
		if !strings.Contains(rep, want) {
			t.Errorf("report lacks %q:\n%s", want, rep)
		}
	}
}

func TestRenderCoverageMentionsEveryQuestAndSegment(t *testing.T) {
	c, s := load(t)
	md := RenderCoverage(c, s)
	for _, q := range c.Quests {
		if !strings.Contains(md, "`"+q.ID+"`") {
			t.Errorf("quest %s missing", q.ID)
		}
	}
	for _, g := range s.Segments {
		if !strings.Contains(md, "`"+g.ID+"`") {
			t.Errorf("segment %s missing", g.ID)
		}
	}
}

// Every split of the table (Acts 1 and 2) names a quest of the matrix, so a swept quest done shows as a split line.
func TestSplitsNameMatrixQuests(t *testing.T) {
	c, _ := load(t)
	tb, err := splits.Default()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, q := range c.Quests {
		ids[q.ID] = true
		if q.Task != "" {
			ids[q.Task] = true
		}
	}
	acts := map[int]int{}
	for _, d := range tb.Defs {
		if !ids[d.Quest] {
			t.Errorf("split %s names quest %q, not a quest or task id of the matrix", d.ID, d.Quest)
		}
		acts[d.Act]++
	}
	if acts[1] == 0 || acts[2] == 0 {
		t.Errorf("splits per act %v: Acts 1 and 2 must both have rows", acts)
	}
}
