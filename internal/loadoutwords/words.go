// Package loadoutwords is the progression of the loadout condition words (O3, docs/design/combat-loadout-2026-11-28.md
// section 6 and its amendment; card wordsreveal; ADR 0029 amended 2026-11-28). A play moment REVEALS a word for one
// HERO (the ladder rows "word.<id>", data/unlocks/ladder.json, opened in a per-hero unlock file); STASH GOLD teaches it
// once for the ACCOUNT (this package's ledger); a hero may author with a word it has revealed and the account owns. The
// account's first word is free at its reveal. Prices come from data/loadout/words.json (placeholders, U), never from
// the page. The words change no play yet: the executor does not read them (internal/loadout, activePredicates).
//
//	queued -> paid -> done | failed        one order at a time, ledger loadout-words-<profile>.json fsynced at every step
//
// Crash safety is the vault shop's (internal/vaultkeep/shop.go): the order is journaled before the payment, the payment
// is the fork's `debug paygold` with an order id derived from the player's key (a repeat answers already and pays
// nothing), and the word is written owned in the same write that ends the order, so a replay after a crash at any step
// pays once and owns once.
package loadoutwords

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"sync"
	"time"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/unlock"
)

// Group is the ladder group of the word reveals.
const Group = "words"

// Schema names the view of GET /api/loadout/words.
const Schema = "watch.loadoutwords/1"

// Word states on the page. A word the hero has not revealed is not listed at all (no hint).
const (
	StateRevealed = "revealed" // the hero saw the moment; the account has not bought it
	StateOwned    = "owned"    // revealed here and owned by the account: usable on this hero
)

// How a word came to be owned.
const (
	ByGold = "bought"
	ByFree = "free" // the account's first word, free at its reveal
)

// Order states.
const (
	Queued = "queued"
	Paid   = "paid"
	Done   = "done"
	Failed = "failed"
)

// Error is a typed refusal; errors.Is matches on the code.
type Error struct{ Code, Text string }

func (e *Error) Error() string {
	if e.Text == "" {
		return "loadout words: " + e.Code
	}
	return e.Text
}

func (e *Error) Is(t error) bool {
	o, ok := t.(*Error)
	return ok && o.Code == e.Code
}

// Refusal codes. The page shows Text; Code is for tests and the API.
var (
	ErrUnknown  = &Error{Code: "unknown"}  // not in the word table
	ErrLocked   = &Error{Code: "locked"}   // this hero has not revealed the word
	ErrOwned    = &Error{Code: "owned"}    // the account owns it already
	ErrBroke    = &Error{Code: "broke"}    // the stash holds less than the price
	ErrReserve  = &Error{Code: "reserve"}  // the price would take the stash below the bot's own reserve
	ErrMeasured = &Error{Code: "measured"} // a measured run (D2BOT_RUN)
	ErrNoPay    = &Error{Code: "noshop"}   // no payer wired
	ErrPayOff   = &Error{Code: "payoff"}   // the fork refused: no --vault-pay
	ErrPrice    = &Error{Code: "price"}    // the page saw another price: redraw
	ErrBusy     = &Error{Code: "busy"}     // another order is still being paid
	ErrKey      = &Error{Code: "key"}      // a bad order key, or a key already used for another word
	ErrNoHero   = &Error{Code: "nohero"}   // no hero in a game yet
	ErrPending  = &Error{Code: "pending"}  // the payment is not confirmed yet; the same key settles it
	ErrPay      = &Error{Code: "pay"}      // the payment failed otherwise
)

func refuse(base *Error, format string, a ...any) error {
	return &Error{Code: base.Code, Text: fmt.Sprintf(format, a...)}
}

// Payer is the stash-gold side (the vault shop's payer with the words' ledger reason): a fresh stash read and the fork's
// paygold verb through d2dctl.Pay (ledgered first, idempotent by order id, never the purse, refused in a measured run).
type Payer interface {
	Stash(ctx context.Context) (int, error)
	PayGold(ctx context.Context, amount int, order string) (d2dctl.PayResult, error)
}

// Upkeep is the bot's own reserve, protected before any purchase (ADR 0029 amended 2026-11-28).
type Upkeep func(ctx context.Context) (round appetite.Costs, reserve int, err error)

// Account holds the words of one account (a bot profile): the per-hero reveals and the account's ledger. Hooks are
// late-bound; a nil hook refuses rather than guesses.
type Account struct {
	Dir      string        // the profile's state dir; "" keeps everything in memory (tests)
	Profile  string        // the account (bot profile) name
	Hero     func() string // the hero in the game now ("" before one)
	Payer    Payer
	Upkeep   Upkeep
	Measured func() bool
	Log      func(string) // one line per step; the card's evidence lines start "loadout words:"
	Now      func() time.Time

	words  *loadout.Words
	ladder *unlock.Ladder // the words group only

	mu     sync.Mutex
	heroes map[string]*unlock.Engine
	mem    *ledger
	crash  func(step string) bool // tests: true stops the order right after step, as a process kill would
}

// New builds an account over a word table and the ladder (nil: the shipped ones). Every word needs its ladder row and
// every word row its word: a gap is an error naming it.
func New(words *loadout.Words, l *unlock.Ladder) (*Account, error) {
	var err error
	if words == nil {
		if words, err = loadout.ShippedWords(); err != nil {
			return nil, err
		}
	}
	if l == nil {
		if l, err = unlock.Shipped(); err != nil {
			return nil, err
		}
	}
	g := l.Group(Group)
	for _, d := range words.List {
		e, err := g.Entry(d.Reveal)
		if err != nil {
			return nil, fmt.Errorf("loadout words: %q has no ladder row %q in group %s", d.ID, d.Reveal, Group)
		}
		if _, err := g.Overlay(e.Reveal.Overlay); err != nil {
			return nil, fmt.Errorf("loadout words: %q: its row %q has no reveal overlay with a how sentence", d.ID, d.Reveal)
		}
	}
	for _, e := range g.Entries {
		if _, ok := words.Word(e.ID[len(loadout.WordRevealPrefix):]); len(e.ID) <= len(loadout.WordRevealPrefix) || !ok {
			return nil, fmt.Errorf("loadout words: ladder row %q names no word of the table", e.ID)
		}
	}
	return &Account{words: words, ladder: g, heroes: map[string]*unlock.Engine{}}, nil
}

func (a *Account) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *Account) log(format string, args ...any) {
	if a.Log != nil {
		a.Log("loadout words: " + fmt.Sprintf(format, args...))
	}
}

var heroRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// hero is the current hero name, or ErrNoHero.
func (a *Account) hero() (string, error) {
	h := ""
	if a.Hero != nil {
		h = a.Hero()
	}
	if !heroRe.MatchString(h) {
		return "", refuse(ErrNoHero, "the hero is not in a game yet")
	}
	return h, nil
}

// reveals is the hero's reveal file (callers hold mu): unlocks-<profile>~words~<hero>.json beside the profile's own.
func (a *Account) reveals(hero string) (*unlock.Engine, error) {
	if e := a.heroes[hero]; e != nil {
		return e, nil
	}
	e, err := unlock.Open(a.Dir, a.Profile+"~words~"+hero, a.ladder, a.Now)
	if err != nil {
		return nil, err
	}
	a.heroes[hero] = e
	return e, nil
}

// revealed lists the word ids the hero has revealed, oldest reveal first (table order on a tie).
func revealed(e *unlock.Engine) []string {
	var st []unlock.State
	for _, s := range e.States(Group) {
		if s.Open {
			st = append(st, s)
		}
	}
	sort.SliceStable(st, func(i, j int) bool { return st[i].At < st[j].At })
	out := make([]string, len(st))
	for i, s := range st {
		out[i] = s.ID[len(loadout.WordRevealPrefix):]
	}
	return out
}

// Observe feeds one ladder event to the current hero's reveals (every event the profile's ladder sees). A word it
// reveals is logged, and the account's first word is owned at once, free.
func (a *Account) Observe(ev unlock.Event) error {
	hero, err := a.hero()
	if err != nil {
		return nil // no hero, nothing to reveal for
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	e, err := a.reveals(hero)
	if err != nil {
		return err
	}
	opened, err := e.Observe(ev)
	if err != nil {
		return err
	}
	for _, en := range opened {
		a.log("%s revealed the word %s (%s)", hero, en.ID[len(loadout.WordRevealPrefix):], ev.Type)
	}
	if len(opened) > 0 {
		return a.grantFirst(hero, e)
	}
	return nil
}

// grantFirst owns the account's first word, free, when the account owns none and has no open order: the word the hero
// revealed first. Callers hold mu. Idempotent: it does nothing once anything is owned.
func (a *Account) grantFirst(hero string, e *unlock.Engine) error {
	l, err := a.ledger()
	if err != nil {
		return err
	}
	if len(l.Owned) > 0 || l.active() != nil {
		return nil
	}
	ids := revealed(e)
	if len(ids) == 0 {
		return nil
	}
	next := l.clone()
	next.Owned = append(next.Owned, Owned{Word: ids[0], How: ByFree, Hero: hero, At: a.now().Unix()})
	if err := a.put(next); err != nil {
		return err
	}
	a.log("%s: the word %s is the account's first word, owned free", hero, ids[0])
	return nil
}

// Usable says whether the current hero may author with the word: revealed here and owned by the account.
func (a *Account) Usable(word string) bool {
	hero, err := a.hero()
	if err != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	e, err := a.reveals(hero)
	if err != nil || !e.Allowed(loadout.WordRevealPrefix+word) {
		return false
	}
	l, err := a.ledger()
	return err == nil && l.owns(word)
}

// ---- the account ledger ----

// Owned is one word the account owns.
type Owned struct {
	Word  string `json:"word"`
	How   string `json:"how"`             // bought or free
	Order string `json:"order,omitempty"` // the paygold order id of a bought word
	Price int    `json:"price,omitempty"`
	Hero  string `json:"hero"` // the hero whose stash paid (or who revealed the free word)
	At    int64  `json:"at"`
}

// Order is one purchase in the ledger.
type Order struct {
	Key        string `json:"key"`
	PayID      string `json:"payId"` // the paygold order id
	Word       string `json:"word"`
	Hero       string `json:"hero"`
	Price      int    `json:"price"`
	State      string `json:"state"`
	StashAfter int    `json:"stashAfter,omitempty"`
	Code       string `json:"code,omitempty"`
	Note       string `json:"note,omitempty"`
	At         int64  `json:"at"`
	Ended      int64  `json:"ended,omitempty"`
	Already    bool   `json:"already,omitempty"` // the reply only: the key named an earlier order, nothing new was bought
}

func (o *Order) open() bool { return o.State == Queued || o.State == Paid }

// ReasonPrefix starts the cheat ledger reason of a word payment (the d2dctl.Pay ReasonPrefix the wiring sets).
const ReasonPrefix = "player loadout word order "

// Reason is the ledger reason ADR 0029 names for this class.
func (o *Order) Reason() string { return ReasonPrefix + o.PayID }

type ledger struct {
	V      int     `json:"v"`
	Owned  []Owned `json:"owned"`
	Orders []Order `json:"orders"`
}

const keepOrders = 64 // finished orders kept (an old key then counts as new; the owned list still refuses a double)

func (l *ledger) clone() *ledger {
	return &ledger{V: 1, Owned: slices.Clone(l.Owned), Orders: slices.Clone(l.Orders)}
}

func (l *ledger) owns(word string) bool {
	return slices.ContainsFunc(l.Owned, func(o Owned) bool { return o.Word == word })
}

func (l *ledger) active() *Order {
	for i := range l.Orders {
		if l.Orders[i].open() {
			o := l.Orders[i]
			return &o
		}
	}
	return nil
}

func (l *ledger) find(key string) *Order {
	for i := range l.Orders {
		if l.Orders[i].Key == key {
			o := l.Orders[i]
			return &o
		}
	}
	return nil
}

func (l *ledger) setOrder(o Order) {
	if i := slices.IndexFunc(l.Orders, func(x Order) bool { return x.Key == o.Key }); i >= 0 {
		l.Orders[i] = o
	} else {
		l.Orders = append(l.Orders, o)
	}
	for len(l.Orders) > keepOrders {
		i := slices.IndexFunc(l.Orders, func(x Order) bool { return !x.open() })
		if i < 0 {
			break
		}
		l.Orders = slices.Delete(l.Orders, i, i+1)
	}
}

// LedgerPath is the account's ledger file in the profile's state dir.
func LedgerPath(dir, profile string) string {
	return filepath.Join(dir, "loadout-words-"+profile+".json")
}

func (a *Account) path() string {
	if a.Dir == "" {
		return ""
	}
	return LedgerPath(a.Dir, a.Profile)
}

// ledger loads the account's ledger once (callers hold mu). An unreadable file is an error: guessing could pay twice.
func (a *Account) ledger() (*ledger, error) {
	if a.mem != nil {
		return a.mem, nil
	}
	l := &ledger{V: 1}
	if p := a.path(); p != "" {
		b, err := os.ReadFile(p)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			return nil, err
		default:
			if err := json.Unmarshal(b, l); err != nil {
				return nil, fmt.Errorf("loadout words ledger %s: %w", filepath.Base(p), err)
			}
		}
	}
	a.mem = l
	return l, nil
}

// put writes the ledger durably (temp file, fsync, rename, fsync dir), then keeps it.
func (a *Account) put(l *ledger) error {
	if p := a.path(); p != "" {
		if err := writeSynced(p, l); err != nil {
			return err
		}
	}
	a.mem = l
	return nil
}

func writeSynced(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}
