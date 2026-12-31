package d2dworld

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func loadTownRead(t *testing.T, name string) *d2dctl.LevelMonsters {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "town", "testdata", "townnpc", name))
	if err != nil {
		t.Fatal(err)
	}
	var lm d2dctl.LevelMonsters
	if err := json.Unmarshal(b, &lm); err != nil {
		t.Fatal(err)
	}
	return &lm
}

func npcClasses(w *World) map[int]bool {
	got := map[int]bool{}
	for _, p := range w.Current().Presets {
		if p.Kind == d2map.PresetNPC {
			got[p.ID] = true
		}
	}
	return got
}

// Card resupplynpc: a refetch whose levelmonsters read fails (line limit, timeout) or names another level must not drop
// the NPC presets of the earlier read; a read without the healer or shop classes is read again, bounded, and says so.
func TestTownNPCPresetsSurviveAReread(t *testing.T) {
	cases := []struct {
		file  string
		level string
		heal  int // a heal class of the act table (Lut Gholein: Fara 178, Kurast: Ormus 255)
		shop  int
	}{
		{"act2-lutgholein.json", "40 28.00 20.00 56 40 3000 960", 178, 177},
		{"act3-kurast.json", "75 28.00 20.00 56 40 3000 960", 255, 255},
	}
	for _, c := range cases {
		lm := loadTownRead(t, c.file)
		s := newStub()
		s.level = c.level
		s.presets, s.warps, s.npc = nil, nil, nil
		s.mons = lm
		var logs []string
		w := New(s, Options{LayoutRead: func() bool { return true }, Logf: func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }})
		if _, err := w.Update(); err != nil {
			t.Fatal(err)
		}
		if !npcClasses(w)[c.heal] || !npcClasses(w)[c.shop] {
			t.Fatalf("%s: first read has no healer/shop: %v", c.file, npcClasses(w))
		}
		for name, reply := range map[string]*d2dctl.LevelMonsters{"error": nil, "other level": {Level: 1}} {
			s.mons = reply
			if _, err := w.Refresh(); err != nil {
				t.Fatal(err)
			}
			if !npcClasses(w)[c.heal] || !npcClasses(w)[c.shop] {
				t.Errorf("%s: a %s re-read dropped the NPC presets: %v", c.file, name, npcClasses(w))
			}
		}
	}
}

func TestTownReadWithoutHealerIsReadAgainBounded(t *testing.T) {
	lm := loadTownRead(t, "act2-lutgholein.json")
	full := *lm
	lm.Presets = nil // the read before the rooms' presets exist
	s := newStub()
	s.level = "40 28.00 20.00 56 40 3000 960"
	s.presets, s.warps, s.npc = nil, nil, nil
	s.mons = lm
	clock := time.Unix(0, 0)
	var logs []string
	w := New(s, Options{LayoutRead: func() bool { return true }, Now: func() time.Time { return clock },
		Logf: func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }})
	w.Update()
	n := s.calls["levelmonsters"]
	w.Update() // inside MinRefetch: nothing
	if s.calls["levelmonsters"] != n {
		t.Fatal("read again inside MinRefetch")
	}
	clock = clock.Add(3 * time.Second)
	w.Update()
	if s.calls["levelmonsters"] != n+1 {
		t.Fatalf("no second read of a town without healer: %d then %d", n, s.calls["levelmonsters"])
	}
	found := false
	for _, l := range logs {
		if strings.Contains(l, "town level 40") && strings.Contains(l, "missing heal/shop/repair classes [178 176 177 178]") {
			found = true
		}
	}
	if !found {
		t.Errorf("no diagnostic naming the missing classes: %q", logs)
	}
	s.mons = &full // the presets arrive
	clock = clock.Add(3 * time.Second)
	w.Update()
	if !npcClasses(w)[178] || !npcClasses(w)[177] {
		t.Fatalf("healer and shop missing after the presets arrived: %v", npcClasses(w))
	}
	n = s.calls["levelmonsters"]
	for i := 0; i < 5; i++ {
		clock = clock.Add(3 * time.Second)
		w.Update()
	}
	if s.calls["levelmonsters"] != n {
		t.Fatalf("kept reading a town that has its NPCs: %d then %d", n, s.calls["levelmonsters"])
	}
	// bounded when they never come
	lm2 := *lm
	s2 := newStub()
	s2.level = s.level
	s2.presets, s2.warps, s2.npc = nil, nil, nil
	s2.mons = &lm2
	w2 := New(s2, Options{LayoutRead: func() bool { return true }, Now: func() time.Time { return clock }})
	for i := 0; i < 40; i++ {
		clock = clock.Add(3 * time.Second)
		w2.Update()
	}
	if got := s2.calls["levelmonsters"]; got > maxNPCTries+2 {
		t.Fatalf("unbounded rereads: %d", got)
	}
}
