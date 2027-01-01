package automation

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// PurchasesFile is the purchase ledger's name in the data dir: one JSON object per line, append-only (ADR 0046 item 2).
const PurchasesFile = "automation-purchases.jsonl"

// Purchase is one bought buy row. Gold buys it for one hero (Scope hero, Hero names it), Ether for the whole account (Scope
// account, Hero empty). Key is the payment's order key, unique per row and owner, so a retry books once.
type Purchase struct {
	ID       string `json:"id"`
	Currency string `json:"currency"` // gold | ether
	Scope    string `json:"scope"`    // hero | account
	Hero     string `json:"hero,omitempty"`
	Amount   int    `json:"amount"`
	Key      string `json:"key"`
	At       string `json:"at"` // RFC 3339
}

// Purchases is the file. Safe for concurrent use inside one process. A hero's gold purchase belongs to that hero's name: a new
// hero never inherits it (ADR 0046 item 9: a hardcore death or a retire ends the hero's own buys).
type Purchases struct {
	Path string
	mu   sync.Mutex
}

// Entries reads the file; a missing file is empty and a damaged line is skipped, as the feat ledger does.
func (p *Purchases) Entries() ([]Purchase, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.read()
}

func (p *Purchases) read() ([]Purchase, error) {
	b, err := os.ReadFile(p.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("automation: purchases: %w", err)
	}
	var out []Purchase
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		var e Purchase
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.ID == "" || e.Key == "" {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// Owned says how the row is bought for hero: "account" (Ether), "hero" (gold, that hero) or "" (not bought). Ether wins.
func (p *Purchases) Owned(id, hero string) string {
	es, _ := p.Entries()
	got := ""
	for _, e := range es {
		switch {
		case e.ID != id:
		case e.Scope == "account":
			return "account"
		case e.Scope == "hero" && hero != "" && e.Hero == hero:
			got = "hero"
		}
	}
	return got
}

// Record appends the purchase unless its key is already there. It reports whether a line was written.
func (p *Purchases) Record(e Purchase) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	have, err := p.read()
	if err != nil {
		return false, err
	}
	for _, h := range have {
		if h.Key == e.Key {
			return false, nil
		}
	}
	line, _ := json.Marshal(e)
	if err := os.MkdirAll(filepath.Dir(p.Path), 0o755); err != nil {
		return false, err
	}
	fh, err := os.OpenFile(p.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer fh.Close()
	_, err = fh.Write(append(line, '\n'))
	return err == nil, err
}

// Payer is the money side of a purchase. Both calls are idempotent by key: a repeated key books once, so a crash between the
// payment and the ledger line costs nothing on the retry.
type Payer interface {
	// PayGold takes amount from the hero's stash gold through the ADR 0029 path (the fork's paygold verb, ledgered, never in a measured run).
	PayGold(ctx context.Context, amount int, order string) error
	// SpendEther takes amount from the account's Ether wallet (internal/ether Wallet.SpendKey).
	SpendEther(key string, amount int) error
}

// Refusal is a purchase the payer refused with nothing paid (the pot, the stash or the bot's reserve fell short, a measured run,
// no wallet). Msg is the player's sentence; the routes answer it as "cannot afford" (402) and show it verbatim.
type Refusal struct{ Msg string }

func (r *Refusal) Error() string { return r.Msg }

// Why a buy was refused. The messages are the player's words.
var (
	ErrUnknownRow  = errors.New("There is no such automation.")
	ErrNotBuyable  = errors.New("This automation is earned, not bought.")
	ErrNotOpen     = errors.New("Not open yet: do the feat first.")
	ErrAlreadyOwn  = errors.New("Already yours.")
	ErrNoPrice     = errors.New("This automation has no price in that currency.")
	ErrNoPayer     = errors.New("Buying is not available right now.")
	ErrNoHero      = errors.New("No hero is in play to buy for.")
	ErrDevUnlocked = errors.New("Everything is unlocked in dev mode.")
)

// BuyResult is what a purchase paid.
type BuyResult struct {
	ID       string `json:"id"`
	Currency string `json:"currency"`
	Scope    string `json:"scope"`
	Amount   int    `json:"amount"`
}

// Buy buys the buy row id with currency (gold for this hero, ether for the account). The feat must be open, the row not yet
// owned for this hero, and the payer must have the funds: a payer error leaves nothing booked and the row off. The key is
// stable per row and owner, so a retry after a crash pays once.
func (g *Gate) Buy(ctx context.Context, id, currency string, p Payer, now time.Time) (BuyResult, error) {
	var st *Status
	for _, s := range g.Statuses() {
		if s.ID == id {
			s := s
			st = &s
		}
	}
	a, ok := g.Cat.Find(id)
	switch {
	case !ok || st == nil:
		return BuyResult{}, ErrUnknownRow
	case g.Dev:
		return BuyResult{}, ErrDevUnlocked
	case a.Kind != KindBuy:
		return BuyResult{}, ErrNotBuyable
	case st.Unlocked:
		return BuyResult{}, ErrAlreadyOwn
	case !st.Open:
		return BuyResult{}, ErrNotOpen
	case p == nil || g.Buys == nil:
		return BuyResult{}, ErrNoPayer
	}
	var price *Price
	for i := range a.Prices {
		if a.Prices[i].Currency == currency {
			price = &a.Prices[i]
		}
	}
	if price == nil {
		return BuyResult{}, ErrNoPrice
	}
	hero := ""
	if g.Hero != nil {
		hero = g.Hero()
	}
	e := Purchase{ID: id, Currency: price.Currency, Scope: price.Scope, Amount: price.Amount, At: now.UTC().Format(time.RFC3339)}
	var err error
	switch price.Currency {
	case "gold":
		if hero == "" {
			return BuyResult{}, ErrNoHero
		}
		e.Hero = hero
		e.Key = "automation/" + id + "/hero/" + hero
		err = p.PayGold(ctx, price.Amount, e.Key)
	default:
		e.Key = "automation/" + id + "/account"
		err = p.SpendEther(e.Key, price.Amount)
	}
	if err != nil {
		return BuyResult{}, err
	}
	if _, err := g.Buys.Record(e); err != nil {
		return BuyResult{}, err
	}
	return BuyResult{ID: id, Currency: price.Currency, Scope: price.Scope, Amount: price.Amount}, nil
}
