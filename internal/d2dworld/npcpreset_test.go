package d2dworld

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
)

// Kurast Docktown (recorded "debug levelmonsters", internal/town/testdata/townnpc): 9 of 48 rooms are up on arrival, so
// Ormus, Meshif, Alkor, Asheara and Cain are not in the unit table, but their presets are in the reply. The world keeps
// them as NPC presets so the town code walks to the preset position (card navbot, applying the townnpc patch).
func TestTownNPCPresetsReachTheMap(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "town", "testdata", "townnpc", "act3-kurast.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lm d2dctl.LevelMonsters
	if err := json.Unmarshal(b, &lm); err != nil {
		t.Fatal(err)
	}
	s := newStub()
	s.level = "75 28.00 20.00 56 40 3000 960"
	s.presets, s.warps, s.npc = nil, nil, nil
	s.mons = &lm
	w := New(s, Options{LayoutRead: func() bool { return true }})
	if _, err := w.Update(); err != nil {
		t.Fatal(err)
	}
	got := map[int]bool{}
	for _, p := range w.Current().Presets {
		if p.Kind == d2map.PresetNPC {
			got[p.ID] = true
		}
	}
	for _, class := range []int{255, 254, 252, 245, 264} { // Ormus, Alkor, Asheara, Cain, Meshif
		if !got[class] {
			t.Errorf("no NPC preset of class %d: %v", class, got)
		}
	}
	n := len(w.Current().Presets)
	if _, err := w.Refresh(); err != nil {
		t.Fatal(err)
	}
	if len(w.Current().Presets) != n {
		t.Fatalf("a refetch doubled the NPC presets: %d then %d", n, len(w.Current().Presets))
	}
}
