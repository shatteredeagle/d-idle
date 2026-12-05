package d2dctl

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Door is one row of the private fork's "debug doors" (card doorsverb, fork branch didle/navtruth-20261204): a door of
// the current level or of a level linked past its edge, with the level that OWNS it (the Cathedral's door to the Inner
// Cloister is in the Inner Cloister's own object list). V: the row layout is the fork's, read from its source and
// recorded replies; see docs/probes/doors-verb-2026-12-04.md.
type Door struct {
	Owner  int     // Levels.txt Id of the level whose object list holds the door
	Near   bool    // owned by a neighbour (via=near), else by the current level
	Npc    int     // index in the owner's object list (levelmap / objectlist), -1 not built
	Unit   int     // DS1 preset unit index of the owner, -1 unknown
	Class  int     // objects.txt Id
	Kind   string  // door, trapdoor, secret, slime, gate
	CX, CY float64 // cells in the OWNER's frame
	SX, SY int     // subtile in the CURRENT level's frame (what "debug blocked" answers in)
	W, H   int     // footprint, subtiles (objects.txt SizeX x SizeY)
	Orient string  // h (wider than tall), v, sq
	Mode   string  // NU OP ON S1..S5, or unbuilt (a preset of a room not up)
	Built  bool    // a made object exists
	Room   int     // the owner's room index, -1 unknown
	RoomUp bool    // that room is in play
	Locked bool    // mode S4: takes a key
	Hidden bool
	Pair   []int // the other levels (the current one included) whose rectangle lies within 3 cells of the door
}

// Closed reports whether the door blocks walking now: shut (NU), locked (S4/S5 are not used by doors but kept shut) or not
// built yet (a preset of a room not up gets its footprint when the room comes up, V: probe doc). Open (ON) and opening (OP)
// do not.
func (d Door) Closed() bool { return d.Mode != "ON" && d.Mode != "OP" }

// Doors is the reply of "debug doors": the rows and the footer.
type Doors struct {
	Rows      []Door
	Total     int  // doors that existed (Rows is capped by the engine)
	Truncated bool // the engine capped the list
	Owners    map[int]int
}

// ErrNoDoors is returned when the reply is not the verb's rows (an engine without it answers "err unknown debug verb").
var ErrNoDoors = errors.New("d2dctl: no doors reply")

// ParseDoors reads a "debug doors" reply.
func ParseDoors(r *Reply) (*Doors, error) {
	if r == nil || !strings.HasPrefix(strings.TrimSpace(r.Rest), "doors=") {
		return nil, ErrNoDoors
	}
	d := &Doors{Owners: map[int]int{}}
	for _, kv := range strings.Fields(r.Rest) {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch k {
		case "total":
			d.Total, _ = strconv.Atoi(v)
		case "truncated":
			d.Truncated = v == "1"
		case "owners":
			for _, p := range strings.Split(v, ",") {
				a, b, ok := strings.Cut(p, ":")
				if !ok {
					continue
				}
				id, e1 := strconv.Atoi(a)
				n, e2 := strconv.Atoi(b)
				if e1 == nil && e2 == nil {
					d.Owners[id] = n
				}
			}
		}
	}
	for _, line := range r.Lines {
		row, err := parseDoorRow(line)
		if err != nil {
			r.Bad = append(r.Bad, line)
			continue
		}
		d.Rows = append(d.Rows, row)
	}
	return d, nil
}

func parseDoorRow(line string) (Door, error) {
	f := strings.Split(line, "\t")
	if len(f) < 20 || f[0] != "door" {
		return Door{}, fmt.Errorf("door row: want 20 fields, got %d", len(f))
	}
	var d Door
	var e [14]error
	d.Owner, e[0] = strconv.Atoi(f[1])
	d.Near = f[2] == "near"
	d.Npc, e[1] = strconv.Atoi(f[3])
	d.Unit, e[2] = strconv.Atoi(f[4])
	d.Class, e[3] = strconv.Atoi(f[5])
	d.Kind = f[6]
	d.CX, e[4] = strconv.ParseFloat(f[7], 64)
	d.CY, e[5] = strconv.ParseFloat(f[8], 64)
	d.SX, e[6] = strconv.Atoi(f[9])
	d.SY, e[7] = strconv.Atoi(f[10])
	w, h, ok := strings.Cut(f[11], "x")
	if !ok {
		return d, fmt.Errorf("door row: size %q", f[11])
	}
	d.W, e[8] = strconv.Atoi(w)
	d.H, e[9] = strconv.Atoi(h)
	d.Orient, d.Mode = f[12], f[13]
	d.Built = f[14] == "1"
	d.Room, e[10] = strconv.Atoi(f[15])
	d.RoomUp = f[16] == "1"
	d.Locked = f[17] == "1"
	d.Hidden = f[18] == "1"
	if f[19] != "-" {
		for _, p := range strings.Split(f[19], ",") {
			id, err := strconv.Atoi(p)
			if err != nil {
				e[11] = err
				break
			}
			d.Pair = append(d.Pair, id)
		}
	}
	for _, err := range e {
		if err != nil {
			return d, err
		}
	}
	return d, nil
}

// Doors asks the fork for the doors of the current level and its linked neighbours (read-only; level > 0 keeps only the
// doors that level owns). An "err" reply (a fork without the verb) comes back as the error; callers fall back to the
// object presets and the border inference.
func (c *Client) Doors(ctx context.Context, level int) (*Doors, error) {
	args := []string{"doors"}
	if level > 0 {
		args = append(args, strconv.Itoa(level))
	}
	r, err := c.Debug(ctx, args...)
	if err != nil {
		return nil, err
	}
	return ParseDoors(r)
}
