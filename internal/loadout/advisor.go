package loadout

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	loadoutdata "d2lod-bot/data/loadout"
	"d2lod-bot/internal/delivery"
)

// Advisor notes (card loadoutadvisor, wireframe v2): short, non-prescriptive remarks about an own list, computed from the
// list alone (rows, words, the capability table's delivery). The rules are Go (a closed set), their texts and the edit
// an earned Apply makes are data (data/loadout/advisor.json). A note never names a game fact or a number.

// AdvisorSchema names the advisor table document.
const AdvisorSchema = "didle.advisor/1"

// Apply edits.
const (
	ApplyMove   = "move"   // the row at Slot moves to To (above the row that was there)
	ApplyRemove = "remove" // the row at Slot goes
)

// advisorRules are the rules this package computes, with the edits each may carry.
var advisorRules = map[string][]string{
	"blocked":     {"", ApplyRemove},
	"redundant":   {"", ApplyRemove},
	"unreachable": {"", ApplyMove},
	"melee_first": {"", ApplyMove},
	"all_mana":    {""},
}

// AdvisorTable is advisor.json.
type AdvisorTable struct {
	Schema string       `json:"schema"`
	Note   string       `json:"note,omitempty"`
	Rules  []AdviceRule `json:"rules"`
}

// AdviceRule is one rule's text and edit.
type AdviceRule struct {
	Rule  string `json:"rule"`
	Text  string `json:"text"`
	Apply string `json:"apply"`
	Label string `json:"label"`
}

// Advice is one note about a list. ID is stable for the same rows (rule and skills), so a dismissal sticks.
type Advice struct {
	ID    string       `json:"id"`
	Rule  string       `json:"rule"`
	Text  string       `json:"text"`
	Apply *AdviceApply `json:"apply,omitempty"`
}

// AdviceApply is the edit the earned Apply makes.
type AdviceApply struct {
	Op    string `json:"op"`
	Slot  int    `json:"slot"`
	To    int    `json:"to,omitempty"`
	Label string `json:"label"`
}

// ParseAdvisor decodes and validates an advisor table strictly.
func ParseAdvisor(b []byte) (*AdvisorTable, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var t AdvisorTable
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("loadout advisor: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("loadout advisor: trailing data after the object")
	}
	if t.Schema != AdvisorSchema {
		return nil, fmt.Errorf("loadout advisor: schema %q, want %q", t.Schema, AdvisorSchema)
	}
	seen := map[string]bool{}
	for _, r := range t.Rules {
		ops, ok := advisorRules[r.Rule]
		switch {
		case !ok:
			return nil, fmt.Errorf("loadout advisor: rule %q is not one of the advisor rules", r.Rule)
		case seen[r.Rule]:
			return nil, fmt.Errorf("loadout advisor: rule %q twice", r.Rule)
		case !slices.Contains(ops, r.Apply):
			return nil, fmt.Errorf("loadout advisor: rule %q cannot apply %q", r.Rule, r.Apply)
		case r.Text == "" || (r.Apply != "") != (r.Label != ""):
			return nil, fmt.Errorf("loadout advisor: rule %q needs a text, and a label exactly when it applies an edit", r.Rule)
		case strings.ContainsAny(r.Text+r.Label, "0123456789"):
			return nil, fmt.Errorf("loadout advisor: rule %q: no numbers in a note", r.Rule)
		}
		seen[r.Rule] = true
	}
	return &t, nil
}

var (
	advisorOnce sync.Once
	advisorTbl  *AdvisorTable
	advisorErr  error
)

// ShippedAdvisor is the embedded advisor table (parsed once).
func ShippedAdvisor() (*AdvisorTable, error) {
	advisorOnce.Do(func() { advisorTbl, advisorErr = ParseAdvisor(loadoutdata.Advisor) })
	return advisorTbl, advisorErr
}

// Advise lists the notes about an own list for a hero of heroClass (known: the skills the hero has). A followed list
// (example, preset, Auto) gets none: it is not the player's to edit. The order is the table's rule order.
func Advise(t *AdvisorTable, f *File, heroClass string, caps *Caps, known func(string) bool) []Advice {
	if t == nil || f == nil || f.Follow != FollowOwn {
		return nil
	}
	type row struct {
		i       int
		skill   string
		role    string
		mana    bool
		contact bool
		words   string
		usable  bool // learned, of the class and not blocked
		blocked bool
	}
	rows := make([]row, len(f.Slots))
	for i, s := range f.Slots {
		r := row{i: i, skill: s.Skill}
		cr, ok := caps.Row(s.Skill)
		u, _ := caps.Use(s.Skill)
		r.role, r.blocked = u.Role, ok && cr.Blocked
		r.mana, r.contact = cr.Mana != nil, cr.Contact()
		ws := make([]string, len(s.When))
		for k, w := range s.When {
			ws[k] = fmt.Sprintf("%s/%d", w.Word, w.N)
		}
		slices.Sort(ws)
		r.words = strings.Join(ws, "+")
		r.usable = ok && !r.blocked && r.role != "" && (cr.Class == "" || cr.Class == heroClass) && (known == nil || known(s.Skill))
		rows[i] = r
	}
	var out []Advice
	for _, rule := range t.Rules {
		add := func(a, b string, slot, to int) {
			id := rule.Rule
			for _, s := range []string{a, b} {
				if s != "" {
					id += ":" + s
				}
			}
			if slices.ContainsFunc(out, func(x Advice) bool { return x.ID == id }) {
				return
			}
			fill := strings.NewReplacer("{a}", a, "{b}", b)
			ad := Advice{ID: id, Rule: rule.Rule, Text: fill.Replace(rule.Text)}
			if rule.Apply != "" {
				ad.Apply = &AdviceApply{Op: rule.Apply, Slot: slot, To: to, Label: fill.Replace(rule.Label)}
			}
			out = append(out, ad)
		}
		switch rule.Rule {
		case "blocked":
			for _, r := range rows {
				if r.blocked {
					add(r.skill, "", r.i, 0)
				}
			}
		case "redundant":
			for j, r := range rows {
				if k := slices.IndexFunc(rows[:j], func(x row) bool { return x.skill == r.skill && x.words == r.words }); k >= 0 {
					add(r.skill, "", r.i, 0)
				}
			}
		case "unreachable":
			// the first usable row without a word that always applies (an aura, or an attack that costs no mana) shadows
			// every later row of its role
			for _, role := range []string{delivery.RoleAttack, delivery.RoleAura} {
				y := slices.IndexFunc(rows, func(x row) bool {
					return x.usable && x.role == role && x.words == "" && (role == delivery.RoleAura || !x.mana)
				})
				if y < 0 {
					continue
				}
				for _, x := range rows[y+1:] {
					if x.usable && x.role == role && x.skill != rows[y].skill {
						add(rows[y].skill, x.skill, x.i, y)
					}
				}
			}
		case "melee_first":
			att := slices.DeleteFunc(slices.Clone(rows), func(x row) bool { return !x.usable || x.role != delivery.RoleAttack })
			if len(att) < 2 || !att[0].contact || att[0].words != "" {
				continue
			}
			if k := slices.IndexFunc(att[1:], func(x row) bool { return !x.contact }); k >= 0 {
				b := att[1+k]
				add(att[0].skill, b.skill, b.i, att[0].i)
			}
		case "all_mana":
			att := slices.DeleteFunc(slices.Clone(rows), func(x row) bool { return !x.usable || x.role != delivery.RoleAttack })
			if len(att) > 0 && !slices.ContainsFunc(att, func(x row) bool { return !x.mana }) {
				add("", "", 0, 0)
			}
		}
	}
	return out
}

// ApplyAdvice makes the edit of a note on a copy of the list's slots; an edit that does not fit the list is an error.
func ApplyAdvice(slots []Slot, a AdviceApply) ([]Slot, error) {
	out := slices.Clone(slots)
	if a.Slot < 0 || a.Slot >= len(out) {
		return nil, fmt.Errorf("loadout advisor: slot %d is not in the list", a.Slot)
	}
	switch a.Op {
	case ApplyRemove:
		return slices.Delete(out, a.Slot, a.Slot+1), nil
	case ApplyMove:
		if a.To < 0 || a.To >= len(out) {
			return nil, fmt.Errorf("loadout advisor: position %d is not in the list", a.To)
		}
		s := out[a.Slot]
		out = slices.Delete(out, a.Slot, a.Slot+1)
		return slices.Insert(out, a.To, s), nil
	}
	return nil, fmt.Errorf("loadout advisor: unknown edit %q", a.Op)
}
