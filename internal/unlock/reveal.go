package unlock

import "fmt"

// Reveal overlays (card revealoverlay, docs/unlock-reveal.md): some entries are presented as one card over the
// dashboard's game picture. The card stays until the viewer acknowledges it; the acknowledgement is persisted in the
// profile's file, so a dashboard opened later still shows a card nobody has read. The bot never waits on it.

// OverlayView is one overlay as the dashboard draws it: the lead line of the trigger that opened it, the open entries
// (title and text, the findable explanation), the word-of-mouth sentence and whether it was acknowledged.
type OverlayView struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Lead   string `json:"lead"`
	How    string `json:"how"`
	Show   string `json:"show,omitempty"`
	Anim   bool   `json:"anim,omitempty"`   // play the reveal animation first (card revealanim)
	Target string `json:"target,omitempty"` // selector of the control "Show me" flies to
	Via    string `json:"via,omitempty"`
	At     string `json:"at"`
	Acked  bool   `json:"acked"`
	// IntroSeen: the animation already played on some device (card revealonce); a pending card then shows without it.
	IntroSeen bool    `json:"intro_seen,omitempty"`
	Entries   []State `json:"entries"`
	// Miss is the drop behind the opening seen event (card revealanim), when the bot sent it; nil: the animation shows
	// the item at its hang spot without the lift-off.
	Miss *Miss `json:"miss,omitempty"`
}

// Overlays lists every overlay with at least one open entry, in table order. An entry opened by a migration counts
// as acknowledged (the viewer saw the old unlock). Pending ones have Acked false.
func (e *Engine) Overlays() []OverlayView {
	states := e.States("")
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []OverlayView{}
	for _, o := range e.l.Overlays {
		v := OverlayView{ID: o.ID, Title: o.Title, How: o.How, Show: o.Show, Anim: o.Anim, Target: o.Target, Acked: true, IntroSeen: true, Entries: []State{}}
		first := -1
		for i, en := range e.l.Entries {
			op, open := e.opened[en.ID]
			if en.Reveal.Overlay != o.ID || !open {
				continue
			}
			v.Entries = append(v.Entries, states[i])
			if !e.intro[en.ID] {
				v.IntroSeen = false
			}
			if !e.acked[en.ID] && op.How != ByMigration {
				v.Acked = false
			}
			if k := e.orderIndex(en.ID); first < 0 || k < first {
				first, v.Via, v.At = k, op.Via, op.At
			}
			if v.Miss == nil && op.Miss != nil && op.Miss.V == MissVersion {
				v.Miss = op.Miss
			}
		}
		if len(v.Entries) == 0 {
			continue
		}
		v.Lead = o.Lead[v.Via]
		if v.Lead == "" { // an entry opened before Via was recorded, or by buying: the first lead in trigger order
			v.Lead = e.firstLead(o)
		}
		out = append(out, v)
	}
	return out
}

func (e *Engine) orderIndex(id string) int {
	for i, x := range e.order {
		if x == id {
			return i
		}
	}
	return len(e.order)
}

func (e *Engine) firstLead(o Overlay) string {
	for _, en := range e.l.Entries {
		if en.Reveal.Overlay == o.ID {
			for _, t := range append([]Trigger{en.Trigger}, en.Alt...) {
				if s := o.Lead[t.Kind]; s != "" {
					return s
				}
			}
		}
	}
	return ""
}

// Ack records that the viewer acknowledged the overlay: every open entry of it is marked and saved. It returns how many
// were newly marked (0 when it was already acknowledged). Unknown overlay: ErrUnknownOverlay; nothing open: ErrNotOpen.
// A failed save marks nothing.
func (e *Engine) Ack(overlay string) (int, error) {
	if _, err := e.l.Overlay(overlay); err != nil {
		return 0, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	var marked []string
	open := false
	for _, en := range e.l.Entries {
		if _, ok := e.opened[en.ID]; !ok || en.Reveal.Overlay != overlay {
			continue
		}
		open = true
		if !e.acked[en.ID] {
			e.acked[en.ID] = true
			marked = append(marked, en.ID)
		}
	}
	if !open {
		return 0, fmt.Errorf("%w: %q", ErrNotOpen, overlay)
	}
	if len(marked) == 0 {
		return 0, nil
	}
	if err := e.saveLocked(); err != nil {
		for _, id := range marked {
			delete(e.acked, id)
		}
		return 0, err
	}
	return len(marked), nil
}

// MarkIntroSeen records that the overlay's animation has started on some device: every open entry of it is marked and
// saved, but nothing is acknowledged (the card stays pending). Idempotent: it returns how many entries were newly marked
// (0 when all were). Unknown overlay: ErrUnknownOverlay; nothing open: ErrNotOpen. A failed save marks nothing.
func (e *Engine) MarkIntroSeen(overlay string) (int, error) {
	if _, err := e.l.Overlay(overlay); err != nil {
		return 0, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	var marked []string
	open := false
	for _, en := range e.l.Entries {
		if _, ok := e.opened[en.ID]; !ok || en.Reveal.Overlay != overlay {
			continue
		}
		open = true
		if !e.intro[en.ID] {
			e.intro[en.ID] = true
			marked = append(marked, en.ID)
		}
	}
	if !open {
		return 0, fmt.Errorf("%w: %q", ErrNotOpen, overlay)
	}
	if len(marked) == 0 {
		return 0, nil
	}
	if err := e.saveLocked(); err != nil {
		for _, id := range marked {
			delete(e.intro, id)
		}
		return 0, err
	}
	return len(marked), nil
}
