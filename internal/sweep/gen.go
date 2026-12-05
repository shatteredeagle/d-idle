package sweep

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	campaigndata "d2lod-bot/data/campaign"
	questboarddata "d2lod-bot/data/questboard"
	questspecdata "d2lod-bot/data/questspec"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/saves"
	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/splits"
)

// Goal kinds.
const (
	GoalQuestDone   = "quest_done"
	GoalAreaReached = "area_reached"
	GoalBossKilled  = "boss_killed"
	GoalItemHeld    = "item_held"
)

// Failure classes of a finished run (the vocabulary of classify.go and of segments' failure_classes).
const (
	ClsDone      = "done"
	ClsNav       = "nav"        // a navigation error: no exit, cut off, no path (the nav dump is collected)
	ClsQuest     = "quest"      // a quest bug: a step stalled, a hold was refused, a hand-in failed, the board never started it
	ClsPark      = "park"       // the board parked the chunk for a gate (readiness, danger, kit) and it did not lift
	ClsDeathLoop = "death_loop" // the hero died over and over
	ClsTimeout   = "timeout"    // the budget ran out with no failure line: pace or combat, not navigation
	ClsHarness   = "harness"    // VOID: the lab, the slot or the runner failed; never counts against the bot
)

type boardQuest struct {
	ID        string `json:"id"`
	TaskID    string `json:"taskId"`
	AutoStart string `json:"autoStart"`
	Chunks    []struct {
		ID    string   `json:"id"`
		Steps []string `json:"steps"`
	} `json:"chunks"`
}

func boardQuests() (map[string]boardQuest, error) {
	out := map[string]boardQuest{}
	for _, b := range [][]byte{questboarddata.Act1, questboarddata.Act2} {
		var f struct {
			Quests []boardQuest `json:"quests"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, err
		}
		for _, q := range f.Quests {
			out[q.ID] = q
		}
	}
	return out, nil
}

// specSteps is the step ids of the questspec chains of Acts 1 and 2 by chain (= quest) id.
func specSteps() (map[string][]string, error) {
	out := map[string][]string{}
	for _, n := range []string{"act1.json", "act2.json"} {
		b, err := questspecdata.FS.ReadFile(n)
		if err != nil {
			return nil, err
		}
		var f struct {
			Chains []struct {
				ID    string `json:"id"`
				Steps []struct {
					ID string `json:"id"`
				} `json:"steps"`
			} `json:"chains"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, err
		}
		for _, c := range f.Chains {
			for _, s := range c.Steps {
				out[c.ID] = append(out[c.ID], s.ID)
			}
		}
	}
	return out, nil
}

type areaRow struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Act  int    `json:"act"`
	Town bool   `json:"town"`
}

func plandataAreas() (map[int]areaRow, error) {
	b, err := plandata.FS.ReadFile("areas.json")
	if err != nil {
		return nil, err
	}
	var f struct {
		Areas []areaRow `json:"areas"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	out := map[int]areaRow{}
	for _, a := range f.Areas {
		out[a.ID] = a
	}
	return out, nil
}

// wordAnchors are the quest word indexes VERIFIED LIVE (internal/saves progress.go comment, 2026-10-28).
var wordAnchors = map[string]int{"den_of_evil": 1, "sisters_burial_grounds": 2, "tools_of_the_trade": 3, "search_for_cain": 4, "horadric_staff": 10}

// Check cross-checks the coverage matrix and the segments against the quest board, the questspec chains, the campaign spine,
// the Act 2 plan, the areas table and the waypoint table. It returns every problem found (empty: consistent).
func Check(cov *Coverage, sg *Segments) []string {
	var bad []string
	add := func(f string, a ...any) { bad = append(bad, fmt.Sprintf(f, a...)) }
	board, err := boardQuests()
	if err != nil {
		return []string{"quest board data: " + err.Error()}
	}
	spec, err := specSteps()
	if err != nil {
		return []string{"questspec data: " + err.Error()}
	}
	areas, err := plandataAreas()
	if err != nil {
		return []string{"areas data: " + err.Error()}
	}
	wps := map[int]bool{}
	for _, l := range saves.WaypointLevels() {
		wps[l] = true
	}
	autoOf := map[string]string{"never": "player_tap", "ready": "board_auto", "allowed": "board_or_tap"}
	seenQ := map[string]bool{}
	words := map[int]string{}
	for _, q := range cov.Quests {
		if seenQ[q.ID] {
			add("coverage quest %s listed twice", q.ID)
		}
		seenQ[q.ID] = true
		bq, ok := board[q.ID]
		if !ok {
			add("coverage quest %s is not on the quest board (data/questboard act1, act2)", q.ID)
			continue
		}
		if q.Task != bq.TaskID && !(bq.TaskID == "" && (q.Task == "" || q.Task == q.ID)) {
			add("coverage quest %s: task %q, the board says taskId %q", q.ID, q.Task, bq.TaskID)
		}
		if want := autoOf[bq.AutoStart]; q.Start != want {
			add("coverage quest %s: start %q, the board autoStart %q means %q", q.ID, q.Start, bq.AutoStart, want)
		}
		known := map[string]bool{}
		for _, c := range bq.Chunks {
			for _, s := range c.Steps {
				known[s] = true
			}
		}
		for _, s := range spec[q.ID] {
			known[s] = true
		}
		for _, s := range q.Steps {
			if !known[s] {
				add("coverage quest %s: step %q is neither a board step nor a questspec step", q.ID, s)
			}
		}
		if w, ok := wordAnchors[q.ID]; ok && q.Word != w {
			add("coverage quest %s: word %d, VERIFIED LIVE anchor is %d", q.ID, q.Word, w)
		}
		if o, dup := words[q.Word]; dup {
			add("coverage quests %s and %s share quest word %d", o, q.ID, q.Word)
		}
		words[q.Word] = q.ID
		for _, a := range q.Areas {
			if _, ok := cov.Area(a); !ok {
				add("coverage quest %s: area %d is not a coverage area", q.ID, a)
			}
		}
		if q.Waypoint != 0 && !wps[q.Waypoint] {
			add("coverage quest %s: waypoint %d is not a waypoint area", q.ID, q.Waypoint)
		}
		if !slices.Contains([]string{EvV, EvS, EvU}, q.Evidence) || q.EvidenceNote == "" || q.Hold == "" {
			add("coverage quest %s: evidence V/S/U with a note and a hold rule are required", q.ID)
		}
	}
	for id, bq := range board {
		if !seenQ[id] {
			add("quest board quest %s (act file) has no coverage row", bq.ID)
		}
	}
	seenA := map[int]bool{}
	for _, a := range cov.Areas {
		seenA[a.ID] = true
		row, ok := areas[a.ID]
		if !ok || row.Name != a.Name || row.Act != a.Act || row.Town != a.Town {
			add("coverage area %d %q does not match areas.json (%+v)", a.ID, a.Name, row)
		}
		if a.Waypoint != wps[a.ID] {
			add("coverage area %d %s: waypoint=%v, the waypoint table says %v", a.ID, a.Name, a.Waypoint, wps[a.ID])
		}
		if (a.EnteredLogs > 0) != (a.Evidence == EvV) {
			add("coverage area %d %s: evidence %s but entered_logs %d", a.ID, a.Name, a.Evidence, a.EnteredLogs)
		}
		for _, r := range a.Roles {
			if _, ok := board[r]; !ok && !slices.Contains([]string{"town", "wp", "farm", "transit", "boss", "secret"}, r) {
				add("coverage area %d: role %q is neither a board quest nor a known role", a.ID, r)
			}
		}
	}
	for id, row := range areas {
		if (row.Act == 1 || row.Act == 2) && !seenA[id] {
			add("areas.json area %d %s (act %d) has no coverage row", id, row.Name, row.Act)
		}
	}
	// the campaign spine and the Act 2 plan only touch areas the matrix lists
	var camp struct {
		Chapters []struct {
			ID     string `json:"id"`
			AreaID int    `json:"areaId"`
			Quest  string `json:"quest"`
		} `json:"chapters"`
	}
	if err := json.Unmarshal(campaigndata.NormalJSON, &camp); err != nil {
		add("campaign data: %v", err)
	}
	tasks := map[string]bool{}
	for _, q := range cov.Quests {
		tasks[q.Task] = true
	}
	for _, c := range camp.Chapters {
		if _, ok := cov.Area(c.AreaID); !ok {
			add("campaign chapter %s: area %d is not a coverage area", c.ID, c.AreaID)
		}
		if c.Quest != "" && c.Quest != "sisters_burial_merc" && !tasks[c.Quest] {
			add("campaign chapter %s: quest %s is not a coverage task", c.ID, c.Quest)
		}
	}
	plan, err := plandata.LoadAct2Plan()
	if err != nil {
		add("act2 plan: %v", err)
	} else {
		ids := slices.Clone(plan.Duriel.Areas)
		for _, c := range plan.Classes {
			for _, s := range c.Slices {
				ids = append(ids, s.Areas...)
				if s.ViaWP != 0 {
					ids = append(ids, s.ViaWP)
				}
			}
		}
		for _, a := range ids {
			if _, ok := cov.Area(a); !ok {
				add("act2plan touches area %d which is not a coverage area", a)
			}
		}
	}
	bad = append(bad, checkSegments(cov, sg, board)...)
	return bad
}

func checkSegments(cov *Coverage, sg *Segments, board map[string]boardQuest) []string {
	var bad []string
	splitIDs := map[string]bool{}
	if tb, err := splits.Default(); err == nil {
		for _, d := range tb.Defs {
			splitIDs[d.ID] = true
		}
	}
	add := func(f string, a ...any) { bad = append(bad, fmt.Sprintf(f, a...)) }
	if len(sg.Classes) < 2 {
		add("segments: at least two classes (a rule that passes for one build is not done)")
	}
	seen := map[string]bool{}
	covered := map[string]bool{}
	for _, g := range sg.Segments {
		if seen[g.ID] {
			add("segment %s listed twice", g.ID)
		}
		seen[g.ID] = true
		at := "segment " + g.ID
		if g.Quest != "" {
			if _, ok := cov.Quest(g.Quest); !ok {
				add("%s: quest %s is not in the coverage matrix", at, g.Quest)
			}
			covered[g.Quest] = true
		}
		if g.StopSplit != "" && !splitIDs[g.StopSplit] {
			add("%s: stop_split %q is not a split of internal/splits/splits.json", at, g.StopSplit)
		}
		if g.Status != "supported" && g.Status != "unsupported" {
			add("%s: status %q", at, g.Status)
		}
		if g.Status == "unsupported" && g.Reason == "" {
			add("%s: unsupported without a reason (that reason is the finding)", at)
		}
		switch g.Goal.Kind {
		case GoalQuestDone:
			if _, ok := cov.Quest(g.Goal.Quest); !ok {
				add("%s: goal quest %q is not in the matrix", at, g.Goal.Quest)
			}
		case GoalAreaReached:
			if _, ok := cov.Area(g.Goal.Area); !ok {
				if g.Goal.Area != 75 { // Kurast Docks, Act 3: the one area outside the matrix a goal may name
					add("%s: goal area %d is not in the matrix", at, g.Goal.Area)
				}
			}
		case GoalBossKilled:
			if g.Goal.Boss == "" {
				add("%s: boss_killed without a boss", at)
			}
		case GoalItemHeld:
			if g.Goal.Code == "" {
				add("%s: item_held without a code", at)
			}
		default:
			add("%s: goal kind %q", at, g.Goal.Kind)
		}
		for _, id := range g.Start.QuestsDone {
			if _, ok := cov.Quest(id); !ok {
				add("%s: quests_done %s is not in the matrix", at, id)
			}
		}
		for _, w := range g.Start.Waypoints {
			if a, ok := cov.Area(w); !ok || !a.Waypoint {
				add("%s: waypoint %d is not a waypoint area of the matrix", at, w)
			}
		}
		if g.Start.Mode != scenario.StartTown && g.Start.Mode != scenario.StartField {
			add("%s: start mode %q", at, g.Start.Mode)
		}
		if g.Start.Mode == scenario.StartField && g.Start.Area == 0 {
			add("%s: a field start needs an area", at)
		}
		if g.Budget.VirtualMin <= 0 || g.Budget.WallMin <= 0 {
			add("%s: budget needs virtual_min and wall_min", at)
		}
		if g.StartBy != "tap" && g.StartBy != "auto" {
			add("%s: start_by %q", at, g.StartBy)
		}
		if (g.StartBy == "tap") != (len(g.Taps) > 0) {
			add("%s: start_by %s with taps %v", at, g.StartBy, g.Taps)
		}
		for _, t := range g.Taps {
			bq, ok := board[t]
			if !ok {
				add("%s: tap %q is not a quest board quest", at, t)
				continue
			}
			for _, c := range g.Chunks {
				ok := false
				for _, bc := range bq.Chunks {
					ok = ok || bc.ID == c
				}
				if len(g.Taps) == 1 && !ok {
					add("%s: chunk %q is not a chunk of %s", at, c, t)
				}
			}
		}
		for _, c := range sg.Classes {
			if _, err := g.Start.Level.For(c); err != nil {
				add("%s: %v", at, err)
			}
		}
		if len(g.FailureClasses) == 0 {
			add("%s: no failure classes", at)
		}
	}
	for _, q := range cov.Quests {
		if !covered[q.ID] {
			add("coverage quest %s has no segment (a gap is a card, not a silent hole)", q.ID)
		}
	}
	return bad
}

// RouteAreas is the areas a segment's route touches: its quest's areas plus the goal area and the start area.
func (c *Coverage) RouteAreas(g Segment) []int {
	set := map[int]bool{}
	if q, ok := c.Quest(g.Quest); ok {
		for _, a := range q.Areas {
			set[a] = true
		}
	}
	if g.Goal.Kind == GoalAreaReached {
		set[g.Goal.Area] = true
	}
	if g.Start.Area != 0 {
		set[g.Start.Area] = true
	}
	out := make([]int, 0, len(set))
	for a := range set {
		out = append(out, a)
	}
	slices.Sort(out)
	return out
}

// GoalPattern is the bot log line (matched against `<msg> k=v ...` like the log_line assertion) that says the goal was met,
// and ok=false for a goal no single log line proves (an item in the pack: judged on the final state).
func (c *Coverage) GoalPattern(g Segment) (pattern string, ok bool) {
	switch g.Goal.Kind {
	case GoalQuestDone:
		q, found := c.Quest(g.Goal.Quest)
		task := g.Goal.Quest
		if found && q.Task != "" {
			task = q.Task
		}
		return "^Quest done: " + regexp.QuoteMeta(task) + `$`, true
	case GoalAreaReached:
		a, found := c.Area(g.Goal.Area)
		name := a.LogName
		if !found {
			name = "Kurast Docks" // the one goal outside the matrix (Act 3)
		}
		return "^Entered " + regexp.QuoteMeta(name) + `$`, true
	case GoalBossKilled:
		return `^boss run .*\bboss=` + regexp.QuoteMeta(g.Goal.Boss) + `\b.*\bkilled=true\b`, true
	}
	return "", false
}

// ScenarioID is the Proving Ground id of a segment's row.
func ScenarioID(g Segment, class string) string {
	return "sweep." + g.ID + "." + strings.ToLower(class)
}

// Scenario builds the Proving Ground row of a segment for one class and its seeds. The row is an EXPLORATORY route run: the
// hero is written before the start (level, gold, quest and waypoint words, the gear tier of its level) through the setup
// ledger and nothing after it; the board starts the quest by a tap (start_by tap) or by itself.
func (g Segment) Scenario(c *Coverage, sg *Segments, class string, seeds []int64) (scenario.Scenario, error) {
	var s scenario.Scenario
	if g.Status != "supported" {
		return s, fmt.Errorf("segment %s is unsupported: %s", g.ID, g.Reason)
	}
	level, err := g.Start.Level.For(class)
	if err != nil {
		return s, fmt.Errorf("segment %s: %w", g.ID, err)
	}
	pre := scenario.Pre{Start: g.Start.Mode, Area: g.Start.Area, Level: level, HeroProfile: "played", Gold: g.Start.Gold,
		RoomsUp: g.Start.Mode == scenario.StartField}
	if g.Tier {
		if t := sg.TierFor(level); t != "" { // below the first tier the hero keeps its starter kit
			pre.GearTier = class + "/" + t
		}
	}
	bit := map[int]int{}
	for i, l := range saves.WaypointLevels() {
		bit[l] = i
	}
	for _, w := range g.Start.Waypoints {
		b, ok := bit[w]
		if !ok {
			return s, fmt.Errorf("segment %s: area %d has no waypoint bit", g.ID, w)
		}
		pre.Waypoints = append(pre.Waypoints, b)
	}
	for _, id := range g.Start.QuestsDone {
		q, ok := c.Quest(id)
		if !ok {
			return s, fmt.Errorf("segment %s: quest %s not in the matrix", g.ID, id)
		}
		pre.Quests = append(pre.Quests, scenario.QWord{Record: q.Word, Word: 1})
	}
	tap := strings.Join(g.Taps, ",")
	if tap == "" { // the board starts it: the tapper idles on the act's closing quest, which is not ready yet
		tap = fmt.Sprintf("act%d_done", g.Act)
	}
	trig := scenario.Trigger{Goals: "reach:30", Knobs: map[string]any{"quests.board": 1, "resource.pointsDecisions": 1},
		Driver: scenario.DriverBoardTaps, TapQuest: tap, Acts: g.Acts}
	if len(g.Taps) == 1 {
		trig.TapChunks = g.Chunks
	}
	pat, patOK := c.GoalPattern(g)
	asserts := []scenario.Assert{{Kind: scenario.ANoWrites}}
	switch g.Goal.Kind {
	case GoalItemHeld:
		asserts = append(asserts, scenario.Assert{Kind: scenario.AItemInPack, Code: g.Goal.Code, Why: "the quest item is in the pack at the end"})
	default:
		if !patOK {
			return s, fmt.Errorf("segment %s: goal %s has no log pattern", g.ID, g.Goal.Kind)
		}
		asserts = append(asserts, scenario.Assert{Kind: scenario.ALogLine, Pattern: pat, Min: 1, Why: "goal: " + g.Title})
	}
	s = scenario.Scenario{
		ID: ScenarioID(g, class), Title: "Route sweep: " + g.Title, Kind: scenario.KindE2E, Tier: scenario.TierNightly,
		Covers: []string{"combat.fight"}, Touches: []string{"internal/nav/", "internal/questboard/", "internal/task/"},
		Pre: pre, Trigger: trig, Budget: scenario.Budget{VirtualMin: g.Budget.VirtualMin, WallMin: g.Budget.WallMin},
		Assert: asserts, Matrix: scenario.Matrix{Classes: []string{class}, Seeds: seeds}, Build: "lab",
		Provenance: fmt.Sprintf("EXPLORATORY route sweep (card sweepnight): SETUP before the run through the ledger (level %d, gold %d, quest and waypoint words, gear tier %q); %s; zero writes after the start; regression seeds, never held out, never a claim about a solid build.",
			level, g.Start.Gold, pre.GearTier, map[bool]string{true: "CHEATED position (field start in town)", false: "town start, the bot walks out"}[g.Start.Mode == scenario.StartField]),
		Notes: g.Note,
	}
	return s, nil
}
