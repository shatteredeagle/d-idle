package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/scenario"
)

// fakeBody is a bodyGame: `debug die` adds a body, Escape respawns the hero in town (area 1).
type fakeBody struct {
	area, escs int
	dead       bool
	bodies     []d2dctl.Corpse
	lines      []string
	noBody     bool
	noRespawn  bool
	items      int
}

func (f *fakeBody) Do(_ context.Context, line string) (*d2dctl.Reply, error) {
	f.lines = append(f.lines, line)
	if line == "debug die" {
		f.dead = true
		if !f.noBody {
			f.bodies = append(f.bodies, d2dctl.Corpse{Level: f.area, X: 31.4, Y: 20.6, Items: f.items})
		}
	}
	return &d2dctl.Reply{}, nil
}
func (f *fakeBody) Step(context.Context, int) (d2dctl.ClockInfo, error) {
	return d2dctl.ClockInfo{}, nil
}
func (f *fakeBody) State(context.Context) (d2dctl.State, *d2dctl.Reply, error) {
	return d2dctl.State{Level: 7}, nil, nil
}
func (f *fakeBody) Players(context.Context) (d2dctl.List[d2dctl.Player], error) {
	lvl := f.area
	if f.dead && f.escs > 0 && !f.noRespawn {
		lvl = 1
	}
	return d2dctl.List[d2dctl.Player]{Items: []d2dctl.Player{{X: 30, Y: 20, Level: lvl}}}, nil
}
func (f *fakeBody) Corpses(context.Context) (d2dctl.List[d2dctl.Corpse], error) {
	return d2dctl.List[d2dctl.Corpse]{Items: f.bodies}, nil
}
func (f *fakeBody) Key(context.Context, string) error { f.escs++; return nil }

func TestKillAtBody(t *testing.T) {
	plan := scenario.BodyPlan{Area: 4, Cell: &scenario.Cell{X: 30, Y: 20}, Value: 1000,
		After: []scenario.Verb{{Line: "debug stat 14 20", Reason: "purse"}}}
	f := &fakeBody{area: 4, items: 3}
	seed, err := killAtBody(context.Background(), f, plan, filepath.Join(t.TempDir(), "l.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if seed.Area != 4 || seed.X != 157 || seed.Y != 103 || seed.Value != 1000 || seed.Level != 7 {
		t.Errorf("seed %+v", seed)
	}
	if got := strings.Join(f.lines, ","); got != "debug die,debug stat 14 20" {
		t.Errorf("verbs %q: the purse must follow the death", got)
	}
	if f.escs != 1 {
		t.Errorf("escape presses %d, want 1 (a second one opens the game menu)", f.escs)
	}
	if err := seed.Seed(t.TempDir(), nil); err != nil {
		t.Errorf("record refused: %v", err)
	}
}

func TestKillAtBodyFails(t *testing.T) {
	plan := scenario.BodyPlan{Area: 4, Cell: &scenario.Cell{X: 30, Y: 20}, Value: 1000}
	far := scenario.BodyPlan{Area: 4, Cell: &scenario.Cell{X: 90, Y: 90}, Value: 1000}
	for name, c := range map[string]struct {
		f *fakeBody
		p scenario.BodyPlan
	}{
		"wrong area": {&fakeBody{area: 2, items: 3}, plan},
		"wrong cell": {&fakeBody{area: 4, items: 3}, far},
		"no body":    {&fakeBody{area: 4, noBody: true}, plan},
		"empty body": {&fakeBody{area: 4, items: 0}, plan},
		"no respawn": {&fakeBody{area: 4, items: 3, noRespawn: true}, plan},
	} {
		if _, err := killAtBody(context.Background(), c.f, c.p, filepath.Join(t.TempDir(), "l.jsonl")); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestKillAtBodyStaysDead(t *testing.T) {
	plan := scenario.BodyPlan{Area: 4, Value: 1000, Dead: true}
	f := &fakeBody{area: 4, items: 3}
	seed, err := killAtBody(context.Background(), f, plan, filepath.Join(t.TempDir(), "l.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if f.escs != 0 || strings.Join(f.lines, ",") != "debug die" {
		t.Errorf("a dead hand-over sends only the death: escapes %d verbs %v", f.escs, f.lines)
	}
	if seed.Area != 4 || seed.X != 157 || seed.Y != 103 || seed.Value != 1000 {
		t.Errorf("seed %+v", seed)
	}
}
