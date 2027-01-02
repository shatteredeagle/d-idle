package bot

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// Card goalpatch: the four goal.go sites that decide a town trip or a field return (RecoveryKitTrip and
// HealingCapacity in choresDue, FieldHealHold in lowLifeGate, FieldGate in fieldVerdict) read the drink lines through
// snapTuning, so a Sorceress and a Paladin with a profile row see 75.
func TestGoalSitesReadSnapTuning(t *testing.T) {
	g := newRig(t)
	for _, c := range []struct {
		class d2.Class
		want  int
	}{{d2.Sorceress, 75}, {d2.Paladin, 75}} {
		s := &d2.Snapshot{Player: &d2.Player{Class: c.class, Level: 1}}
		if got := g.r.snapTuning(s).DrinkLifePct; got != c.want {
			t.Errorf("%s: snapTuning life line %d, want %d", c.class, got, c.want)
		}
	}
	if got := g.r.snapTuning(nil); got != g.r.resTuning(nil) {
		t.Errorf("nil snapshot: %+v", got)
	}

	// The sites are not reachable one by one with a belt that distinguishes 75 from 55, so pin the source: only the
	// resume line (resumeLifePct, not a drink line) may still read the raw knobs.
	src, err := os.ReadFile("goal.go")
	if err != nil {
		t.Fatal(err)
	}
	more, err := os.ReadFile("choresdue.go") // choresDue moved here (card dtmove-chores)
	if err != nil {
		t.Fatal(err)
	}
	src = append(src, more...)
	for _, name := range []string{"choresDue", "lowLifeGate", "fieldVerdict"} {
		re := regexp.MustCompile(`(?s)\nfunc \(r \*Runner\) ` + name + `\(.*?\n}\n`)
		body := re.Find(src)
		if body == nil {
			t.Fatalf("%s not found", name)
		}
		if strings.Contains(string(body), "resource.FromEnv(") {
			t.Errorf("%s reads resource.FromEnv: use r.snapTuning(s)", name)
		}
	}
}
