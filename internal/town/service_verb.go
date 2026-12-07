package town

import (
	"context"
	"fmt"

	"d2lod-bot/internal/d2"
)

// The item services through the fork's quest verbs (quest talk, then quest service <item>: 0x19 ToCursor and 0x38
// Imbue, what the item panel sends; docs/design/quest-verbs-and-ui-text-2026-12-07.md). The choice of the item and the
// take-off of a worn target are the click flow's (serviceTarget); only the talk and the pick differ, and the talk layer
// (internal/talk/verbs.go) owns them. V read of the fork: the World checks the item rule, serves the item and puts it
// back into the pack, the hand empty (fork test quest_verbs_d2d.py, Charsi). U on a lab instance.

// ServiceVerb asks NPC class npc's item service on pack item item by the quest verbs: it opens the talk, sends the
// service and closes the talk. It returns once the request was sent; the town verifies the item from game state.
type ServiceVerb func(ctx context.Context, npc int, item uint32) error

// ImbueVerb is Imbue through the quest verbs. A refusal of apply is returned as is (the caller tells a rule refusal
// from a reason to click).
func (t *Town) ImbueVerb(ctx context.Context, w ImbueWant, apply ServiceVerb) (ServiceReport, error) {
	return t.serviceVerb(ctx, ImbueFlow, t.imbueChoice(w), func(u d2.Unit) bool {
		return u.Item != nil && u.Item.Quality >= d2.QualityMagic
	}, apply)
}

// SocketVerb is Socket through the quest verbs.
func (t *Town) SocketVerb(ctx context.Context, w SocketWant, apply ServiceVerb) (ServiceReport, error) {
	return t.serviceVerb(ctx, SocketFlow, t.socketChoice(w), func(u d2.Unit) bool {
		return u.Item != nil && (u.Item.Socketed() || t.statsOf(u).Get(statSockets) > 0)
	}, apply)
}

func (t *Town) serviceVerb(ctx context.Context, f ServiceFlow, choose func(*d2.Snapshot) (Pick, error), served func(d2.Unit) bool,
	apply ServiceVerb) (ServiceReport, error) {
	rep, pk, err := t.serviceTarget(ctx, f, choose)
	if err != nil {
		return rep, err
	}
	before := pk.Unit
	s, err := t.current()
	if err != nil {
		return rep, err
	}
	prior := priorOfBase(s, before)
	if err := apply(ctx, f.NPC, before.ID); err != nil {
		return rep, err
	}
	rep.Steps = append(rep.Steps, "service asked by verb")
	var got d2.Unit
	_, done, err := t.h.Wait(ctx, t.uiTimeout(), func(s *d2.Snapshot) bool {
		u, ok := servedItem(s, before, prior, served)
		got = u
		return ok
	})
	if err != nil {
		return rep, err
	}
	if !done {
		_ = t.h.ClearCursor(ctx)
		return rep, fmt.Errorf("%w: %s", ErrNotApplied, pk.Name)
	}
	rep.Item = got
	rep.Steps = append(rep.Steps, "applied")
	if err := t.h.ClearCursor(ctx); err != nil { // the World puts it back (V read); a held item is never left behind
		return rep, fmt.Errorf("applied, but the item stays on the cursor: %w", err)
	}
	return rep, nil
}

// priorOfBase are the other carried items of the target's base before the service: a served item of that base is
// proof only when it is the target itself or new (the served item's id may change, U).
func priorOfBase(s *d2.Snapshot, before d2.Unit) map[uint32]bool {
	prior := map[uint32]bool{}
	if s == nil || s.Inventory == nil {
		return prior
	}
	for _, u := range s.Inventory.Items {
		if u.Class == before.Class && u.ID != before.ID {
			prior[u.ID] = true
		}
	}
	return prior
}

// servedItem finds the served target in the pack or on the cursor: the same id, or a new item of the same base, that
// the service changed.
func servedItem(s *d2.Snapshot, before d2.Unit, prior map[uint32]bool, served func(d2.Unit) bool) (d2.Unit, bool) {
	if s == nil || s.Inventory == nil {
		return d2.Unit{}, false
	}
	cands := s.Inventory.Container(d2.ContInventory)
	if c := s.Inventory.Cursor; c != nil {
		cands = append(cands, *c)
	}
	for _, u := range cands {
		if u.Item == nil || (u.ID != before.ID && (u.Class != before.Class || prior[u.ID])) {
			continue
		}
		if served(u) {
			return u, true
		}
	}
	return d2.Unit{}, false
}
