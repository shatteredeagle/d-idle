package leveler

import (
	"errors"
	"strings"
	"testing"
)

func gearBuild(t *testing.T, class, gear string) *Build {
	t.Helper()
	step := `"respec":{"enabled":true,"at_clvl":3,"to":"tgt","respend_pool":[{"skill":"B","points":2}],"stats":{"strength":4,"vitality":6}` + gear + `}`
	b, err := ParseBuild(buildJSON(class, "src_"+class, step))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRespecDueGearTrigger(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		t.Run(class, func(t *testing.T) {
			b := gearBuild(t, class, `,"when_owned":[{"item":"Grief","min":1},{"item":"Rune:Ber","min":2}]`)
			s := b.RespecSteps[0]
			if len(s.WhenOwned) != 2 || s.WhenOwned[0].Item != "grief" {
				t.Fatalf("parsed %+v", s.WhenOwned)
			}
			full := map[string]int{"grief": 1, "rune:ber": 2}
			cases := []struct {
				name  string
				clvl  int
				owned map[string]int
				due   bool
				why   string
			}{
				{"at level with gear", 3, full, true, ""},
				{"past level with gear", 9, full, true, ""},
				{"past level without the item", 9, map[string]int{"rune:ber": 2}, false, "not owned: grief"},
				{"count under min", 9, map[string]int{"grief": 1, "rune:ber": 1}, false, "not owned: rune:ber"},
				{"more than min", 9, map[string]int{"grief": 3, "rune:ber": 5}, true, ""},
				{"gear but below level", 2, full, false, "below"},
			}
			for _, c := range cases {
				due, why := RespecDue(s, c.clvl, c.owned)
				if due != c.due || !strings.Contains(why, c.why) {
					t.Errorf("%s: due %v why %q", c.name, due, why)
				}
			}
			// the planner uses the same test
			st := RespecState{Clvl: 9, Difficulty: "normal", TokenOpen: true, Locked: true, AutoSpend: true}
			if d := b.NextRespec(st); d.Step != nil {
				t.Errorf("fired without the gear: %+v", d)
			}
			st.Owned = full
			if d := b.NextRespec(st); d.Step == nil {
				t.Errorf("did not fire past at_clvl with the gear: %+v", d)
			}
		})
	}
}

func TestRespecLevelOnlyUnchangedAndBadGear(t *testing.T) {
	b := gearBuild(t, "paladin", "")
	if due, _ := RespecDue(b.RespecSteps[0], 3, nil); !due {
		t.Error("level-only step not due at its level")
	}
	_, err := ParseBuild(buildJSON("paladin", "x", `"respec":{"enabled":true,"at_clvl":3,"to":"tgt","respend_pool":[{"skill":"B","points":2}],"when_owned":[{"item":" "}]}`))
	if !errors.Is(err, ErrRespecBad) {
		t.Errorf("blank item: %v", err)
	}
}
