package combat

import (
	"context"
	"fmt"
	"math"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Hammer standing spots (card hammerspot; idea from the SoloLeveling Blessed Hammer helper, offsets and rule ours). Blessed
// Hammer spirals outward from the hero, so a hero standing on a free cell a few subtiles from the target at a fixed
// angle makes the spiral cross it; a walking target needs a farther spot because it closes in. The offsets are profile
// data (Profile.HammerSpots), polar around the target: Dist subtiles at Deg degrees (0 = east, counter-clockwise on the
// subtile grid). hammerSpot is the pure chooser; hammerTick calls it from the fight loop (card wiring; the cast aim stays
// the target, see stance.go: whether the clicked point of the hammer matters is the live look H1). U: the numbers are first guesses.

// SpotOffset is one standing spot around the target.
type SpotOffset struct {
	Dist int `json:"dist"`
	Deg  int `json:"deg"`
}

// SpotRule is the spot set of one area skill.
type SpotRule struct {
	Name string `json:"name"`
	// Still are the spots against a standing target, Walking against a moving one, in order of preference.
	Still   []SpotOffset `json:"still"`
	Walking []SpotOffset `json:"walking"`
	// BigExtra widens every spot by this many subtiles against a big target (a monster with a large collision size).
	BigExtra int    `json:"bigExtra,omitempty"`
	Source   string `json:"source"` // V, S or U first
}

func validateSpots(ps []Profile) error {
	for i := range ps {
		p := &ps[i]
		seen := map[string]bool{}
		for _, r := range p.HammerSpots {
			switch {
			case r.Name == "" || seen[r.Name]:
				return fmt.Errorf("profile %q: hammerSpots row %q missing or twice", p.ProfileID(), r.Name)
			case len(r.Still) == 0 || len(r.Walking) == 0:
				return fmt.Errorf("profile %q: hammerSpots row %q needs still and walking spots", p.ProfileID(), r.Name)
			case r.BigExtra < 0:
				return fmt.Errorf("profile %q: hammerSpots row %q: bigExtra below 0", p.ProfileID(), r.Name)
			case !validSource(r.Source):
				return fmt.Errorf("profile %q: hammerSpots row %q needs a source tag (V, S or U)", p.ProfileID(), r.Name)
			}
			for _, o := range append(append([]SpotOffset(nil), r.Still...), r.Walking...) {
				if o.Dist < 1 || o.Deg < 0 || o.Deg >= 360 {
					return fmt.Errorf("profile %q: hammerSpots row %q: spot %+v needs dist >= 1 and deg 0..359", p.ProfileID(), r.Name, o)
				}
			}
			seen[r.Name] = true
		}
	}
	return nil
}

// hammerSpot picks the standing spot: among the row's spots for the target's motion that are free (reachable), the one
// nearest the hero, ties by row order. ok false when none is free: the caller then casts where it stands.
func hammerSpot(r *SpotRule, hero, target input.Point, walking, big bool, free func(input.Point) bool) (input.Point, bool) {
	offs := r.Still
	if walking {
		offs = r.Walking
	}
	best, bestD, found := hero, math.MaxFloat64, false
	for _, o := range offs {
		d := o.Dist
		if big {
			d += r.BigExtra
		}
		a := float64(o.Deg) * math.Pi / 180
		c := input.Point{X: target.X + int(math.Round(math.Cos(a)*float64(d))), Y: target.Y + int(math.Round(math.Sin(a)*float64(d)))}
		if free != nil && !free(c) {
			continue
		}
		if dd := pdist(hero, c); dd < bestD {
			best, bestD, found = c, dd, true
		}
	}
	return best, found
}

// hammerState is the fight's memory of the standing-spot steps (hammerTick).
type hammerState struct {
	at    time.Time // last step
	steps int       // steps taken, for the log and the tests
}

const (
	hammerStepGap  = 2 * time.Second // at least this long between two spot steps
	hammerMaxWalk  = 8               // the target must be within this many subtiles: the hero never walks across the room for a spot
	hammerSlack    = 1.5             // the hero within this of the spot stands still
	hammerContact  = 3.0             // a hostile this close (melee contact) cancels the step: swings and potions come first
	monModeWalking = 2               // monmode.txt WL (S: the walking mode of a monster; Run is not used by ground monsters in 1.14d)
)

// HammerSteps is the number of standing-spot steps the fight took. Safe only from the fight goroutine.
func (f *Fighter) HammerSteps() int { return f.hammer.steps }

// hammerTick is the fight-loop hook after the stance: with a profile that carries a spot row for the attack skill it
// would cast, and a target within hammerMaxWalk, it steps to the free spot the row names (hammerSpot) instead of casting
// from where it stands. It is skipped when anything stands in melee contact, when a step ran within hammerStepGap, when
// the fight did not cast recently (evadeOK: the casts always come first) and in a retreat or pin. true = the tick was
// spent on the step. The cast aim stays the target (H1 is a live look). Runs only with the delivery driver on
// (combat.deliveryUpkeep 2, the default).
func (f *Fighter) hammerTick(ctx context.Context, snap *d2.Snapshot, tg *Target, st *fightState) (bool, error) {
	p := snap.Player
	if p == nil || f.mv == nil || f.upkeepMode() < 2 || p.InTown() {
		return false, nil
	}
	rows := f.profileFor(p).HammerSpots
	if len(rows) == 0 || !f.mayEvade() || !f.evadeOK(st) || f.now().Sub(f.hammer.at) < hammerStepGap {
		return false, nil
	}
	var row *SpotRule
	for _, sp := range f.attackSkills(p) {
		for i := range rows {
			if rows[i].Name == sp.Name && f.skillReady(sp) {
				row = &rows[i]
			}
		}
		if row != nil {
			break
		}
	}
	if row == nil || tg.Dist > hammerMaxWalk {
		return false, nil
	}
	for _, h := range Hostiles(snap, f.hostileCtx(p)) {
		if h.Dist <= hammerContact {
			return false, nil
		}
	}
	hero := input.Point{X: p.X, Y: p.Y}
	target := input.Point{X: tg.Unit.X, Y: tg.Unit.Y}
	big := tg.Mon != nil && tg.Boss
	spot, ok := hammerSpot(row, hero, target, tg.Unit.Mode == monModeWalking, big, f.valid)
	if !ok || pdist(hero, spot) <= hammerSlack {
		return false, nil
	}
	f.hammer.at = f.now()
	f.hammer.steps++
	f.decision(st, "hammerspot", row.Name)
	f.info("hammer spot", "skill", row.Name, "to", spot, "target", tg.Name, "dist", tg.Dist)
	return true, f.evade(ctx, hero, spot)
}
