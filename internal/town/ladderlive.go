package town

import (
	"context"
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// InsertRuneForTest picks the pack item with base code rune up and left-clicks the pack item with base code target
// (the normal socketing move). Live-check helper (docs/probes/ladder-live-2026-11-29.md), not a bot behaviour.
func (t *Town) InsertRuneForTest(ctx context.Context, rune, target string) error {
	h := t.h
	sn, err := h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	lay, err := h.Layout(sn)
	if err != nil {
		return err
	}
	var r, tg *d2.Unit
	for _, it := range sn.Inventory.Container(d2.ContInventory) {
		b := h.Base(it)
		if b == nil {
			continue
		}
		c := it
		if b.Code == rune && r == nil {
			r = &c
		}
		if b.Code == target && tg == nil {
			tg = &c
		}
	}
	if r == nil || tg == nil {
		return fmt.Errorf("town: rune %s or target %s not in the pack", rune, target)
	}
	if err := h.Take(ctx, *r, lay.Inventory); err != nil {
		return err
	}
	w, hh := h.Size(*tg)
	p := lay.Inventory.ItemCenter(tg.X, tg.Y, w, hh)
	return t.e.In.Click(input.Left, p.X, p.Y)
}

// DropForTest picks the first pack item with base code and drops it on the ground (clears a spot for a live check).
func (t *Town) DropForTest(ctx context.Context, code string) error {
	h := t.h
	sn, err := h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	lay, err := h.Layout(sn)
	if err != nil {
		return err
	}
	for _, it := range sn.Inventory.Container(d2.ContInventory) {
		if b := h.Base(it); b != nil && b.Code == code {
			if err := h.Take(ctx, it, lay.Inventory); err != nil {
				return err
			}
			if err := h.DropCursor(ctx); err != nil {
				return err
			}
			return h.CloseAll(ctx)
		}
	}
	return fmt.Errorf("town: %s not in the pack", code)
}

// HoverForTest opens the pack and parks the mouse on the first pack item with that base code (for a tooltip shot).
func (t *Town) HoverForTest(ctx context.Context, code string) error {
	h := t.h
	sn, err := h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	lay, err := h.Layout(sn)
	if err != nil {
		return err
	}
	for _, it := range sn.Inventory.Container(d2.ContInventory) {
		if b := h.Base(it); b != nil && b.Code == code {
			w, hh := h.Size(it)
			p := lay.Inventory.ItemCenter(it.X, it.Y, w, hh)
			return t.e.In.MoveMouse(p.X, p.Y)
		}
	}
	return fmt.Errorf("town: %s not in the pack", code)
}
