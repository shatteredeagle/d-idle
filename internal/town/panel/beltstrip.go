package panel

import (
	"fmt"

	"d2lod-bot/internal/data"
)

// The HUD belt strip is where potions are put, swapped and lifted; the paper-doll belt slot (Layout.Slots["belt"]) is the
// body slot of the worn belt and an empty-cursor click there lifts the belt (docs: ~/.cache decomp-verify-q1, game.exe
// 1.14d, V read; the d2d fork agrees by reading, U live).
const (
	// stripLeft..stripRight are offsets from the horizontal screen centre, stripTop/stripBottom from the screen bottom:
	// the gate FUN_00498dc0 of the HUD click handler 0x4996d0 with the belt popup closed (V read: x centre+0x17..centre+0x91,
	// y height-0x27..height-0xa).
	stripLeft, stripRight = 0x17, 0x91
	stripTop, stripBottom = 0x27, 0x0a
	stripBoxesPerRow      = 4 // belts.txt lays 4 boxes per row (D: row 0 left 343 + 31 per box); belt.Columns
	baseW, baseH          = 640, 480
)

// BeltStrip is the HUD belt strip rectangle (bottom row only, belt popup closed) for a window of the given size.
func BeltStrip(screen Pt) Rect {
	cx := screen.X / 2
	return Rect{cx + stripLeft, screen.Y - stripTop, cx + stripRight, screen.Y - stripBottom}
}

// BeltBox returns the click point (centre of the 29x29 belts.txt rectangle, D) of belt box i (0..15, row*4+column, the
// numbering of the belt container) of the worn belt b in a window of the given size. Only the bottom row is reachable
// without the belt popup (V read, FUN_00498dc0): a box on an upper row, a box the belt does not have, or a rectangle that
// does not land inside the strip is an error naming the box. The box rectangle is shifted like the strip: x by
// (width-640)/2 (centred), y by height-480 (bottom anchored; U for windows other than 640x480 and 800x600: the shift is
// inferred from the strip gate being bottom anchored, not read from the box code).
func BeltBox(b *data.Belt, screen Pt, box int) (Pt, error) {
	if b == nil {
		return Pt{}, fmt.Errorf("panel: no belts.txt row for the worn belt, belt box %d", box)
	}
	if box < 0 || box >= len(b.Boxes) {
		return Pt{}, fmt.Errorf("panel: belt box %d is not a box of the %s belt (%d boxes)", box, b.Name, len(b.Boxes))
	}
	if box >= stripBoxesPerRow {
		return Pt{}, fmt.Errorf("panel: belt box %d is on an upper row, reachable only with the belt popup open (not implemented)", box)
	}
	r := b.Boxes[box]
	p := Pt{(r.Left+r.Right)/2 + (screen.X-baseW)/2, (r.Top+r.Bottom)/2 + screen.Y - baseH}
	if !BeltStrip(screen).Contains(p) {
		return Pt{}, fmt.Errorf("panel: belt box %d of the %s belt lands at %d,%d, outside the belt strip %+v", box, b.Name, p.X, p.Y, BeltStrip(screen))
	}
	return p, nil
}
