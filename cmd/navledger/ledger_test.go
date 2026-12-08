package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		msg      string
		cur      int
		from, to int
		class    string
		ok       bool
	}{
		{"exit to Outer Cloister: nav: no exit to that level: level 27 from 26", 26, 26, 27, cNoExitSeen, true},
		{"exit to Inner Cloister: nav: no exit to that level: cause=door_far_side: level 32 from 33", 33, 33, 32, cDoorFarSide, true},
		{"exit to Barracks: nav: no exit to that level: level 28 from 27 (nothing new since the last search)", 27, 27, 28, cNoExitNothing, true},
		{"exit to Outer Cloister: nav: no exit to that level: walking out to level 27 did not change the level", 26, 26, 27, cWalkNoChange, true},
		{"exit to Tower Cellar Level 4: nav: no path: cause=blocked_by_objects: gate to level 24 is sealed by class 7 at {1 2}", 23, 23, 24, cBarrels, true},
		{"exit to Cathedral: nav: click {1 2}: nav: no path: the click would cross the trigger area of an unwanted exit", 32, 32, 33, cMouth, true},
		{"exit to Catacombs Level 2: nav: the level changed during the walk: left level 34 for 35 but ended in 1", 34, 34, 35, cEndedElsewhere, true},
		{"no route from Tristram (38) to Dark Wood (5): nav: no exit to that level: no route from level 38 to 5", 38, 38, 5, cNoRoute, true},
		{"exit to Catacombs Level 1: combat: left the game to survive", 33, 0, 0, "", false},
		{"walk to corpse: nav: no path: {1 2} is unreachable from {3 4}", 3, 0, 0, "", false},
	}
	for _, c := range cases {
		f, ok := classify(c.msg, c.cur, 0)
		if ok != c.ok {
			t.Fatalf("%q: ok %v", c.msg, ok)
		}
		if !ok {
			continue
		}
		if f.From != c.from || f.To != c.to || f.Class != c.class {
			t.Errorf("%q: got %d>%d %s, want %d>%d %s", c.msg, f.From, f.To, f.Class, c.from, c.to, c.class)
		}
	}
}

// log builds a tiny bot log: a minute clock of 1 game minute per 10 wall seconds, arrivals and failures.
func logLines(events ...string) string {
	return strings.Join(events, "\n") + "\n"
}

func at(sec int) string {
	return time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC).Add(time.Duration(sec) * time.Second).Format(time.RFC3339)
}

func minute(sec, age, area int) string {
	return fmt.Sprintf(`{"time":%q,"level":"INFO","msg":"minute","area":%d,"age":%d}`, at(sec), area, age)
}
func arrival(sec, area, from int) string {
	return fmt.Sprintf(`{"time":%q,"level":"INFO","msg":"arrival","area":%d,"from":%d}`, at(sec), area, from)
}
func fail(sec int, err string) string {
	return fmt.Sprintf(`{"time":%q,"level":"WARN","msg":"action failed","what":"travel","err":%q,"cause":"other"}`, at(sec), err)
}

func TestScanLogIncidents(t *testing.T) {
	const e1 = "exit to Outer Cloister: nav: no exit to that level: level 27 from 26"
	const e2 = "exit to Outer Cloister: nav: no exit to that level: cause=door_far_side: level 27 from 26"
	var ev []string
	for i := 0; i <= 12; i++ {
		ev = append(ev, minute(i*10, i, 26))
	}
	ev = append(ev, arrival(5, 26, 25),
		fail(20, e1), fail(30, e1), fail(40, e1), // one incident, 3 lines
		fail(50, e2), // same pair, other class: a new incident
		"garbage line without json",
		arrival(100, 27, 26))
	incs, lines, err := scanLog(strings.NewReader(logLines(ev...)), "x")
	if err != nil || lines != 4 {
		t.Fatalf("lines %d err %v", lines, err)
	}
	if len(incs) != 2 {
		t.Fatalf("want 2 incidents, got %d", len(incs))
	}
	if incs[0].Lines != 3 || incs[0].Class != cNoExitSeen || incs[0].From != 26 || incs[0].To != 27 {
		t.Errorf("first incident %+v", incs[0])
	}
	if incs[0].Came != 25 {
		t.Errorf("approach side %d, want 25", incs[0].Came)
	}
	// one episode: 20s to the arrival at 100s is 8 game minutes, charged once to the first incident
	if !incs[0].Reached || incs[0].Lost < 7.9 || incs[0].Lost > 8.1 || incs[1].Lost != 0 {
		t.Errorf("episode charge: first %.2f reached %v, second %.2f", incs[0].Lost, incs[0].Reached, incs[1].Lost)
	}
	if incs[0].Minutes < 2.9 || incs[0].Minutes > 3.1 { // 20s to the next incident's start at 50s
		t.Errorf("first span %.2f", incs[0].Minutes)
	}
}

func TestGameAgeNeedsClock(t *testing.T) {
	if _, ok := gameAge(nil, time.Now()); ok {
		t.Fatal("no clock must not answer")
	}
}
