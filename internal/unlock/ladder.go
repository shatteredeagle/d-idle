// Package unlock is the shared unlock framework of the watch screen (docs/unlock-ladder.md, design note
// docs/research/unlockables.md): a table of entries, each opened once by a trigger, persisted per profile. The table is
// data (data/unlocks/ladder.json). The engine reads events that already exist (Codex firsts, level, quest, counts, tally
// spend) and never reads the game. Basics are not entries: nothing here may hide them.
package unlock

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	unlockdata "d2lod-bot/data/unlocks"
)

// Schema names the ladder document.
const Schema = "unlock.ladder/1"

// Trigger kinds.
const (
	CodexFirst  = "codex_first"   // args: sub (Codex kind: monster, area, ...), ids (Codex ids, empty: any)
	Quest       = "quest"         // args: quest (name)
	Level       = "level"         // args: min (character level)
	GoldSpend   = "gold_spend"    // opened by Buy; the entry's price is paid in gold (savings pot and stash, ADR 0046)
	RetireCount = "retire_count"  // args: min (heroes retired so far; the source reports the running count)
	KillsOfKind = "kills_of_kind" // args: kind (monster name, or * for any), min (running count reported by the source)
	QuestStage  = "quest_stage"   // args: quest (id), min (stage: 1 started, 2 cleared, 3 done)
	ItemQuality = "item_quality"  // args: qualities (list: magic, rare, set, unique, ...; the first item picked up of any of them)
	Seen        = "seen"          // args: what (a viewer-side moment such as expedition_card)
	BossKill    = "boss_kill"     // args: boss (monster name), difficulty (normal|nightmare|hell; absent = any)
)

// Trigger is one way to open an entry. Args depend on Kind (see the constants).
type Trigger struct {
	Kind string         `json:"kind"`
	Args map[string]any `json:"args,omitempty"`
}

// Reveal is what the watcher is told when an entry opens. Teaser is what a locked entry shows in its place.
type Reveal struct {
	Title  string `json:"title"`
	Text   string `json:"text"`
	Teaser string `json:"teaser,omitempty"`
	// Overlay names the reveal card (Ladder.Overlays) that presents this entry over the dashboard's game picture and
	// waits for the viewer's acknowledgement; "" means the Chronicle line alone.
	Overlay string `json:"overlay,omitempty"`
	// OverlayGroup is the shared card the entry joins when the ladder's group_reveals flag is on (card revealanim); Overlay
	// is the entry's own card and stays the default. Both must name an overlay.
	OverlayGroup string `json:"overlay_group,omitempty"`
}

// Overlay is one reveal card drawn over the dashboard's game picture (docs/unlock-reveal.md). It presents every entry
// whose reveal names it, together, and stays until the viewer acknowledges it. Lead is the opening line per trigger kind
// (the kind that opened the first of its entries); How is the one sentence a player can pass on by word of mouth.
type Overlay struct {
	ID    string            `json:"id"`
	Title string            `json:"title"`
	Lead  map[string]string `json:"lead"`
	How   string            `json:"how"`
	Show  string            `json:"show,omitempty"` // the page "Show me" opens (a /watch path)
	// Anim plays the reveal animation (card revealanim) before the card; Target is the CSS selector of the control the
	// "Show me" flight ends at (absent: the flight is skipped and Show me opens the page at once).
	Anim   bool   `json:"anim,omitempty"`
	Target string `json:"target,omitempty"`
}

// Entry is one row of the ladder. Group says who consumes it ("senses": Tier is the senses tier; "ui": a view or
// control; "pacts": a Pact the catalogue names as "pact_<unlock_trigger>"). Alt triggers open it too (first one to fire wins). A gold_spend trigger needs Price > 0.
type Entry struct {
	ID      string    `json:"id"`
	Group   string    `json:"group"`
	Tier    int       `json:"tier,omitempty"`
	Trigger Trigger   `json:"trigger"`
	Alt     []Trigger `json:"alt,omitempty"`
	Reveal  Reveal    `json:"reveal"`
	Price   int64     `json:"price,omitempty"`
}

// Ladder is the loaded table.
type Ladder struct {
	Schema   string    `json:"schema"`
	Doc      string    `json:"doc,omitempty"`
	Entries  []Entry   `json:"entries"`
	Overlays []Overlay `json:"overlays,omitempty"`
	// GroupReveals shows the entries that carry an overlay_group as one grouped card instead of one card per row
	// (default false: one card per ladder row, user decision 2026-11-29, card revealanim).
	GroupReveals bool `json:"group_reveals,omitempty"`

	pool    []Overlay // every overlay of the file; Overlays is the subset the chosen mode uses
	perRow  map[string]string
	grouped map[string]string
}

var (
	ErrUnknownTrigger = errors.New("unlock: unknown trigger kind")
	ErrUnknownEntry   = errors.New("unlock: unknown entry")
	ErrUnknownEvent   = errors.New("unlock: unknown event type")
	ErrNotBuyable     = errors.New("unlock: entry is not for sale")
	ErrAlreadyOpen    = errors.New("unlock: entry is already open")
	ErrUnknownOverlay = errors.New("unlock: unknown overlay")
	ErrNotOpen        = errors.New("unlock: nothing of the overlay is open")
)

var groups = []string{"senses", "ui", "pacts", "words"}

var difficulties = []string{"normal", "nightmare", "hell"}

// Shipped loads the embedded ladder.
func Shipped() (*Ladder, error) { return Parse(unlockdata.JSON) }

// Parse decodes and validates a ladder. Every error names the entry and the value.
func Parse(b []byte) (*Ladder, error) {
	var l Ladder
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&l); err != nil {
		return nil, fmt.Errorf("unlock: ladder: %w", err)
	}
	if l.Schema != Schema {
		return nil, fmt.Errorf("unlock: ladder schema %q, want %q", l.Schema, Schema)
	}
	seen := map[string]bool{}
	tiers := map[int]string{}
	for _, e := range l.Entries {
		if e.ID == "" || strings.ContainsAny(e.ID, " /\\\"") {
			return nil, fmt.Errorf("unlock: entry id %q is empty or has a space, slash or quote", e.ID)
		}
		if seen[e.ID] {
			return nil, fmt.Errorf("unlock: duplicate entry %q", e.ID)
		}
		seen[e.ID] = true
		if !contains(groups, e.Group) {
			return nil, fmt.Errorf("unlock: entry %q: unknown group %q", e.ID, e.Group)
		}
		if e.Group == "senses" {
			if e.Tier < 1 {
				return nil, fmt.Errorf("unlock: entry %q: senses tier %d must be 1 or more", e.ID, e.Tier)
			}
			if o, dup := tiers[e.Tier]; dup {
				return nil, fmt.Errorf("unlock: entries %q and %q both own senses tier %d", o, e.ID, e.Tier)
			}
			tiers[e.Tier] = e.ID
		} else if e.Tier != 0 {
			return nil, fmt.Errorf("unlock: entry %q: tier is for the senses group only", e.ID)
		}
		if e.Reveal.Title == "" || e.Reveal.Text == "" {
			return nil, fmt.Errorf("unlock: entry %q: reveal needs a title and a text (nothing unlocks silently)", e.ID)
		}
		spend := false
		for _, t := range append([]Trigger{e.Trigger}, e.Alt...) {
			if err := t.validate(); err != nil {
				return nil, fmt.Errorf("unlock: entry %q: %w", e.ID, err)
			}
			spend = spend || t.Kind == GoldSpend
		}
		if spend && e.Price <= 0 {
			return nil, fmt.Errorf("unlock: entry %q: a gold_spend trigger needs a price above 0", e.ID)
		}
		if !spend && e.Price != 0 {
			return nil, fmt.Errorf("unlock: entry %q: a price without a gold_spend trigger", e.ID)
		}
	}
	fileGroup := l.GroupReveals
	l.pool = l.Overlays
	l.perRow, l.grouped = map[string]string{}, map[string]string{}
	for _, e := range l.Entries {
		if e.Reveal.OverlayGroup != "" {
			l.perRow[e.ID], l.grouped[e.ID] = e.Reveal.Overlay, e.Reveal.OverlayGroup
		}
	}
	for _, on := range []bool{false, true} { // both modes must be well formed, whichever one the file picks
		l.Regroup(on)
		if err := l.validateOverlays(); err != nil {
			return nil, err
		}
	}
	l.Regroup(fileGroup)
	return &l, nil
}

// Regroup switches the ladder between one card per row and the grouped cards (the entries that carry an
// overlay_group), and keeps only the overlays the chosen mode uses. Tests use it to exercise both modes.
func (l *Ladder) Regroup(on bool) {
	l.GroupReveals = on
	used := map[string]bool{}
	for i, e := range l.Entries {
		if g, ok := l.grouped[e.ID]; ok {
			if on {
				l.Entries[i].Reveal.Overlay = g
			} else {
				l.Entries[i].Reveal.Overlay = l.perRow[e.ID]
			}
		}
		used[l.Entries[i].Reveal.Overlay] = true
	}
	switchable := map[string]bool{} // overlays only one of the two modes uses; the others are checked as before
	for id, g := range l.grouped {
		switchable[g], switchable[l.perRow[id]] = true, true
	}
	l.Overlays = nil
	for _, o := range l.pool {
		if used[o.ID] || !switchable[o.ID] {
			l.Overlays = append(l.Overlays, o)
		}
	}
}

// validateOverlays: unique ids, a title, a one-sentence How, a Show path under /watch, at least one entry, and a lead
// for every trigger kind that can open one of its entries (so the card never opens without its first line).
func (l *Ladder) validateOverlays() error {
	ids := map[string]bool{}
	for _, o := range l.Overlays {
		if o.ID == "" || strings.ContainsAny(o.ID, " /\\\"") || ids[o.ID] {
			return fmt.Errorf("unlock: overlay id %q is empty, has a space, slash or quote, or is a duplicate", o.ID)
		}
		ids[o.ID] = true
	}
	for _, e := range l.Entries {
		if e.Reveal.Overlay != "" && !ids[e.Reveal.Overlay] {
			return fmt.Errorf("unlock: entry %q: %w %q", e.ID, ErrUnknownOverlay, e.Reveal.Overlay)
		}
		if g := l.grouped[e.ID]; g != "" && !inPool(l.pool, g) {
			return fmt.Errorf("unlock: entry %q: %w %q", e.ID, ErrUnknownOverlay, g)
		}
	}
	for _, o := range l.Overlays {
		if o.Title == "" {
			return fmt.Errorf("unlock: overlay %q: needs a title", o.ID)
		}
		if !oneSentence(o.How) {
			return fmt.Errorf("unlock: overlay %q: how %q must be one sentence (word of mouth)", o.ID, o.How)
		}
		if o.Show != "" && !strings.HasPrefix(o.Show, "/watch") {
			return fmt.Errorf("unlock: overlay %q: show %q is not a /watch page", o.ID, o.Show)
		}
		n := 0
		for _, e := range l.Entries {
			if e.Reveal.Overlay != o.ID {
				continue
			}
			n++
			for _, t := range append([]Trigger{e.Trigger}, e.Alt...) {
				if o.Lead[t.Kind] == "" {
					return fmt.Errorf("unlock: overlay %q: no lead for trigger %s of entry %q", o.ID, t.Kind, e.ID)
				}
			}
		}
		if n == 0 {
			return fmt.Errorf("unlock: overlay %q: no entry names it", o.ID)
		}
	}
	return nil
}

func inPool(pool []Overlay, id string) bool {
	for _, o := range pool {
		if o.ID == id {
			return true
		}
	}
	return false
}

// oneSentence: not empty, ends with a full stop, no other sentence end inside.
func oneSentence(s string) bool {
	s = strings.TrimSpace(s)
	body, ok := strings.CutSuffix(s, ".")
	return ok && body != "" && !strings.ContainsAny(body, "!?") && !strings.Contains(body, ". ")
}

// Overlay returns the overlay with id, or an error naming it.
func (l *Ladder) Overlay(id string) (Overlay, error) {
	for _, o := range l.Overlays {
		if o.ID == id {
			return o, nil
		}
	}
	return Overlay{}, fmt.Errorf("%w %q", ErrUnknownOverlay, id)
}

func (t Trigger) validate() error {
	need := func(keys ...string) error {
		for _, k := range keys {
			if _, ok := t.Args[k]; !ok {
				return fmt.Errorf("trigger %s needs arg %q", t.Kind, k)
			}
		}
		return nil
	}
	switch t.Kind {
	case CodexFirst:
		return need("sub")
	case Quest:
		return need("quest")
	case Seen:
		return need("what")
	case ItemQuality:
		if err := need("qualities"); err != nil {
			return err
		}
		if len(t.strs("qualities")) == 0 {
			return fmt.Errorf("trigger %s: arg qualities needs at least one quality", t.Kind)
		}
		return nil
	case QuestStage:
		if err := need("quest", "min"); err != nil {
			return err
		}
		if n, ok := t.num("min"); !ok || n > 3 {
			return fmt.Errorf("trigger %s: arg min is a stage from 1 to 3", t.Kind)
		}
	case Level, RetireCount:
		if err := need("min"); err != nil {
			return err
		}
	case KillsOfKind:
		if err := need("kind", "min"); err != nil {
			return err
		}
	case BossKill:
		if err := need("boss"); err != nil {
			return err
		}
		if t.str("boss") == "" {
			return errors.New("trigger boss_kill: arg boss is empty")
		}
		if d, ok := t.Args["difficulty"]; ok {
			if s, _ := d.(string); !contains(difficulties, s) {
				return fmt.Errorf("trigger boss_kill: difficulty %v is not one of %v", d, difficulties)
			}
		}
		return nil
	case GoldSpend:
		return nil
	default:
		return fmt.Errorf("%w %q", ErrUnknownTrigger, t.Kind)
	}
	if n, ok := t.num("min"); !ok || n < 1 {
		return fmt.Errorf("trigger %s: arg min must be a number of 1 or more", t.Kind)
	}
	return nil
}

func (t Trigger) num(k string) (int, bool) {
	f, ok := t.Args[k].(float64)
	return int(f), ok
}

func (t Trigger) str(k string) string { s, _ := t.Args[k].(string); return s }

func (t Trigger) strs(k string) []string {
	var out []string
	if l, ok := t.Args[k].([]any); ok {
		for _, v := range l {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

// Entry returns the row with id, or an error naming it.
func (l *Ladder) Entry(id string) (Entry, error) {
	for _, e := range l.Entries {
		if e.ID == id {
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("%w %q", ErrUnknownEntry, id)
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Group is a copy of the ladder with only the entries of one group and the overlays they name (the per-hero word
// reveals open the "words" rows in their own file, card wordsreveal).
func (l *Ladder) Group(g string) *Ladder {
	out := &Ladder{Schema: l.Schema, Doc: l.Doc}
	used := map[string]bool{}
	for _, e := range l.Entries {
		if e.Group == g {
			out.Entries = append(out.Entries, e)
			used[e.Reveal.Overlay] = true
		}
	}
	for _, o := range l.Overlays {
		if used[o.ID] {
			out.Overlays = append(out.Overlays, o)
		}
	}
	return out
}
