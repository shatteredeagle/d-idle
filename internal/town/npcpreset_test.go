package town

import (
	"errors"
	"os"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
)

func loadMonsterReply(t *testing.T, name string) *d2dctl.LevelMonsters {
	t.Helper()
	b, err := os.ReadFile("testdata/townnpc/" + name)
	if err != nil {
		t.Fatal(err)
	}
	lm, err := d2dctl.ParseLevelMonsters(&d2dctl.Reply{Lines: []string{string(b)}})
	if err != nil {
		t.Fatal(err)
	}
	return lm
}

func subOf(ox, oy float64) func(x, y float64) d2map.Point {
	return func(x, y float64) d2map.Point { return d2map.Point{X: int(ox + x), Y: int(oy + y)} }
}

// The town NPC is a monster preset of a room that is not up: the preset list has it with its position, the unit table
// does not (docs/probes/town-npc-presets-2026-12-04.md).
func TestNPCPresetsFromTownReplies(t *testing.T) {
	// Recorded "debug levelmonsters" replies of a fresh hero's arrival (docs/probes/townnpc/run1-levelmonsters.txt):
	// only the rooms around the hero are up, so most NPCs are monster presets with up=false.
	cases := []struct {
		file    string
		level   int
		want    []int // classes that must have a preset
		notUp   int   // a class whose room is NOT up in the recording: the unit table cannot list it
		notHave []int
	}{
		{"act3-kurast.json", 75, []int{255, 254, 252, 245, 264}, 255, nil},
		{"act2-lutgholein.json", 40, []int{177, 178, 198, 199, 176, 202, 244, 175, 210}, 177, nil},
		{"act4-fortress.json", 103, []int{405, 257, 367, 246}, 367, nil},
		{"act5-harrogath.json", 109, []int{513, 515, 520}, 513, []int{511, 512, 514}},
	}
	for _, c := range cases {
		lm := loadMonsterReply(t, c.file)
		var upKnown bool
		for _, p := range lm.Presets {
			if p.ID == c.notUp && !p.Up {
				upKnown = true
			}
		}
		if !upKnown {
			t.Errorf("%s: the recording no longer has class %d with up=false", c.file, c.notUp)
		}
		got := NPCPresets(c.level, lm.Presets, subOf(1000, 2000))
		have := map[int]d2map.Preset{}
		for _, p := range got {
			if p.Kind != d2map.PresetNPC || p.Pos.X < 1000 || p.Pos.Y < 2000 {
				t.Errorf("%s: bad preset %+v", c.file, p)
			}
			have[p.ID] = p
		}
		for _, class := range c.want {
			if _, ok := have[class]; !ok {
				t.Errorf("%s: no NPC preset for class %d (have %v)", c.file, class, have)
			}
		}
		for _, class := range c.notHave { // not in the reply at all: the fallback must say so, not invent a position
			if p, ok := have[class]; ok {
				t.Errorf("%s: class %d should have no preset, got %+v", c.file, class, p)
			}
		}
	}
}

func TestNPCPresetsNotATownIsNil(t *testing.T) {
	if got := NPCPresets(5, []d2dctl.MonsterPreset{{Kind: "monster", ID: 148}}, subOf(0, 0)); got != nil {
		t.Fatalf("level 5 is not a town: %+v", got)
	}
}

func TestNPCClassesCoverEveryAct(t *testing.T) {
	for i := range Acts {
		if len(Acts[i].NPCClasses()) < 4 {
			t.Errorf("act %d: %v", i+1, Acts[i].NPCClasses())
		}
	}
}

func TestNoPresetIsTypedAndStillNoNPC(t *testing.T) {
	if !errors.Is(ErrNoNPCPreset, ErrNoNPC) {
		t.Fatal("ErrNoNPCPreset must be an ErrNoNPC")
	}
}
