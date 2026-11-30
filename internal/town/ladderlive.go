package town

import (
	"context"
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town/panel"
)

// The ForTest helpers below serve the live check docs/probes/ladder-live-2026-11-29.md (cmd/townlive). They only
// pick items up or drop them; the final click or mouse move is made by the caller, so no pointer call site is added.

func (t *Town) packItem(ctx context.Context, code string) (d2.Unit, *panel.Layout, error) {
	h := t.h
	sn, err := h.OpenInventory(ctx)
	if err != nil {
		return d2.Unit{}, nil, err
	}
	lay, err := h.Layout(sn)
	if err != nil {
		return d2.Unit{}, nil, err
	}
	for _, it := range sn.Inventory.Container(d2.ContInventory) {
		if b := h.Base(it); b != nil && b.Code == code {
			return it, lay, nil
		}
	}
	return d2.Unit{}, nil, fmt.Errorf("town: %s not in the pack", code)
}

// PackPointForTest opens the pack and returns the screen centre of the first pack item with that base code.
func (t *Town) PackPointForTest(ctx context.Context, code string) (panel.Pt, error) {
	it, lay, err := t.packItem(ctx, code)
	if err != nil {
		return panel.Pt{}, err
	}
	w, hh := t.h.Size(it)
	return lay.Inventory.ItemCenter(it.X, it.Y, w, hh), nil
}

// TakeForTest opens the pack and picks the first pack item with that base code up onto the cursor.
func (t *Town) TakeForTest(ctx context.Context, code string) error {
	it, lay, err := t.packItem(ctx, code)
	if err != nil {
		return err
	}
	return t.h.Take(ctx, it, lay.Inventory)
}

// DropForTest picks the first pack item with that base code up and drops it on the ground.
func (t *Town) DropForTest(ctx context.Context, code string) error {
	if err := t.TakeForTest(ctx, code); err != nil {
		return err
	}
	if err := t.h.DropCursor(ctx); err != nil {
		return err
	}
	return t.h.CloseAll(ctx)
}
