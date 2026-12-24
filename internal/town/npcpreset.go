package town

import (
	"context"
	"fmt"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// ErrNoNPCPreset is the typed cause when an NPC is neither in the unit table nor has a preset position: the chore
// parks with it instead of walking nowhere. It is an ErrNoNPC (errors.Is), so existing handling stays.
var ErrNoNPCPreset = fmt.Errorf("%w: not in the unit table and no preset position", ErrNoNPC)

// NPCPresets returns the NPC presets of a town level from the monster presets of "debug levelmonsters". On d2d a
// unit exists only once its room is up (a town NPC in Kurast Docktown is missing on arrival), but the preset list
// carries every room's units with their cell position (S: docs/probes/town-npc-presets-2026-12-04.md for what the
// live reply showed). Only the classes of the act's town table are kept; sub maps level cells to the absolute
// subtiles of this game (the caller's offset). Nil when level is not a town.
func NPCPresets(level int, ps []d2dctl.MonsterPreset, sub func(x, y float64) d2map.Point) []d2map.Preset {
	a := ActOfLevel(level)
	if a == nil {
		return nil
	}
	want := map[int]bool{}
	for _, c := range a.NPCClasses() {
		want[c] = true
	}
	var out []d2map.Preset
	for _, p := range ps {
		if p.Kind != "monster" || !want[p.ID] {
			continue
		}
		out = append(out, d2map.Preset{Kind: d2map.PresetNPC, ID: p.ID, Pos: sub(p.X, p.Y), Name: p.Name})
	}
	return out
}

// Bounds of the wait for the level presets after an entry (U: lab arms of 2026-12-24, docs/research/sl-resupply-stall-2026-12-24.md;
// successful arrivals logged the presets within 0.1 to 2 s).
const (
	presetWait = 8 * time.Second
	presetPoll = 500 * time.Millisecond
)

// mapRefresher is the part of the navigator that reads the level again: RefetchMap drops the rate limit of the world,
// RefreshMap observes and returns the level map. On d2d Env.World is nil, so this is the only way a town sees the
// presets (V: internal/nav/nav.go RefreshMap, internal/nav/roam.go RefetchMap; d2dworld refetches a standing hero
// never, internal/d2dworld/world.go due()).
type mapRefresher interface {
	RefetchMap()
	RefreshMap() *d2map.LevelMap
}

// presets lists the preset units of the current level: the test seam, the Env's tracker, or the navigator's world.
// force makes the d2d world read the level again first.
func (t *Town) presets(force bool) []d2map.Preset {
	switch {
	case t.presetsFn != nil:
		return t.presetsFn()
	case t.e.World != nil:
		_, _ = t.e.World.Update()
		if lm := t.e.World.Current(); lm != nil {
			return lm.Presets
		}
	default:
		if r, ok := t.mv.(mapRefresher); ok {
			if force {
				r.RefetchMap()
			}
			if lm := r.RefreshMap(); lm != nil {
				return lm.Presets
			}
		}
	}
	return nil
}

// awaitPreset waits (bounded, logged) for the level presets to name one of classes and returns its position, so the
// walk to an NPC that is neither in the unit table nor in the presets does not fail the same lookup again and again
// while the hero stands in town (the d2d world loads the presets at the fetch of the arrival and refetches only after
// a walk). ErrNoNPCPreset when they never come; an error naming the area when it is not a known town.
func (t *Town) awaitPreset(ctx context.Context, classes []int) (input.Point, error) {
	s, err := t.current()
	if err != nil {
		return input.Point{}, err
	}
	area := s.Player.Area
	if s.Player.InTown() && ActOfLevel(area) == nil {
		return input.Point{}, fmt.Errorf("town: no act table for town level %d", area)
	}
	for waited := time.Duration(0); ; waited += presetPoll {
		if p := t.presetPos(d2map.PresetNPC, classes, waited > 0); p != (input.Point{}) {
			if waited > 0 {
				t.e.Log.Info("npc: presets arrived", "area", area, "classes", classes, "waitedMs", waited.Milliseconds())
			}
			return p, nil
		}
		if waited >= presetWait {
			t.e.Log.Warn("npc: no preset position after waiting", "area", area, "classes", classes, "waitedMs", waited.Milliseconds())
			return input.Point{}, ErrNoNPCPreset
		}
		if waited == 0 {
			t.e.Log.Info("npc: not in the unit table and no preset yet, waiting for the level presets", "area", area, "classes", classes)
		}
		if err := ctx.Err(); err != nil {
			return input.Point{}, err
		}
		t.e.Clock.Sleep(presetPoll)
	}
}
