package d2dworld

import (
	"context"
	"errors"
	"slices"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2map"
)

// DoorLister is the optional part of a Verbs that has the fork's read-only "debug doors" (card doorsverb, fork branch
// didle/navtruth-20261204): the doors of the level and of its linked neighbours with their owner, footprint and mode.
type DoorLister interface {
	Doors(ctx context.Context, level int) (*d2dctl.Doors, error)
}

// mergeDoors replaces the level's door list with the engine's own rows when the fork has the verb, neighbours' doors
// included (the Cathedral's door to the Inner Cloister is the Inner Cloister's: no preset of this level lists it), and marks
// the neighbours whose shut door stands against this level (LevelMap.FarSideDoor). Without the verb, with a reply the engine
// cut (truncated) or on any error the list stays what the object presets made it: linkedHypotheses, contactDoor and
// pickDoor are the fallback for older engines. Only with Options.LayoutRead on, like the other fork reads.
func (w *World) mergeDoors(ctx context.Context, l *lvl, sub func(x, y float64) d2map.Point) {
	if w.o.LayoutRead == nil || !w.o.LayoutRead() || w.doorsMissing {
		return
	}
	dl, ok := w.v.(DoorLister)
	if !ok {
		return
	}
	doc, err := dl.Doors(ctx, 0)
	if err != nil {
		var ce *d2dctl.CmdError
		if errors.As(err, &ce) {
			w.doorsMissing = true // "err unknown debug verb": an older engine, do not ask again
			w.logf("d2dworld: no debug doors verb (%v): the door presets and the border inference stay", err)
		} else {
			w.logf("d2dworld: debug doors level %d: %v", l.own.Level, err)
		}
		return
	}
	if doc.Truncated {
		w.logf("d2dworld: debug doors level %d truncated at %d of %d: the list is not used", l.own.Level, len(doc.Rows), doc.Total)
		return
	}
	l.m.Doors = l.m.Doors[:0]
	l.m.FarSideDoor = nil
	for _, r := range doc.Rows {
		d := d2map.Door{
			Class: r.Class, Pos: d2map.Point{X: l.ox + r.SX, Y: l.oy + r.SY}, Room: r.Room, Built: r.Built,
			Verb: true, W: r.W, H: r.H, Mode: r.Mode, Pair: slices.Clone(r.Pair),
		}
		if r.Owner != l.own.Level {
			d.Owner = r.Owner
		}
		l.m.Doors = append(l.m.Doors, d)
		if d.Owner != 0 && d.Shut() && slices.Contains(d.Pair, l.own.Level) {
			if l.m.FarSideDoor == nil {
				l.m.FarSideDoor = map[int]bool{}
			}
			l.m.FarSideDoor[d.Owner] = true
		}
	}
	if sig := doorsSig(doc); sig != w.doorsLogged {
		w.doorsLogged = sig // diagnostics only on change: the verb is read at every fetch
		w.logf("d2dworld: debug doors level %d: %d doors (%v), far-side doors %v", l.own.Level, len(doc.Rows), doc.Owners, l.m.FarSideDoor)
	}
}

func doorsSig(d *d2dctl.Doors) string {
	b := make([]byte, 0, 4*len(d.Rows))
	for _, r := range d.Rows {
		b = append(b, byte(r.Owner), byte(r.Class), byte(r.SX), byte(r.SY))
	}
	return string(b)
}

// doorCells appends the cells a shut door closes in the planner grid: the 3 x 3 square the preset stamp has always used, and
// for a door of the verb its footprint (W x H subtiles centred on Pos, the engine's rectangle: objects.txt SizeX x SizeY from
// x - W/2) as well, so a 9 x 1 door closes 9 cells and a 1 x 7 door 7.
func doorCells(d d2map.Door, add func(x, y int)) {
	for dy := -doorHalf; dy <= doorHalf; dy++ {
		for dx := -doorHalf; dx <= doorHalf; dx++ {
			add(d.Pos.X+dx, d.Pos.Y+dy)
		}
	}
	if d.Verb && (d.W > 3 || d.H > 3) {
		for y := d.Pos.Y - d.H>>1; y < d.Pos.Y-d.H>>1+d.H; y++ {
			for x := d.Pos.X - d.W>>1; x < d.Pos.X-d.W>>1+d.W; x++ {
				add(x, y)
			}
		}
	}
}
