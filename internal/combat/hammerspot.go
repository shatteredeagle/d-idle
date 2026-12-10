package combat

import (
	"fmt"
	"math"

	"d2lod-bot/internal/input"
)

// Hammer standing spots (card hammerspot; idea from the SoloLeveling Blessed Hammer helper, offsets and rule ours). Blessed
// Hammer spirals outward from the hero, so a hero standing on a free cell a few subtiles from the target at a fixed
// angle makes the spiral cross it; a walking target needs a farther spot because it closes in. The offsets are profile
// data (Profile.HammerSpots), polar around the target: Dist subtiles at Deg degrees (0 = east, counter-clockwise on the
// subtile grid). hammerSpot is the pure chooser; standSpot calls it from the fight for a row with Stand set (card palskills),
// which walks to the spot before the cast, at most spotMovesMax times per target. The cast aim stays the target (see
// stance.go: whether the clicked point of the hammer matters is the live look H1). U: the numbers are first guesses.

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
	BigExtra int `json:"bigExtra,omitempty"`
	// Stand wires the row into the fight (standSpot): off = the chooser stays unused. Ships off until the arena pair
	// of card palskills shows the spiral landing more (live look H1 is still open).
	Stand  bool   `json:"stand,omitempty"`
	Source string `json:"source"` // V, S or U first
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

// monModeWalk is the monster walk mode (D2BS Constants, U).
const monModeWalk = 2

// spotMovesMax bounds the walks to a standing spot per target: the target keeps moving, so the spot is a few tries, not a chase.
const spotMovesMax = 3

// spotRuleFor is the profile's spot row of the skill (nil: none).
func spotRuleFor(pr *Profile, name string) *SpotRule {
	if pr == nil {
		return nil
	}
	for i := range pr.HammerSpots {
		if pr.HammerSpots[i].Name == name {
			return &pr.HammerSpots[i]
		}
	}
	return nil
}

// standSpot is the spot the hero should walk to before casting skill name at tg: ok false when the profile has no
// wired row, the hero already stands on the ring of the row (within one subtile of an offset distance) or no spot is
// free.
func (f *Fighter) standSpot(pr *Profile, name string, me input.Point, tg Target) (input.Point, bool) {
	r := spotRuleFor(pr, name)
	if r == nil || !r.Stand {
		return input.Point{}, false
	}
	target := input.Point{X: tg.Unit.X, Y: tg.Unit.Y}
	walking := tg.Unit.Mode == monModeWalk
	offs := r.Still
	if walking {
		offs = r.Walking
	}
	d := pdist(me, target)
	for _, o := range offs {
		want := float64(o.Dist)
		if tg.Boss {
			want += float64(r.BigExtra)
		}
		if d >= want-1 && d <= want+1 {
			return input.Point{}, false
		}
	}
	return hammerSpot(r, me, target, walking, tg.Boss, f.validApproach)
}
