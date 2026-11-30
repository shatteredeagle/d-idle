package loadoutwords

import (
	"context"
	"errors"
	"regexp"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/bulkid"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/loadout"
)

// Request is one press of a Buy button.
type Request struct {
	Word  string `json:"word"`
	Key   string `json:"key"`             // the page's order key: the same key is the same order, never a second one
	Price int    `json:"price,omitempty"` // the price the page showed (0: not checked)
}

var keyRe = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,48}$`)

func (a *Account) crashed(step string) bool { return a.crash != nil && a.crash(step) }

// afford is the guard rail of ADR 0029 amended 2026-11-28: the stash covers the price AND keeps the bot's own reserve
// (one upkeep round plus its reserve line). It returns the stash read.
func (a *Account) afford(ctx context.Context, price int) (int, error) {
	stash, err := a.Payer.Stash(ctx)
	if err != nil {
		return 0, refuse(ErrPay, "the stash gold could not be read: %v", err)
	}
	if price > stash {
		return stash, refuse(ErrBroke, "costs %s gold, the stash holds %s", bulkid.Thousands(price), bulkid.Thousands(stash))
	}
	if a.Upkeep == nil {
		return stash, refuse(ErrReserve, "the bot's own upkeep cost is not known, so nothing is bought")
	}
	round, reserve, err := a.Upkeep(ctx)
	if err != nil {
		return stash, refuse(ErrReserve, "the bot's own upkeep cost could not be read (%v), so nothing is bought", err)
	}
	if spare := appetite.Wealth(stash, round, reserve); price > spare {
		return stash, refuse(ErrReserve, "costs %s gold; the stash holds %s but keeps %s for the bot's potions, repairs and merc revive",
			bulkid.Thousands(price), bulkid.Thousands(stash), bulkid.Thousands(stash-max(spare, 0)))
	}
	return stash, nil
}

// payGate is what every payment checks first: a measured run, a payer.
func (a *Account) payGate() error {
	switch {
	case a.Measured != nil && a.Measured():
		return refuse(ErrMeasured, "words are never bought in a measured run")
	case a.Payer == nil:
		return refuse(ErrNoPay, "this bot cannot pay from the stash")
	}
	return nil
}

// Buy places and settles one order for the current hero. The reply is the order as it stands; err is a typed *Error.
// A key the ledger knows answers that order (settling it again if it is still open) and never buys twice.
func (a *Account) Buy(ctx context.Context, r Request) (*Order, error) {
	if !keyRe.MatchString(r.Key) {
		return nil, refuse(ErrKey, "send key: 1 to 48 of A-Z a-z 0-9 . _ : -")
	}
	hero, err := a.hero()
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	l, err := a.ledger()
	if err != nil {
		return nil, err
	}
	if prev := l.find(r.Key); prev != nil {
		if prev.Word != r.Word {
			return nil, refuse(ErrKey, "the key %s was used for another word", r.Key)
		}
		o := a.settle(ctx, *prev)
		o.Already = true
		return o, o.err()
	}
	d, ok := a.words.Word(r.Word)
	if !ok {
		return nil, refuse(ErrUnknown, "there is no word %q", r.Word)
	}
	e, err := a.reveals(hero)
	if err != nil {
		return nil, err
	}
	if !e.Allowed(d.Reveal) {
		return nil, refuse(ErrLocked, "%s has not met the moment of this word yet", hero)
	}
	if err := a.grantFirst(hero, e); err != nil { // a reveal whose free grant a crash cut off
		return nil, err
	}
	if l, _ = a.ledger(); l.owns(d.ID) {
		return nil, refuse(ErrOwned, "the word %s is yours already", d.Label)
	}
	if err := a.payGate(); err != nil {
		return nil, err
	}
	if act := l.active(); act != nil {
		if o := a.settle(ctx, *act); o.open() { // an open order is finished first; a new one waits for it
			return nil, refuse(ErrBusy, "another word is still being paid: wait a moment")
		}
	}
	if r.Price > 0 && r.Price != d.Price {
		return nil, refuse(ErrPrice, "the price is %s gold now, not %s: look again", bulkid.Thousands(d.Price), bulkid.Thousands(r.Price))
	}
	if _, err := a.afford(ctx, d.Price); err != nil {
		return nil, err
	}
	o := Order{Key: r.Key, PayID: "lw-" + r.Key, Word: d.ID, Hero: hero, Price: d.Price, State: Queued, At: a.now().Unix()}
	if err := a.putOrder(o); err != nil {
		return nil, refuse(ErrPay, "the order could not be saved (%v): nothing was paid", err)
	}
	a.log("order %s queued: the word %s for %d gold from %s's stash", o.PayID, o.Word, o.Price, hero)
	if a.crashed("journaled") {
		return &o, ErrPending
	}
	out := a.settle(ctx, o)
	return out, out.err()
}

func (a *Account) putOrder(o Order) error {
	l, err := a.ledger()
	if err != nil {
		return err
	}
	next := l.clone()
	next.setOrder(o)
	return a.put(next)
}

// err is the typed error of an order as it stands: nil when done.
func (o *Order) err() error {
	switch o.State {
	case Done:
		return nil
	case Failed:
		return &Error{Code: o.Code, Text: o.Note}
	}
	return refuse(ErrPending, "the payment is not confirmed yet; it is settled again with the same order")
}

// settle moves an order on from where the ledger says it stands. Callers hold mu.
func (a *Account) settle(ctx context.Context, o Order) *Order {
	end := func(state string, code *Error, note string) *Order {
		o.State, o.Note, o.Ended = state, note, a.now().Unix()
		if code != nil {
			o.Code = code.Code
		}
		if err := a.putOrder(o); err != nil {
			a.log("order %s: the ledger could not be written (%v); it is settled again at the next step", o.PayID, err)
		}
		a.log("order %s %s: the word %s %s", o.PayID, state, o.Word, note)
		return &o
	}
	l, err := a.ledger()
	if err != nil {
		return &o
	}
	if o.State == Queued {
		if ownedBy(l, o.PayID) { // owned by this order before the crash: it was paid
			o.State = Paid
		} else {
			if a.Measured != nil && a.Measured() { // left open: the fork may have paid before the run started
				a.log("order %s waits: a measured run never pays", o.PayID)
				return &o
			}
			if a.Payer == nil {
				return &o
			}
			pr, err := a.Payer.PayGold(ctx, o.Price, o.PayID)
			switch {
			case err == nil:
				if a.crashed("paid-unjournaled") {
					return &o
				}
				o.State = Paid
				if !pr.Already {
					o.StashAfter = pr.StashAfter
				}
				if err := a.putOrder(o); err != nil {
					a.log("order %s: paid, the ledger could not be written (%v)", o.PayID, err)
				}
				a.log("order %s paid %d gold from the stash", o.PayID, o.Price)
			case errors.Is(err, d2dctl.ErrPayShort):
				return end(Failed, ErrBroke, "short of gold: the stash holds less than the price")
			case errors.Is(err, d2dctl.ErrPayMeasured):
				return end(Failed, ErrMeasured, "words are never bought in a measured run")
			case errors.Is(err, d2dctl.ErrPayOff):
				return end(Failed, ErrPayOff, "this d2d build cannot take the gold (start it with --vault-pay)")
			case errors.Is(err, d2dctl.ErrPayAmount):
				return end(Failed, ErrPay, "the gold was refused: "+err.Error())
			default: // unanswered: the fork may have paid; the same order id settles it without paying twice
				a.log("order %s: payment unanswered, repeats with the same order id: %v", o.PayID, err)
				return &o
			}
		}
		if a.crashed("paid") {
			return &o
		}
	}
	if o.State != Paid {
		return &o
	}
	// own the word and end the order in one write
	l, _ = a.ledger()
	next := l.clone()
	if !next.owns(o.Word) {
		next.Owned = append(next.Owned, Owned{Word: o.Word, How: ByGold, Order: o.PayID, Price: o.Price, Hero: o.Hero, At: a.now().Unix()})
	}
	o.State, o.Ended = Done, a.now().Unix()
	next.setOrder(o)
	if err := a.put(next); err != nil {
		o.State, o.Ended = Paid, 0
		a.log("order %s: paid, the word could not be written yet (%v); it is tried again at the next step", o.PayID, err)
		return &o
	}
	a.log("order %s done: the word %s is the account's", o.PayID, o.Word)
	return &o
}

func ownedBy(l *ledger, payID string) bool {
	for _, w := range l.Owned {
		if w.Order == payID {
			return true
		}
	}
	return false
}

// Resume finishes an order a restart or a lost reply left open. It pays nothing new.
func (a *Account) Resume(ctx context.Context) *Order {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, err := a.ledger()
	if err != nil {
		return nil
	}
	if act := l.active(); act != nil {
		return a.settle(ctx, *act)
	}
	return nil
}

// ---- the view ----

// WordView is one word as the picker shows it.
type WordView struct {
	ID      string             `json:"id"`
	Label   string             `json:"label"`
	Phrase  string             `json:"phrase"`
	Meaning string             `json:"meaning"`
	How     string             `json:"how"`  // the one-sentence word-of-mouth reason it showed up (the [?] text)
	Fits    []string           `json:"fits"` // the editor labels of the slots it may narrow (Attack, Keep up, ...)
	N       *loadout.WordRange `json:"n,omitempty"`
	Price   int                `json:"price"`
	State   string             `json:"state"` // revealed, owned or hidden
	Free    bool               `json:"free,omitempty"`
	Active  bool               `json:"active"` // the hero's play reads it (card wordsexec)
	OK      bool               `json:"ok"`     // Buy would be accepted now
	Code    string             `json:"code,omitempty"`
	Why     string             `json:"why,omitempty"`
}

// StateHidden is a word this hero has not revealed: shown as not yet earned with the sentence of how it shows up
// (wireframe v2, user 2026-11-29: the earned caption replaces the earlier "absent, no hint"); it cannot be bought.
const StateHidden = "hidden"

// View is GET /api/loadout/words: every word in table order; the ones this hero has not revealed are StateHidden, even
// when the account bought them on another hero.
type View struct {
	Schema string     `json:"schema"`
	Hero   string     `json:"hero"`
	Stash  int        `json:"stash,omitempty"`
	Code   string     `json:"code,omitempty"` // why nothing can be bought now (measured, noshop, nohero)
	Why    string     `json:"why,omitempty"`
	Words  []WordView `json:"words"`
	Order  *Order     `json:"order,omitempty"` // the open order, else the last one
}

// View lists the current hero's words. It reads the stash once.
func (a *Account) View(ctx context.Context) (View, error) {
	v := View{Schema: Schema, Words: []WordView{}}
	hero, err := a.hero()
	if err != nil {
		v.Code, v.Why = ErrNoHero.Code, err.Error()
		return v, nil
	}
	v.Hero = hero
	a.mu.Lock()
	defer a.mu.Unlock()
	e, err := a.reveals(hero)
	if err != nil {
		return v, err
	}
	if err := a.grantFirst(hero, e); err != nil {
		return v, err
	}
	l, err := a.ledger()
	if err != nil {
		return v, err
	}
	if len(l.Orders) > 0 {
		o := l.Orders[len(l.Orders)-1]
		if act := l.active(); act != nil {
			o = *act
		}
		v.Order = &o
	}
	gate := a.payGate()
	stash := 0
	if gate == nil {
		if stash, err = a.Payer.Stash(ctx); err == nil {
			v.Stash = stash
		}
	} else {
		var ge *Error
		errors.As(gate, &ge)
		v.Code, v.Why = ge.Code, ge.Text
	}
	for _, d := range a.words.List {
		w := WordView{ID: d.ID, Label: d.Label, Phrase: d.Phrase, Meaning: d.Meaning, Fits: d.Labels(), N: d.N,
			Price: d.Price, State: StateRevealed, Active: d.Active()}
		if en, err := a.ladder.Entry(d.Reveal); err == nil {
			if ov, err := a.ladder.Overlay(en.Reveal.Overlay); err == nil {
				w.How = ov.How
			}
		}
		if !e.Allowed(d.Reveal) { // not yet earned: the word and how it shows up, nothing to buy (wireframe v2)
			w.State, w.Price, w.Fits = StateHidden, 0, nil
			v.Words = append(v.Words, w)
			continue
		}
		if i := ownedIndex(l, d.ID); i >= 0 {
			w.State, w.Free = StateOwned, l.Owned[i].How == ByFree
		} else {
			err := gate
			if err == nil {
				_, err = a.afford(ctx, d.Price)
			}
			if err != nil {
				var we *Error
				errors.As(err, &we)
				w.Code, w.Why = we.Code, we.Text
			}
			w.OK = err == nil
		}
		v.Words = append(v.Words, w)
	}
	return v, nil
}

func ownedIndex(l *ledger, word string) int {
	for i, o := range l.Owned {
		if o.Word == word {
			return i
		}
	}
	return -1
}
