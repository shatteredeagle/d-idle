package nav

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// Card navbreak (review 2026-12-04 section 11, seed 242 Jail Level 3): a random object group (barrels, one in four
// exploding) is placed when a room comes up and can seal a doorway; the plan then finds the gate "on the map but not
// reachable" and the step parks as cut_off. A player smashes the barrels. blockersOnTheWay says which breakable objects
// stand between the hero and a gate; breakBlockers walks next to the nearest and operates it, the planner reads the grid
// again. UNVERIFIED live: that an interact clears a barrel's footprint in d2d (S from the fork's objgroups source).

// ErrBlockedByObjects is returned when the gate is reachable only through breakable objects that were operated the
// allowed number of times and still stand (or could not be reached). It wraps ErrNoPath, so callers that park on
// "no path" keep working and the cause text names the objects.
var ErrBlockedByObjects = fmt.Errorf("%w: cause=blocked_by_objects", ErrNoPath)

// maxBreakTries is how often one object is operated before it counts as unbreakable.
const maxBreakTries = 2

// isBreakableClass: objects.txt names the object a Barrel (and the exploding one). A name rule stays until the data has
// an operate-function column for it (U: which column says "a hit removes it").
func (n *Navigator) isBreakableClass(class int) bool {
	if n.breakFn != nil {
		return n.breakFn(class)
	}
	if n.e == nil || n.e.Data == nil {
		return false
	}
	ob := n.e.Data.ObjectByID(class)
	return ob != nil && strings.Contains(strings.ToLower(ob.Name), "barrel")
}

// blocker is a breakable object between the hero and a gate.
type blocker struct {
	at    input.Point
	class int
	id    uint32 // the unit id when the snapshot lists the object
	dist  float64
}

// blockersOnTheWay lists the breakable objects whose removal opens a way from o.pos to the gate toward levelNo: the plan
// with every breakable object's cells freed must exist while the plan on the grid as it is does not. The list holds the
// objects that lie on that freed plan, nearest to the hero first (exploding barrels last). Empty when nothing breakable
// helps.
func (n *Navigator) blockersOnTheWay(o *obs, levelNo int) []blocker {
	return n.blockers(o, levelNo, false)
}

// blockers is blockersOnTheWay; withSpent keeps the objects already operated maxBreakTries times.
func (n *Navigator) blockers(o *obs, levelNo int, withSpent bool) []blocker {
	cands := n.gateCands(o, levelNo)
	if len(cands) == 0 || o.lm == nil || o.lm.Grid == nil {
		return nil
	}
	var all []blocker
	add := func(at input.Point, class int, id uint32) {
		if n.isBreakableClass(class) && (withSpent || n.doorTried[d2map.Point{X: at.X, Y: at.Y}] < maxBreakTries) {
			all = append(all, blocker{at: at, class: class, id: id})
		}
	}
	for _, p := range o.lm.Presets {
		if p.Kind == d2map.PresetObject {
			add(input.Point{X: p.Pos.X, Y: p.Pos.Y}, p.ID, 0)
		}
	}
	if o.snap != nil {
		for i := range o.snap.Objects {
			u := &o.snap.Objects[i]
			dup := false
			for i := range all {
				b := &all[i]
				if dist(b.at, input.Point{X: u.X, Y: u.Y}) <= 2 {
					dup = true
					// a preset has no unit id; the listed object at the same spot carries the one Interact needs (d2dsrc:
					// NPCIDBase + preset index), without it the interact is refused and the gate stays sealed
					if b.id == 0 && b.class == u.Class {
						b.id = u.ID
					}
				}
			}
			if !dup {
				add(input.Point{X: u.X, Y: u.Y}, u.Class, u.ID)
			}
		}
	}
	if len(all) == 0 {
		return nil
	}
	// closed doors are the door rules' business (openGateDoor runs first and opens them in turn); the freed plan treats them
	// as open so a chain of doors and barrels is seen as one way
	var shut []input.Point
	for _, p := range o.lm.Presets {
		if p.Kind == d2map.PresetObject && n.isDoorClass(p.ID) {
			shut = append(shut, input.Point{X: p.Pos.X, Y: p.Pos.Y})
		}
	}
	if r0, err := n.plan(o.lm, o.pos, cands[0].at, 4, nil, 0); err == nil && !r0.partial {
		return nil // the grid as it is reaches the gate: nothing is in the way
	}
	freed := *o.lm
	freed.Grid = o.lm.Grid.Clone()
	free := func(at input.Point) {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if _, ok := freed.Grid.Flags(at.X+dx, at.Y+dy); ok {
					freed.Grid.SetBlock(d2map.Rect{X: at.X + dx, Y: at.Y + dy, W: 1, H: 1}, []uint16{0})
				}
			}
		}
	}
	for _, b := range all {
		free(b.at)
	}
	for _, d := range shut {
		free(d)
	}
	res, err := n.plan(&freed, o.pos, cands[0].at, 4, nil, 0)
	if err != nil || res.partial {
		return nil
	}
	var out []blocker
	for _, b := range all {
		if onPath(res.wps, o.pos, b.at, 3) {
			b.dist = dist(o.pos, b.at)
			out = append(out, b)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ei, ej := n.isExplosive(out[i].class), n.isExplosive(out[j].class)
		if ei != ej {
			return !ei
		}
		return out[i].dist < out[j].dist
	})
	return out
}

func (n *Navigator) isExplosive(class int) bool {
	if n.e == nil || n.e.Data == nil {
		return false
	}
	ob := n.e.Data.ObjectByID(class)
	return ob != nil && strings.Contains(strings.ToLower(ob.Name), "explod")
}

// onPath: p lies within r of the polyline start, wps...
func onPath(wps []input.Point, start, p input.Point, r float64) bool {
	prev := start
	for _, w := range wps {
		l := dist(prev, w)
		steps := int(l) + 1
		for k := 0; k <= steps; k++ {
			f := float64(k) / float64(steps)
			q := input.Point{X: prev.X + int(f*float64(w.X-prev.X)), Y: prev.Y + int(f*float64(w.Y-prev.Y))}
			if dist(q, p) <= r {
				return true
			}
		}
		prev = w
	}
	return false
}

// breakBlockers operates the nearest breakable object that seals the way to the gate. It reports whether it acted (the
// caller observes again); the error is ErrBlockedByObjects when objects seal the way and every one has been tried.
func (n *Navigator) breakBlockers(ctx context.Context, o *obs, levelNo int) (bool, error) {
	bl := n.blockersOnTheWay(o, levelNo)
	if len(bl) == 0 {
		if spent := n.blockers(o, levelNo, true); len(spent) > 0 {
			return false, blockedErr(levelNo, spent) // they were all operated and still seal the way
		}
		return false, nil
	}
	n.log.Info("nav: breakable objects seal the way to the gate, breaking one", "to", levelNo, "object", bl[0].at, "class", bl[0].class, "from", o.pos, "sealing", len(bl))
	n.breakAt(ctx, o, bl[0], levelNo)
	return true, nil
}

// breakAt walks next to the breakable object b, operates it once and lets the planner re-read the grid; the attempt is
// booked in doorTried (maxBreakTries bounds it). Shared by breakBlockers and the transition executor's obstacle handler.
func (n *Navigator) breakAt(ctx context.Context, o *obs, b blocker, levelNo int) {
	if n.doorTried == nil {
		n.doorTried = map[d2map.Point]int{}
	}
	n.doorTried[d2map.Point{X: b.at.X, Y: b.at.Y}]++
	err := n.walk(ctx, func(*obs) (input.Point, float64, error) { return b.at, 5, nil }, goalOpts(b.at, false))
	if err != nil && !errors.Is(err, ErrAlreadyThere) {
		n.log.Info("nav: could not reach the breakable object", "err", err, "to", levelNo)
		return
	}
	tg := input.Target{Type: uint32(d2.TypeObject), ID: b.id, Pos: b.at}
	if ierr := n.in.Interact(tg); ierr != nil {
		n.log.Info("nav: break interact failed", "err", ierr)
	}
	for waited := time.Duration(0); waited < doorOpenWait; waited += doorOpenPoll {
		n.clk.Sleep(doorOpenPoll)
		if r, ok := n.w.(interface{ Refetch() }); ok {
			r.Refetch()
		}
		n.invalidate()
	}
}

// blockedErr is the error ExitTo returns when objects seal the way and none can be broken any more.
func blockedErr(levelNo int, bl []blocker) error {
	var at []string
	for _, b := range bl {
		at = append(at, fmt.Sprintf("class %d at %v", b.class, b.at))
	}
	return fmt.Errorf("%w: gate to level %d is sealed by %s", ErrBlockedByObjects, levelNo, strings.Join(at, ", "))
}

func isNoPath(err error) bool  { return errors.Is(err, ErrNoPath) }
func isBlocked(err error) bool { return errors.Is(err, ErrBlockedByObjects) }
