package town

import (
	"fmt"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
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
