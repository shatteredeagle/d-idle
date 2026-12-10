package vaultkeep

import (
	"slices"
	"strings"
	"time"

	"d2lod-bot/internal/vault"
)

// The orders strip of the Vault page (card vaultorders): one list for every order kind, read from the state the keeper
// already holds. Nothing here changes what an order does. Texts are the page's (vault.json); this file hands over codes.

// Order kinds.
const (
	KindGold  = "revealgold" // identify paid in gold
	KindSale  = "sale"       // an instant sale (Sell, Sell all)
	KindKeep  = "keep"       // take out of the vault: waits for the hero in town
	KindScrl  = "reveal"     // identify with a scroll: waits for town
	KindSell  = "sell"       // the old queued sale: waits for town
	KindEquip = "equip"      // wear an item: waits for town
	KindTidy  = "tidy"       // the vault sorts itself: the page's Tidy (instant, done at once) or the automatic one (waits for town)
)

// Order row states.
const (
	RowQueued    = "queued"
	RowRunning   = "running"
	RowDone      = "done"
	RowFailed    = "failed"
	RowCancelled = "cancelled"
)

// Wait codes: why a queued order has not moved. The page words them (vault.json orders.wait).
const (
	WaitTown    = "town"    // the hero is not in town
	WaitSafe    = "safe"    // the hero is home and ready: the next safe moment takes it
	WaitDead    = "dead"    // the hero is dead
	WaitPanel   = "panel"   // a panel is open
	WaitCursor  = "cursor"  // an item is on the cursor
	WaitNoGame  = "nogame"  // no game is running
	WaitPayment = "payment" // a gold payment is not confirmed yet
	WaitFull    = "full"    // the stash is full
	WaitVerbs   = "verbs"   // this game build cannot do it
	WaitOff     = "off"     // the feature is switched off
	WaitGate    = "gate"    // another reason the keeper gave
)

// OrderRow is one order as the strip shows it.
type OrderRow struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	State   string   `json:"state"`
	Items   int      `json:"items"`
	Done    int      `json:"done"`
	Wait    string   `json:"wait,omitempty"`    // queued: why it has not run
	AgeSec  int      `json:"ageSec"`            // since it was given (an ended order: since it ended)
	Cancel  bool     `json:"cancel"`            // it can still be taken back
	IDs     []string `json:"ids,omitempty"`     // the records a Cancel names (not for the gold order: its own route)
	Why     string   `json:"why,omitempty"`     // failed: the cause in the keeper's words
	WhyCode string   `json:"whyCode,omitempty"` // failed: the page's cause-and-fix entry
	Gold    int      `json:"gold,omitempty"`    // paid (gold reveal) or earned (sale)
}

// waitCode maps a Ready() answer to a code.
func waitCode(why string) string {
	switch why {
	case "":
		return ""
	case ReasonDead:
		return WaitDead
	case ReasonNoGame:
		return WaitNoGame
	case "not in town":
		return WaitTown
	case "a panel is open":
		return WaitPanel
	case "an item is on the cursor":
		return WaitCursor
	}
	return WaitGate
}

// Hero says where the hero stands for the orders that need town: "" means home and ready, else a wait code.
func (k *Keeper) Hero() string {
	if k.Ready == nil {
		return ""
	}
	return waitCode(k.Ready())
}

func goldWhyCode(note string) string {
	switch {
	case note == ReasonGoldMeasured:
		return "measured"
	case note == ReasonGoldNoFlag:
		return "payoff"
	case strings.HasPrefix(note, "short of gold"):
		return "short"
	}
	return "other"
}

func age(now time.Time, at time.Time) int {
	if at.IsZero() || at.After(now) {
		return 0
	}
	return int(now.Sub(at) / time.Second)
}

func unixAge(now time.Time, sec int64) int {
	if sec <= 0 {
		return 0
	}
	return age(now, time.Unix(sec, 0))
}

// Orders lists every order the page shows: the active ones and the recently ended gold, sale and equip orders. hero is
// Hero(): what queued orders that need town wait for.
func (k *Keeper) Orders() []OrderRow {
	now := k.now()
	hero := k.Hero()
	var out []OrderRow
	if o := k.GoldView(); o != nil {
		row := OrderRow{ID: o.ID, Kind: KindGold, Items: o.Total, Done: o.Done, Gold: o.Paid}
		raw := k.order()
		switch o.State {
		case OrderQueued:
			row.State, row.Wait, row.Cancel = RowQueued, WaitPayment, true
		case OrderPaid:
			row.State = RowRunning
		case OrderRevealed, OrderPartial:
			row.State = RowDone
		case OrderFailed:
			row.State, row.Why, row.WhyCode = RowFailed, o.Note, goldWhyCode(o.Note)
		default:
			row.State = RowCancelled
		}
		if raw != nil {
			row.AgeSec = unixAge(now, raw.Started)
			if raw.Ended > 0 {
				row.AgeSec = unixAge(now, raw.Ended)
			}
		}
		out = append(out, row)
	}
	if o := k.saleOrder(); o != nil {
		if v := k.SaleView(); v != nil {
			row := OrderRow{ID: o.ID, Kind: KindSale, Items: v.Items, Done: v.Done, Gold: v.Gold, AgeSec: unixAge(now, o.Started)}
			switch o.State {
			case SaleQueued:
				row.State, row.Wait = RowQueued, WaitPayment
			case SaleCredited:
				row.State = RowRunning
			case SaleDone:
				row.State = RowDone
			default:
				row.State, row.Why, row.WhyCode = RowFailed, o.Note, salePayCode(o.Note)
			}
			if o.Ended > 0 {
				row.AgeSec = unixAge(now, o.Ended)
			}
			out = append(out, row)
		}
	}
	if st := k.store(); st != nil {
		out = append(out, k.queuedRows(st, now, hero)...)
	}
	out = append(out, k.equipRows(now, hero)...)
	return append(out, k.tidyRows(now, hero)...)
}

// queuedRows groups the records waiting for the town errands into one order per kind (a press queues each record on its
// own, the page shows what the player pressed).
func (k *Keeper) queuedRows(st *vault.Store, now time.Time, hero string) []OrderRow {
	var out []OrderRow
	add := func(kind string, recs []vault.Rec, cancellable func(vault.Rec) bool) {
		if len(recs) == 0 {
			return
		}
		row := OrderRow{ID: kind + "-queue", Kind: kind, State: RowQueued, Items: len(recs)}
		var oldest time.Time
		for _, r := range recs {
			if r.Stage != "" || r.InFlight {
				row.State = RowRunning
			}
			if oldest.IsZero() || r.Updated.Before(oldest) {
				oldest = r.Updated
			}
			if cancellable(r) {
				row.IDs = append(row.IDs, r.ID)
			}
		}
		slices.Sort(row.IDs)
		row.Cancel = len(row.IDs) > 0
		row.AgeSec = age(now, oldest)
		if row.State == RowQueued {
			row.Wait = k.queueWait(kind, hero)
		}
		out = append(out, row)
	}
	var keep []vault.Rec
	for _, r := range st.KeepQueued() {
		if k.isEquipOrder(r.ID) {
			continue // the equip order owns it
		}
		keep = append(keep, r)
	}
	add(KindKeep, keep, func(r vault.Rec) bool { return !r.InFlight })
	var scrl []vault.Rec
	for _, r := range st.RevealQueued() {
		if r.State == vault.Recorded {
			scrl = append(scrl, r)
		}
	}
	add(KindScrl, scrl, func(r vault.Rec) bool { return r.Stage == "" })
	var sell []vault.Rec
	for _, r := range st.SellQueued() {
		if r.Ordered || r.Stage != "" {
			sell = append(sell, r)
		}
	}
	add(KindSell, sell, func(r vault.Rec) bool { return r.Stage == "" })
	return out
}

// queueWait is the reason a queued town errand has not run: the hero's state first, then what the keeper last said.
func (k *Keeper) queueWait(kind, hero string) string {
	if hero != "" {
		return hero
	}
	in := k.Info()
	switch {
	case in.Tripped != "":
		return WaitOff
	case in.Full && kind == KindKeep:
		return WaitFull
	case in.Waiting == ReasonVerbs:
		return WaitVerbs
	case in.Waiting == ReasonOff:
		return WaitOff
	case in.Waiting != "":
		return WaitGate
	}
	return WaitSafe
}

func (k *Keeper) isEquipOrder(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	o := k.bookLocked().orders[id]
	return o != nil && o.active()
}

// equipShown is how long an ended equip order stays on the list (the book keeps them for good).
const equipShown = time.Hour

func (k *Keeper) equipRows(now time.Time, hero string) []OrderRow {
	k.mu.Lock()
	var list []EquipOrder
	for _, o := range k.bookLocked().orders {
		list = append(list, *o)
	}
	k.mu.Unlock()
	slices.SortFunc(list, func(a, b EquipOrder) int { return strings.Compare(a.ID, b.ID) })
	var out []OrderRow
	for _, o := range list {
		row := OrderRow{ID: "equip-" + o.ID, Kind: KindEquip, Items: max(1, len(o.Group)), AgeSec: age(now, o.At)}
		switch o.State {
		case EqQueued:
			row.State, row.Wait, row.Cancel, row.IDs = RowQueued, k.queueWait(KindEquip, hero), !o.Direct, []string{o.ID}
		case EqWithdraw, EqEquipping:
			row.State = RowRunning
		case EqDone:
			row.State, row.Done = RowDone, row.Items
		case EqFailed:
			row.State, row.Why, row.WhyCode = RowFailed, o.Reason, "other"
		case EqCancelled:
			row.State = RowCancelled
		default:
			continue
		}
		if !o.active() && row.AgeSec > int(equipShown/time.Second) {
			continue
		}
		out = append(out, row)
	}
	return out
}
