package main

import (
	"testing"

	"d2lod-bot/internal/task"
)

func TestTrainingNeedWordsTheGuardNumbers(t *testing.T) {
	const why = "route guard (no merc, clvl 4 < 10)"
	for _, c := range []struct {
		name  string
		w     task.World
		want  string
		shown bool
	}{
		{"barbarian clvl 4 no merc", task.World{Difficulty: "normal", Level: 4, RouteMinLevel: 10, RouteMinLevelMerc: 10}, "Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)", true},
		{"sorceress clvl 7 merc hired", task.World{Difficulty: "normal", Level: 7, HasMerc: true, RouteMinLevel: 10, RouteMinLevelMerc: 10}, "Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 7)", true},
		{"clvl 10 clears", task.World{Difficulty: "normal", Level: 10, RouteMinLevel: 10, RouteMinLevelMerc: 10}, "", false},
	} {
		lv, closed := task.RouteLevelClosed(c.w)
		if closed != c.shown {
			t.Fatalf("%s: closed %v", c.name, closed)
		}
		if !closed {
			continue
		}
		n, ok := trainingNeed("Sisters to the Slaughter", why, lv)
		if !ok || n.Text != c.want || n.Kind != "info" || n.Sev != "info" || len(n.Actions) != 0 {
			t.Errorf("%s: %+v", c.name, n)
		}
	}
	if _, ok := trainingNeed("X", "is open", task.RouteLevel{Level: 1, Floor: 10}); ok {
		t.Error("a hold that is not the road guard must not show the line")
	}
}
