package d2dmerc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/merc"
)

// Hire actor: the rehire of a dead merc. Every game-behaviour claim below is UNVERIFIED (U) until the live check in
// docs/merc-rehire.md has run on a hidden instance: the menu texts, the line order, the hire window geometry and
// what d2d's "state" shows for a dead or fresh merc. The part that is known (V, docs/research/hire-window-trace.md
// Q1.3) is only that a dead merc adds a "Resurrect <name>: <cost>" line to the hirer menu before "hire", which is why
// the line is chosen by its text and never by an index (town.Hire's fixed index can land on Resurrect).

var (
	ErrNoHireLine   = errors.New("d2dmerc: the NPC menu has no hire line")
	ErrRowUnknown   = errors.New("d2dmerc: the hire row is not in the window that was read")
	ErrRowOffscreen = errors.New("d2dmerc: the hire row is below the visible rows")
	ErrPriceChanged = errors.New("d2dmerc: the row's price changed between the read and the click")
	ErrNotHired     = errors.New("d2dmerc: the hire click did not take any gold")
	ErrNoNewMerc    = errors.New("d2dmerc: gold was paid but state shows no merc")
	ErrNoUnequip    = errors.New("d2dmerc: the hire actor never strips a merc (rehire is for a bare merc only)")
	ErrNotOpen      = errors.New("d2dmerc: the hire window is not open")
)

// Hire window geometry, 800x600 game pixels. U on d2d: copied from town.MercRow* (V live through the old input
// path with long hover pauses; whether HoverClick lands the same is not shown). Duplicated because d2dmerc must not
// import town.
const (
	hireRowX     = 400
	hireRowY0    = 136
	hireRowPitch = 33
	hireRowCount = 7
)

// hireDriver is the part of *d2dctl.Client the actor uses, so tests can script the menu and the purse.
type hireDriver interface {
	State(ctx context.Context) (d2dctl.State, *d2dctl.Reply, error)
	NPCs(ctx context.Context) (d2dctl.List[d2dctl.NPC], error)
	OpenNPCMenu(ctx context.Context, index int, timeout time.Duration) ([]d2dctl.MenuLine, error)
	HoverClick(ctx context.Context, x, y int, right bool) error
	PickMenuLine(ctx context.Context, text string) error
}

// Hirer opens the hireling's dialog, clicks the "hire" line (never "resurrect"), reads the window rows and pays one
// row. It implements the Hirer interface of cmd/d2bot/mercwire.go except that Unequip is refused.
type Hirer struct {
	C hireDriver
	// Rows reads the rows of the open hire window. d2d cannot (ErrNoOffers, docs/d2d-probes.md section 4): the rows are
	// only on screen. Until a reader is plugged in (screen read or a d2d verb) the actor refuses to open anything.
	Rows    func(ctx context.Context) ([]merc.HireOffer, error)
	Timeout time.Duration // menu open budget, 0 = 20 s
	Settle  time.Duration // pause after a click and between polls, 0 = 1.5 s (U: the window has no flag we know)

	// LastResurrectQuote is the price in the "Resurrect" line of the last menu read, 0 when none (a dead merc).
	LastResurrectQuote int

	offers []merc.HireOffer
	open   bool
}

func (h *Hirer) settle() time.Duration {
	if h.Settle == 0 {
		return 1500 * time.Millisecond
	}
	return h.Settle
}

// hireLine finds the line to click by text: it contains "hire" and not "resurrect". The first line is the NPC name.
func hireLine(lines []d2dctl.MenuLine) (d2dctl.MenuLine, bool) {
	for i, l := range lines {
		t := strings.ToLower(l.Text)
		if i > 0 && strings.Contains(t, "hire") && !strings.Contains(t, "resurrect") {
			return l, true
		}
	}
	return d2dctl.MenuLine{}, false
}

// Window opens the dialog, clicks hire and reads the rows. The window stays open until Close.
func (h *Hirer) Window(ctx context.Context) ([]merc.HireOffer, error) {
	if h.Rows == nil {
		return nil, ErrNoOffers
	}
	h.open, h.offers, h.LastResurrectQuote = false, nil, 0
	npcs, err := h.C.NPCs(ctx)
	if err != nil {
		return nil, err
	}
	idx := -1
	for _, name := range hirelings {
		for _, n := range npcs.Items {
			if strings.EqualFold(n.Name, name) {
				idx = n.Index
			}
		}
		if idx >= 0 {
			break
		}
	}
	if idx < 0 {
		return nil, ErrNoHireling
	}
	to := h.Timeout
	if to == 0 {
		to = 20 * time.Second
	}
	lines, err := h.C.OpenNPCMenu(ctx, idx, to)
	if err != nil {
		return nil, err
	}
	if rl, ok := d2dctl.FindLine(lines, "resurrect"); ok {
		h.LastResurrectQuote, _ = ParseQuote(rl.Text)
	}
	line, ok := hireLine(lines)
	if !ok {
		_ = h.C.PickMenuLine(ctx, "cancel")
		return nil, ErrNoHireLine
	}
	if err := h.C.HoverClick(ctx, line.X, line.Y, false); err != nil {
		_ = h.C.PickMenuLine(ctx, "cancel")
		return nil, err
	}
	if err := d2dctl.Pause(ctx, h.settle()); err != nil {
		return nil, err
	}
	h.open = true
	rows, err := h.Rows(ctx)
	if err != nil || len(rows) == 0 {
		h.Close(ctx)
		if err == nil {
			err = ErrNoOffers
		}
		return nil, err
	}
	h.offers = rows
	return rows, nil
}

// Hire pays the row and returns the gold taken. It re-reads the rows first and refuses a changed price, refuses a
// purse (pack gold) below the price, and proves the purchase by the gold falling and a merc showing in "state".
// A paid hire whose merc cannot be seen returns the gold paid together with ErrNoNewMerc.
func (h *Hirer) Hire(ctx context.Context, row int) (int, error) {
	if !h.open {
		return 0, ErrNotOpen
	}
	var want *merc.HireOffer
	for i := range h.offers {
		if h.offers[i].Row == row {
			want = &h.offers[i]
		}
	}
	if want == nil {
		return 0, fmt.Errorf("%w: row %d", ErrRowUnknown, row)
	}
	if row < 0 || row >= hireRowCount {
		return 0, fmt.Errorf("%w: row %d", ErrRowOffscreen, row)
	}
	now, err := h.Rows(ctx)
	if err != nil {
		return 0, err
	}
	fresh := false
	for _, o := range now {
		if o.Row == row {
			fresh = true
			if o.Price != want.Price {
				return 0, fmt.Errorf("%w: row %d read %d, now %d", ErrPriceChanged, row, want.Price, o.Price)
			}
		}
	}
	if !fresh {
		return 0, fmt.Errorf("%w: row %d is gone", ErrRowUnknown, row)
	}
	before, _, err := h.C.State(ctx)
	if err != nil {
		return 0, err
	}
	if before.Gold < want.Price {
		return 0, fmt.Errorf("%w: %d gold, price %d", ErrCantAfford, before.Gold, want.Price)
	}
	if err := h.C.HoverClick(ctx, hireRowX, hireRowY0+hireRowPitch*row+3, false); err != nil {
		return 0, err
	}
	for i := 0; i < 10; i++ {
		if err := d2dctl.Pause(ctx, h.settle()); err != nil {
			return 0, err
		}
		st, _, err := h.C.State(ctx)
		if err != nil {
			return 0, err
		}
		if paid := before.Gold - st.Gold; paid > 0 {
			h.open = false
			if m, _ := st.Get("merc"); m == "" || m == "-" {
				return paid, ErrNoNewMerc
			}
			return paid, nil
		}
	}
	return 0, ErrNotHired
}

// Unequip is refused: a rehire only happens for a bare merc, and nothing here knows how to strip one.
func (h *Hirer) Unequip(context.Context, merc.Slot) error { return ErrNoUnequip }

// Close cancels the window or the dialog; a miss is harmless.
func (h *Hirer) Close(ctx context.Context) error {
	h.open, h.offers = false, nil
	_ = h.C.PickMenuLine(ctx, "cancel")
	return nil
}
