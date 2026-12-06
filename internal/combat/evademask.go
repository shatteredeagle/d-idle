package combat

import (
	"context"

	"d2lod-bot/internal/input"
)

// Card evademask (idea from the SoloPlay evasive-move guard: precast, pickup and the town worker are off around every
// evasive move). The mask is a context mark: every walk an evasive step starts (kite, dodge, melee back-off, crowd
// retreat) carries input.WithEvasive, and the navigator then runs no town portal escape and no mana refill inside it.
// The fight loop's own interlude (gold grab), upkeep and precast run between ticks, never inside a step, so they
// cannot interrupt one; the safety decision order is untouched.
func evasiveCtx(ctx context.Context) context.Context { return input.WithEvasive(ctx) }
