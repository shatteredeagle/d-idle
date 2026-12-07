package nav

import (
	"context"
	"math"
	"sort"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// The single obstacle handler of the transition executor (card navexec). It replaces the chain of door selectors the old
// ExitTo tried in a fixed order (contactDoor, openGateDoor with pickDoor/doorBetween/doorOnPath/doorOnTheWay, openDoorAtGate,
// the door toward an unproven strip, doorAfterShortWalk, breakBlockers) with one rule, run on the obstacle kinds of the row:
//
//  1. goals are every way to the target the map shows (tile exits and border gaps, also the ones marked bad, the closed
//     contact rectangles, the unproven strips); if a plan reaches one there is nothing in the way;
//  2. otherwise plan on a copy of the grid with every untried obstacle opened (doors a 5x5 box, breakables 3x3) and take the
//     first obstacle the plan meets on a cell that is blocked in the real grid: the next one to open, wherever it stands;
//  3. at an unproven border gate the hero stands at, a door within gateDoorNear of the gate shuts it (the notch door);
//  4. no plan even through every obstacle: the obstacle the hero's part touches that is nearest to the goal, else walk to
//     the reachable cell nearest the goal once so its rooms come up (approachGate).
//
// The act is the same for every row: a door is used (useDoorAt), a breakable is broken (breakAt). Both are bounded per call.

// obstacleUnit is a door or a breakable object of the hero's level.
type obstacleUnit struct {
	at    input.Point
	class int
	id    uint32
	door  bool
}

// obstacleUnits lists the untried obstacles of the row's kinds on the current level: the level map's presets and the
// snapshot's objects (the snapshot carries the unit id a preset lacks).
func (n *Navigator) obstacleUnits(o *obs, t Transition) []obstacleUnit {
	var out []obstacleUnit
	add := func(at input.Point, class int, id uint32) {
		door := t.doors() && n.isDoorClass(class)
		brk := !door && t.breakables() && n.isBreakableClass(class)
		if !door && !brk {
			return
		}
		limit := maxDoorTries
		if brk {
			limit = maxBreakTries
		}
		if n.doorTried[d2map.Point{X: at.X, Y: at.Y}] >= limit || door && doorAlreadyOpen(o.lm, at.X, at.Y) {
			return
		}
		for i := range out {
			if dist(out[i].at, at) <= 2 && out[i].class == class {
				if out[i].id == 0 {
					out[i].id = id
				}
				return
			}
		}
		out = append(out, obstacleUnit{at: at, class: class, id: id, door: door})
	}
	for _, p := range o.lm.Presets {
		if p.Kind == d2map.PresetObject {
			add(input.Point{X: p.Pos.X, Y: p.Pos.Y}, p.ID, 0)
		}
	}
	if o.snap != nil {
		for i := range o.snap.Objects {
			u := &o.snap.Objects[i]
			add(input.Point{X: u.X, Y: u.Y}, u.Class, u.ID)
		}
	}
	return out
}

// obstacleGoals are the points toward t.To the hero wants to reach: every gate candidate (bad ones too), the middle of
// every contact rectangle toward it and the unproven gates; nearest first.
func (n *Navigator) obstacleGoals(o *obs, levelNo int) []obstacleGoal {
	var out []obstacleGoal
	for _, g := range n.gateCands(o, levelNo) {
		out = append(out, obstacleGoal{g.at, 3})
	}
	for _, a := range o.lm.Adjacent {
		if a.LevelNo == levelNo && !a.Contact.Empty() {
			out = append(out, obstacleGoal{input.Point{X: a.Contact.X + a.Contact.W/2, Y: a.Contact.Y + a.Contact.H/2}, 0})
		}
	}
	for _, g := range n.unprovenGates(o, levelNo) {
		out = append(out, obstacleGoal{g.at, 0})
	}
	sort.SliceStable(out, func(i, j int) bool { return dist(o.pos, out[i].at) < dist(o.pos, out[j].at) })
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

// obstacleGoal is a point toward the target and how near to it a walkable cell must lie for the goal to count as reached
// (a gate is planned to with a tolerance of 3, a contact or strip cell must itself be open).
type obstacleGoal struct {
	at  input.Point
	tol int
}

// obstacleGoalLimit bounds the goals a freed plan is tried to.
const obstacleGoalLimit = 4

// pickObstacle applies rules 1 to 4 (without the approach walk). reachable reports that a goal is reachable as the grid is.
func (n *Navigator) pickObstacle(o *obs, goals []obstacleGoal, units []obstacleUnit, atGate *gate) (u obstacleUnit, found, reachable bool) {
	if len(goals) == 0 || o.lm == nil || o.lm.Grid == nil {
		return obstacleUnit{}, false, false
	}
	tn := n.tune()
	n.planMu.Lock()
	f := n.fieldFor(o.lm)
	f.ClearDyn()
	sx, sy, ok := f.nearestWalkable(o.pos.X, o.pos.Y, 8)
	var here []int32
	if ok {
		here = floodHops(f, sx, sy)
		for _, g := range goals {
			if gx, gy, ok := f.nearestWalkable(g.at.X, g.at.Y, g.tol); ok && here[f.idx(gx, gy)] >= 0 {
				reachable = true
				break
			}
		}
	}
	n.planMu.Unlock()
	if !ok {
		return obstacleUnit{}, false, false
	}
	if atGate != nil {
		// rule 3: standing at an unproven gate, a door that shuts the gate itself
		best, bestD := obstacleUnit{}, gateDoorNear+1
		for _, c := range units {
			if d := dist(c.at, atGate.at); c.door && d < bestD {
				best, bestD, found = c, d, true
			}
		}
		if found {
			return best, true, reachable
		}
	}
	if reachable || len(units) == 0 {
		return obstacleUnit{}, false, reachable
	}
	// rule 2: the first obstacle on the plan through every obstacle
	g := o.lm.Grid.Clone()
	for _, c := range units {
		r := 1
		if c.door {
			r = doorBox
		}
		box := d2map.Rect{X: c.at.X - r, Y: c.at.Y - r, W: 2*r + 1, H: 2*r + 1}
		g.SetBlock(box, make([]uint16, box.W*box.H))
	}
	n.planMu.Lock()
	ff := buildField(g, o.lm.Rect, tn.WallClearance, tn.WallWeight)
	fx, fy, fok := ff.nearestWalkable(o.pos.X, o.pos.Y, 8)
	var path []int32
	if fok {
		for i, goal := range goals {
			if i >= obstacleGoalLimit {
				break
			}
			gx, gy, ok := ff.nearestWalkable(goal.at.X, goal.at.Y, 6)
			if !ok {
				continue
			}
			cells, partial := n.pl.Plan(ff, fx, fy, gx, gy, 2, 1)
			if !partial && len(cells) > 0 {
				path = cells
				break
			}
		}
	}
	var pts []input.Point
	for _, c := range path {
		x, y := ff.pt(c)
		pts = append(pts, input.Point{X: x, Y: y})
	}
	n.planMu.Unlock()
	for _, p := range pts {
		if !o.lm.Grid.Known(p.X, p.Y) || o.lm.Grid.Walkable(p.X, p.Y) {
			continue
		}
		best, bestD := obstacleUnit{}, math.MaxFloat64
		for _, c := range units {
			if d := dist(c.at, p); d < bestD {
				best, bestD = c, d
			}
		}
		if bestD <= float64(doorBox)*2 {
			return best, true, false
		}
		break // a wall cell no obstacle explains: the freed plan squeezed past a corner, use rule 4
	}
	// rule 4: the obstacle the hero's part touches that is nearest to the goal, nearer to it than the hero
	n.planMu.Lock()
	defer n.planMu.Unlock()
	f = n.fieldFor(o.lm)
	f.ClearDyn()
	goal := goals[0].at
	best, bestD := obstacleUnit{}, dist(o.pos, goal)
	for _, c := range units {
		near := math.MaxFloat64
		for i, h := range here {
			if h < 0 {
				continue
			}
			x, y := f.pt(int32(i))
			near = math.Min(near, dist(input.Point{X: x, Y: y}, c.at))
		}
		if near > gateDoorReach {
			continue
		}
		if dg := dist(c.at, goal); dg < bestD {
			best, bestD, found = c, dg, true
		}
	}
	return best, found, false
}

// clearObstacle is the single obstacle handler: it picks the next obstacle between the hero and the gate toward t.To and
// opens it (use or break). first is the no-gate pass of the executor, which may also walk toward a cut-off gate to load
// its rooms. It reports whether it acted; the error is ErrBlockedByObjects when breakables seal the way and all were tried.
func (n *Navigator) clearObstacle(ctx context.Context, o *obs, t Transition, atGate *gate, first bool) (bool, error) {
	if t.Obstacle.Kind == ObsNone {
		return false, nil
	}
	goals := n.obstacleGoals(o, t.To)
	if len(goals) == 0 {
		return false, nil
	}
	units := n.obstacleUnits(o, t)
	u, found, reachable := n.pickObstacle(o, goals, units, atGate)
	if !found {
		if reachable {
			return false, nil
		}
		if t.breakables() {
			if spent := n.blockers(o, t.To, true); len(spent) > 0 && len(n.blockersOnTheWay(o, t.To)) == 0 {
				return false, blockedErr(t.To, spent)
			}
		}
		if first {
			if cands := n.gateCands(o, t.To); len(cands) > 0 && n.approachGate(ctx, o, t.To, cands[0]) {
				return true, nil
			}
			if us := n.unprovenGates(o, t.To); len(us) > 0 && n.approachGate(ctx, o, t.To, us[0]) {
				return true, nil
			}
			n.logNoDoor(o, t.To, []gate{{at: goals[0].at}})
		}
		return false, nil
	}
	if u.door {
		n.log.Info("nav: obstacle on the way to the gate: a door", "to", t.To, "kind", t.Kind, "door", u.at, "class", u.class, "from", o.pos)
		return n.useDoorAt(ctx, o, u.at, t.To), nil
	}
	n.log.Info("nav: obstacle on the way to the gate: a breakable object", "to", t.To, "kind", t.Kind, "object", u.at, "class", u.class, "from", o.pos)
	n.breakAt(ctx, o, blocker{at: u.at, class: u.class, id: u.id}, t.To)
	return true, nil
}
