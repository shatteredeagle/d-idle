package combat

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// card inputminion: the engine census (fork `debug minions`) is compared with the snapshot census and a disagreement is
// logged once per distinct pair; agreement is silent. Two builds: the Necromancer (census) and the Assassin (minionCensus
// groups, the shadow warrior). Must fail if the read is not compared or the line repeats every call.
func TestCensusDiffNecromancer(t *testing.T) {
	h, w := newNecro(t)
	var buf bytes.Buffer
	h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
	w.snap.Monsters = append(w.snap.Monsters, d2.Unit{ID: 600, Type: d2.TypeMonster, Class: clsGolem, Mode: d2.MonModeStand,
		X: 100, Y: 100, Monster: &d2.MonsterInfo{LifePct: 100, States: []uint8{d2.StateMinion}}})
	h.f.MinionRead = func() ([]MinionRow, error) { return []MinionRow{{Skill: idClay}}, nil }
	if m := h.f.census(w.snap); m.Golems != 1 || buf.Len() != 0 {
		t.Fatalf("agreeing read: %+v log %q", m, buf.String())
	}
	h.f.MinionRead = func() ([]MinionRow, error) { return []MinionRow{{Skill: idClay}, {Skill: idRaise}}, nil }
	h.f.census(w.snap)
	h.f.census(w.snap)
	if n := strings.Count(buf.String(), "combat minion census differs"); n != 1 {
		t.Fatalf("want one differs line, got %d: %q", n, buf.String())
	}
	// A failed read is not a difference: it falls back, and says so once (a silent fallback hid a blind census).
	buf.Reset()
	h.f.MinionRead = func() ([]MinionRow, error) { return nil, errors.New("no flag") }
	h.f.census(w.snap)
	h.f.census(w.snap)
	if n := strings.Count(buf.String(), "combat minion read failed"); n != 1 || strings.Contains(buf.String(), "differs") {
		t.Fatalf("failed read: want one failed line, got %q", buf.String())
	}
}

func TestCensusDiffAssassinGroups(t *testing.T) {
	h, w := newClassWorld(t, d2.Assassin, map[int]int{idShadow: 1}, map[int]string{idShadow: "f5"}, map[string]int{"f5": classShadowWarrior})
	h.f.SetCatalog(withSummonKeys(classCat()))
	var buf bytes.Buffer
	h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
	groups := h.f.profileFor(w.snap.Player).minionParams().Groups
	u := mon(700, classShadowWarrior, 100, 100)
	u.Monster.States = []uint8{d2.StateMinion}
	w.snap.Monsters = append(w.snap.Monsters, u)
	h.f.MinionRead = func() ([]MinionRow, error) { return []MinionRow{{Skill: idShadow}}, nil }
	if got := h.f.minionCensus(w.snap, groups); censusTotal(got) != 1 || buf.Len() != 0 {
		t.Fatalf("agreeing read: %v log %q", got, buf.String())
	}
	h.f.MinionRead = func() ([]MinionRow, error) { return nil, nil }
	if got := h.f.minionCensus(w.snap, groups); censusTotal(got) != 0 {
		t.Fatalf("empty read must win: %v", got)
	}
	if !strings.Contains(buf.String(), "combat minion census differs") {
		t.Fatalf("no differs line: %q", buf.String())
	}
}

func TestMinionReadFailLoggedAssassin(t *testing.T) {
	h, w := newClassWorld(t, d2.Assassin, map[int]int{idShadow: 1}, map[int]string{idShadow: "f5"}, map[string]int{"f5": classShadowWarrior})
	h.f.SetCatalog(withSummonKeys(classCat()))
	var buf bytes.Buffer
	h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
	groups := h.f.profileFor(w.snap.Player).minionParams().Groups
	h.f.MinionRead = func() ([]MinionRow, error) { return nil, errors.New("no flag") }
	h.f.minionCensus(w.snap, groups)
	h.f.minionCensus(w.snap, groups)
	if n := strings.Count(buf.String(), "combat minion read failed"); n != 1 {
		t.Fatalf("want one failed line, got %q", buf.String())
	}
}
