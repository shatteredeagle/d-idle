package loadout

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	capdata "d2lod-bot/data/capabilities"
	"d2lod-bot/internal/delivery"
)

// Lanes of a slot (design 4.2): a cast costs the hero's action, an aura is the selection that stays on, a move is a
// step. The first-match rule runs per lane.
const (
	LaneCast = "cast"
	LaneAura = "aura"
	LaneMove = "move"
)

//go:embed tactics.json
var tacticsJSON []byte

type useRow struct {
	Purpose string `json:"purpose"`
	Observe string `json:"observe"`
	Lane    string `json:"lane"`
	Role    string `json:"role"`
	Label   string `json:"label"`
	Ceiling string `json:"ceiling"`
}

type shapeRow struct {
	Tactic  string `json:"tactic"`
	Ceiling string `json:"ceiling"`
}

type tactics struct {
	Schema string              `json:"schema"`
	Note   string              `json:"note"`
	Uses   []useRow            `json:"uses"`
	Shapes map[string]shapeRow `json:"shapes"`
}

// Row is a capability table row as this package reads it.
type Row struct {
	Class    string             `json:"class"`
	Shape    string             `json:"shape"`
	Blocked  bool               `json:"blocked"` // known broken or not castable (delivery.Entry.Blocked)
	Delivery *delivery.Delivery `json:"delivery"`
	Mana     *struct {
		Source string `json:"source"`
	} `json:"mana"` // the skill costs mana (the cost itself is a game table the bot reads; never shown)
}

// Contact reports whether the skill is used standing next to the target (the hero walks up first).
func (r Row) Contact() bool {
	return r.Delivery != nil && r.Delivery.Reach != nil && r.Delivery.Reach.Stance == "contact"
}

// Use is how a slot of a skill is carried out: lane, rotation role ("" = not slottable), the editor label and the
// default tactic of its delivery type.
type Use struct {
	Lane   string
	Role   string
	Label  string
	Tactic string
}

// Caps is the capability table plus the tactics table.
type Caps struct {
	rows map[string]Row
	tac  tactics
}

// LoadCaps reads a capability table (schema didle.cap/2, validated by internal/delivery) and the embedded tactics.
// Every shape of the table needs a tactics row, and every castable purpose a use row: a gap is an error naming the skill.
func LoadCaps(table []byte) (*Caps, error) {
	if _, err := delivery.Load(table); err != nil {
		return nil, err
	}
	var raw struct {
		Skills  map[string]Row `json:"skills"`
		Generic map[string]Row `json:"generic"`
	}
	if err := json.Unmarshal(table, &raw); err != nil {
		return nil, fmt.Errorf("loadout: capabilities: %w", err)
	}
	c := &Caps{rows: map[string]Row{}}
	if err := json.Unmarshal(tacticsJSON, &c.tac); err != nil {
		return nil, fmt.Errorf("loadout: tactics.json: %w", err)
	}
	if c.tac.Schema != "didle.tactics/1" {
		return nil, fmt.Errorf("loadout: tactics.json schema %q", c.tac.Schema)
	}
	for n, r := range raw.Generic {
		r.Class = ""
		c.rows[n] = r
	}
	for n, r := range raw.Skills {
		if r.Class == "" {
			return nil, fmt.Errorf("loadout: skill %q has no class", n)
		}
		c.rows[n] = r
	}
	for _, n := range c.Names() {
		r := c.rows[n]
		if _, ok := c.tac.Shapes[r.Shape]; !ok {
			return nil, fmt.Errorf("loadout: skill %q has shape %q, which has no tactics row", n, r.Shape)
		}
		if _, ok := c.useRow(r.Delivery); !ok {
			return nil, fmt.Errorf("loadout: skill %q: no tactics use row for purpose %q", n, r.Delivery.Purpose)
		}
	}
	return c, nil
}

var (
	defOnce sync.Once
	defCaps *Caps
	defErr  error
)

// DefaultCaps is LoadCaps of the embedded capability table, loaded once.
func DefaultCaps() (*Caps, error) {
	defOnce.Do(func() { defCaps, defErr = LoadCaps(capdata.JSON) })
	return defCaps, defErr
}

// Names lists every row name, sorted.
func (c *Caps) Names() []string {
	out := make([]string, 0, len(c.rows))
	for n := range c.rows {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Row returns the row of a skill by its table name.
func (c *Caps) Row(skill string) (Row, bool) {
	r, ok := c.rows[skill]
	return r, ok
}

func (c *Caps) useRow(d *delivery.Delivery) (useRow, bool) {
	by := "none"
	if d.Observe != nil {
		by = d.Observe.By
	}
	for _, u := range c.tac.Uses {
		if u.Purpose == d.Purpose && (u.Observe == "*" || u.Observe == by) {
			return u, true
		}
	}
	return useRow{}, false
}

// WhyBlocked is the reason Use gives for a blocked skill. The player sees only "not supported yet".
const WhyBlocked = "blocked"

// Blocked reports whether the capability table blocks the skill (card blockedtier).
func (c *Caps) Blocked(skill string) bool { return c != nil && c.rows[skill].Blocked }

// Use says how a slot of skill is carried out. When the slot cannot be compiled (Role "" outside the move lane) the
// second value is the plain reason behind "not supported yet": no driver, no use block, or a loop that does not read
// slots yet. An unknown skill has no use.
func (c *Caps) Use(skill string) (Use, string) {
	r, ok := c.rows[skill]
	if !ok {
		return Use{}, "not in the capability table"
	}
	d := r.Delivery
	u, _ := c.useRow(d)
	sh := c.tac.Shapes[r.Shape]
	out := Use{Lane: u.Lane, Role: u.Role, Label: u.Label, Tactic: sh.Tactic}
	why := ""
	switch {
	case r.Blocked:
		why = WhyBlocked
	case d.Driver == "none":
		why = "no driver"
	case u.Ceiling != "":
		why = u.Ceiling
	case sh.Ceiling != "":
		why = sh.Ceiling
	case d.Use == nil && u.Lane != LaneMove:
		why = "no use block"
	}
	if why != "" {
		out.Role = ""
		if out.Lane == LaneMove {
			out.Lane = ""
		}
	}
	return out, why
}
