package vaultkeep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/bulkid"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// The vault tab shop (card tabshop, docs/design/vault-tabs-2026-11-28.md section 9; ADR 0029 amended 2026-11-28: a
// player-paid management cost). The player buys, with the hero's STASH gold, a plain tab, the next affinity tier of a
// plain tab, a currency tab, or the next cap tier of a currency tab. Every price comes from data/vault/tabs.json
// (placeholders, U); none is in Go and none comes from the page.
//
//	queued -> paid -> done | failed        one order at a time, journal shop.json fsynced at every step
//
// Crash safety: the order is journaled before the payment; the payment is the fork's `debug paygold` with an order id
// derived from the player's key (a repeat answers already and changes nothing); the `tab` line is written only when the
// target is not yet in the store (the target tab id and tier are fixed in the journal), so a replay after a crash at any
// step pays once and creates the tab once. A paid order is never refunded and never dropped: it is finished at the next
// Resume.

// Shop purchases (the `buy` of an order).
const (
	BuyTab      = "tab"      // one more plain grid tab
	BuyAffinity = "affinity" // the next affinity tier of a plain tab (none, rarity, item type, type plus rarity)
	BuyCurrency = "currency" // a currency tab (gems, runes, any currency the data file lists)
	BuyCap      = "cap"      // the next per-type cap tier of a currency tab
)

// Shop order states.
const (
	ShopQueued = "queued"
	ShopPaid   = "paid"
	ShopDone   = "done"
	ShopFailed = "failed"
)

// ShopError is a typed refusal; errors.Is matches on the code.
type ShopError struct{ Code, Text string }

func (e *ShopError) Error() string {
	if e.Text == "" {
		return "vault shop: " + e.Code
	}
	return e.Text
}

func (e *ShopError) Is(t error) bool {
	o, ok := t.(*ShopError)
	return ok && o.Code == e.Code
}

// Refusal codes. The page shows Text; Code is for tests and the API.
var (
	ErrShopOff        = &ShopError{Code: "tabs_off"}    // loot.vaultTabs 0, or no vault yet
	ErrShopLocked     = &ShopError{Code: "locked"}      // the reveal ladder row vaultshop has not opened
	ErrShopMeasured   = &ShopError{Code: "measured"}    // a measured run (D2BOT_RUN)
	ErrShopNoPay      = &ShopError{Code: "noshop"}      // no payer wired, or the fork has no vault.paygold
	ErrShopPayOff     = &ShopError{Code: "payoff"}      // the fork refused: no --vault-pay
	ErrShopBroke      = &ShopError{Code: "broke"}       // the stash holds less than the price
	ErrShopReserve    = &ShopError{Code: "reserve"}     // the price would take the stash below the bot's own reserve
	ErrShopUnknownTab = &ShopError{Code: "unknown_tab"} // no such tab
	ErrShopUnknown    = &ShopError{Code: "unknown"}     // not sold: an unknown buy, or a currency the data file does not price
	ErrShopKind       = &ShopError{Code: "kind"}        // the tab cannot take this upgrade (main tab, currency vs grid)
	ErrShopMaxTier    = &ShopError{Code: "max_tier"}    // the last tier (or the last plain tab) is owned
	ErrShopOwned      = &ShopError{Code: "owned"}       // the currency tab is owned already
	ErrShopConfirm    = &ShopError{Code: "confirm"}     // the price needs the second tap
	ErrShopPrice      = &ShopError{Code: "price"}       // the page saw another price: redraw
	ErrShopBusy       = &ShopError{Code: "busy"}        // another order is still being paid
	ErrShopKey        = &ShopError{Code: "key"}         // a bad order key, or a key already used for another purchase
	ErrShopPending    = &ShopError{Code: "pending"}     // the payment is not confirmed yet; the same key settles it
	ErrShopPay        = &ShopError{Code: "pay"}         // the payment failed otherwise
)

func shopErr(base *ShopError, format string, a ...any) error {
	return &ShopError{Code: base.Code, Text: fmt.Sprintf(format, a...)}
}

// ShopPayer is the stash-gold side: a fresh stash read and the fork's paygold verb. The gold reveal's GoldPayer satisfies
// it, so the shop pays through exactly the path ADR 0029 names (d2dctl.Pay: ledgered first, idempotent by order id, never
// the purse, refused in a measured run).
type ShopPayer interface {
	Stash(ctx context.Context) (int, error)
	PayGold(ctx context.Context, amount int, order string) (d2dctl.PayResult, error)
}

// Upkeep is the bot's own reserve, protected before any purchase (ADR 0029, amended 2026-11-28): the gold of one upkeep
// round (town.CycleCosts: repairs, potions and scrolls, a merc revive) and the bot's reserve line (town.BotReserve).
type Upkeep func(ctx context.Context) (round appetite.Costs, reserve int, err error)

// Shop sells tabs and tiers for one hero's vault. All hooks are late-bound; a nil hook refuses rather than guesses.
type Shop struct {
	Store    func() *vault.Store // the hero's vault (its TabsOn is the knob loot.vaultTabs)
	Payer    ShopPayer
	Upkeep   Upkeep
	Revealed func() bool   // the reveal ladder row vaultshop is open
	Measured func() bool   // D2BOT_RUN names a run
	Confirm  func() int    // a price at or over this needs the second tap (loot.vaultRevealGoldConfirm); 0 none
	Journal  func() string // the hero's shop.json; "" keeps the journal in memory (tests)
	Log      func(string)  // one line per order step (the card's evidence line starts "vault shop:")
	Now      func() time.Time

	cfg *vaultplace.Config

	mu     sync.Mutex
	mem    *shopJournal
	loaded string
	crash  func(step string) bool // tests: true stops the order right after step, as a process kill would
}

// NewShop prices from cfg (nil: the embedded data/vault/tabs.json).
func NewShop(cfg *vaultplace.Config) (*Shop, error) {
	if cfg == nil {
		c, err := vaultplace.Parse(vaultdata.Tabs)
		if err != nil {
			return nil, err
		}
		cfg = c
	}
	return &Shop{cfg: cfg}, nil
}

// ShopRequest is one press of a shop button.
type ShopRequest struct {
	Buy      string `json:"buy"`
	Tab      string `json:"tab,omitempty"`      // affinity, cap: the tab to upgrade
	Currency string `json:"currency,omitempty"` // currency: which currency tab
	Key      string `json:"key"`                // the page's order key: the same key is the same order, never a second one
	Confirm  bool   `json:"confirm,omitempty"`
	Price    int    `json:"price,omitempty"` // the price the page showed (0: not checked)
}

// ShopOrder is a journal entry.
type ShopOrder struct {
	Key        string `json:"key"`
	PayID      string `json:"payId"` // the paygold order id
	Buy        string `json:"buy"`
	Tab        string `json:"tab"`  // the target tab id (a new plain tab's id is fixed when the order is made)
	Kind       string `json:"kind"` // the target tab's kind
	Tier       int    `json:"tier,omitempty"`
	Price      int    `json:"price"`
	State      string `json:"state"`
	StashAfter int    `json:"stashAfter,omitempty"`
	Code       string `json:"code,omitempty"` // a failed order's refusal code
	Note       string `json:"note,omitempty"`
	At         int64  `json:"at"`
	Ended      int64  `json:"ended,omitempty"`
	Already    bool   `json:"already,omitempty"` // the reply only: the key named an order made before, nothing new was bought
}

func (o *ShopOrder) active() bool { return o.State == ShopQueued || o.State == ShopPaid }

// Reason is the `tab` line's reason and the ledger reason ADR 0029 names.
func (o *ShopOrder) Reason() string { return "player vault shop order " + o.PayID }

type shopJournal struct {
	V      int         `json:"v"`
	Orders []ShopOrder `json:"orders"`
}

const shopKeep = 64 // finished orders the journal keeps (an old key then counts as new; the store still refuses a double)

var shopKeyRe = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,48}$`)

func (s *Shop) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Shop) log(format string, a ...any) {
	if s.Log != nil {
		s.Log("vault shop: " + fmt.Sprintf(format, a...))
	}
}

func (s *Shop) store() *vault.Store {
	if s.Store == nil {
		return nil
	}
	return s.Store()
}

// ---- journal ----

func (s *Shop) journalPath() string {
	if s.Journal == nil {
		return ""
	}
	return s.Journal()
}

// journal loads the hero's journal (callers hold mu). An unreadable file is an error: guessing could pay twice.
func (s *Shop) journal() (*shopJournal, error) {
	path := s.journalPath()
	if path == "" {
		if s.mem == nil {
			s.mem = &shopJournal{V: 1}
		}
		return s.mem, nil
	}
	if s.loaded == path && s.mem != nil {
		return s.mem, nil
	}
	j := &shopJournal{V: 1}
	b, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(b, j); err != nil {
			return nil, fmt.Errorf("vault shop journal %s: %w", filepath.Base(path), err)
		}
	}
	s.mem, s.loaded = j, path
	return j, nil
}

// put stores o (replacing the entry with its key) and writes the journal durably: temp file, fsync, rename, fsync dir.
func (s *Shop) put(o ShopOrder) error {
	j, err := s.journal()
	if err != nil {
		return err
	}
	next := &shopJournal{V: 1, Orders: slices.Clone(j.Orders)}
	if i := slices.IndexFunc(next.Orders, func(x ShopOrder) bool { return x.Key == o.Key }); i >= 0 {
		next.Orders[i] = o
	} else {
		next.Orders = append(next.Orders, o)
	}
	for len(next.Orders) > shopKeep {
		i := slices.IndexFunc(next.Orders, func(x ShopOrder) bool { return !x.active() })
		if i < 0 {
			break
		}
		next.Orders = slices.Delete(next.Orders, i, i+1)
	}
	if path := s.journalPath(); path != "" {
		if err := writeSynced(path, next); err != nil {
			return err
		}
	}
	s.mem = next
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

func (s *Shop) find(key string) (*ShopOrder, error) {
	j, err := s.journal()
	if err != nil {
		return nil, err
	}
	for i := range j.Orders {
		if j.Orders[i].Key == key {
			o := j.Orders[i]
			return &o, nil
		}
	}
	return nil, nil
}

func (s *Shop) activeOrder() (*ShopOrder, error) {
	j, err := s.journal()
	if err != nil {
		return nil, err
	}
	for i := range j.Orders {
		if j.Orders[i].active() {
			o := j.Orders[i]
			return &o, nil
		}
	}
	return nil, nil
}

// ---- offers and prices ----

// quote is what a request would buy now: the target and its price from the data file.
type quote struct {
	buy, tab, kind string
	tier, price    int
}

func tabByID(tabs []vault.Tab, id string) (vault.Tab, bool) {
	i := slices.IndexFunc(tabs, func(t vault.Tab) bool { return t.ID == id })
	if i < 0 {
		return vault.Tab{}, false
	}
	return tabs[i], true
}

func (s *Shop) currencyDef(id string) (vaultplace.CurrencyDef, bool) {
	i := slices.IndexFunc(s.cfg.Currency, func(d vaultplace.CurrencyDef) bool { return d.ID == id })
	if i < 0 {
		return vaultplace.CurrencyDef{}, false
	}
	return s.cfg.Currency[i], true
}

// boughtPlain is how many plain tabs the hero bought: the plain tabs it has beyond the free starters.
func (s *Shop) boughtPlain(tabs []vault.Tab) int {
	have, free := 0, 0
	for _, t := range tabs {
		if t.Kind == vault.KindPlain {
			have++
		}
	}
	for _, t := range s.cfg.Start {
		if t.Kind == vaultplace.KindPlain {
			free++
		}
	}
	return max(have-free, 0)
}

func nextTabID(tabs []vault.Tab) string {
	for n := 1; ; n++ {
		id := "t" + strconv.Itoa(n)
		if _, ok := tabByID(tabs, id); !ok {
			return id
		}
	}
}

func (s *Shop) quote(tabs []vault.Tab, r ShopRequest) (quote, error) {
	switch r.Buy {
	case BuyTab:
		k := s.boughtPlain(tabs) + 1
		p, ok := s.cfg.PlainTabPrice(k)
		if !ok {
			return quote{}, shopErr(ErrShopMaxTier, "every plain tab the shop sells is bought (%d)", k-1)
		}
		return quote{buy: BuyTab, tab: nextTabID(tabs), kind: vault.KindPlain, price: p}, nil
	case BuyAffinity:
		t, ok := tabByID(tabs, r.Tab)
		switch {
		case !ok:
			return quote{}, shopErr(ErrShopUnknownTab, "there is no tab %q", r.Tab)
		case t.Kind != vault.KindPlain:
			return quote{}, shopErr(ErrShopKind, "only a plain tab takes an affinity (%s is %s)", t.ID, t.Kind)
		case t.AffTier >= len(s.cfg.Prices.Affinity):
			return quote{}, shopErr(ErrShopMaxTier, "the %s tab owns the last affinity tier", t.ID)
		}
		return quote{buy: BuyAffinity, tab: t.ID, kind: t.Kind, tier: t.AffTier + 1, price: s.cfg.Prices.Affinity[t.AffTier]}, nil
	case BuyCurrency:
		def, ok := s.currencyDef(r.Currency)
		price, priced := s.cfg.Prices.CurrencyTab[r.Currency]
		if !ok || !priced {
			return quote{}, shopErr(ErrShopUnknown, "the shop does not sell a %q tab", r.Currency)
		}
		if _, owned := tabByID(tabs, def.ID); owned {
			return quote{}, shopErr(ErrShopOwned, "the %s tab is bought already", def.ID)
		}
		return quote{buy: BuyCurrency, tab: def.ID, kind: def.ID, tier: 1, price: price}, nil
	case BuyCap:
		t, ok := tabByID(tabs, r.Tab)
		if !ok {
			return quote{}, shopErr(ErrShopUnknownTab, "there is no tab %q", r.Tab)
		}
		def, isCur := s.currencyDef(t.Kind)
		if t.Grid() || !isCur {
			return quote{}, shopErr(ErrShopKind, "only a currency tab has a cap tier (%s is %s)", t.ID, t.Kind)
		}
		cur := max(t.CapTier, 1)
		prices := s.cfg.Prices.CapTiers[def.ID]
		if cur >= len(def.Caps) || cur-1 >= len(prices) {
			return quote{}, shopErr(ErrShopMaxTier, "the %s tab owns the last cap tier", t.ID)
		}
		return quote{buy: BuyCap, tab: t.ID, kind: t.Kind, tier: cur + 1, price: prices[cur-1]}, nil
	}
	return quote{}, shopErr(ErrShopUnknown, "the shop does not sell %q", r.Buy)
}

// gate is what every order and offer checks first: the knob, the reveal, a measured run, a payer.
func (s *Shop) gate() (*vault.Store, error) {
	st := s.store()
	switch {
	case st == nil || !st.TabsOn():
		return nil, shopErr(ErrShopOff, "vault tabs are switched off: turn them on in the settings")
	case s.Revealed == nil || !s.Revealed():
		return nil, shopErr(ErrShopLocked, "the vault shop is not unlocked yet")
	case s.Measured != nil && s.Measured():
		return nil, shopErr(ErrShopMeasured, "the vault shop never pays in a measured run")
	case s.Payer == nil:
		return nil, shopErr(ErrShopNoPay, "this bot cannot pay from the stash")
	}
	return st, nil
}

// afford is the guard rail of ADR 0029 amended 2026-11-28: the stash must cover the price AND keep the bot's own reserve
// (one upkeep round plus its reserve line, appetite.Wealth). It returns the stash read.
func (s *Shop) afford(ctx context.Context, price int) (int, error) {
	stash, err := s.Payer.Stash(ctx)
	if err != nil {
		return 0, shopErr(ErrShopPay, "the stash gold could not be read: %v", err)
	}
	if price > stash {
		return stash, shopErr(ErrShopBroke, "costs %s gold and the stash holds %s: %s more gold needed", bulkid.Thousands(price), bulkid.Thousands(stash), bulkid.Thousands(price-stash))
	}
	if s.Upkeep == nil {
		return stash, shopErr(ErrShopReserve, "the bot's own upkeep cost is not known, so nothing is bought")
	}
	round, reserve, err := s.Upkeep(ctx)
	if err != nil {
		return stash, shopErr(ErrShopReserve, "the bot's own upkeep cost could not be read (%v), so nothing is bought", err)
	}
	if spare := appetite.Wealth(stash, round, reserve); price > spare {
		return stash, shopErr(ErrShopReserve, "costs %s gold; the stash holds %s but keeps %s back for potions, repairs and the mercenary",
			bulkid.Thousands(price), bulkid.Thousands(stash), bulkid.Thousands(stash-max(spare, 0)))
	}
	return stash, nil
}

// ---- orders ----

// Buy places and settles one order. The reply is the order as it stands; err is a typed *ShopError. A key the journal
// knows answers that order (settling it again if it is still open) and never buys twice.
func (s *Shop) Buy(ctx context.Context, r ShopRequest) (*ShopOrder, error) {
	if !shopKeyRe.MatchString(r.Key) {
		return nil, shopErr(ErrShopKey, "send key: 1 to 48 of A-Z a-z 0-9 . _ : -")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.gate()
	if err != nil {
		return nil, err
	}
	if prev, err := s.find(r.Key); err != nil {
		return nil, err
	} else if prev != nil {
		if !sameAsk(prev, r) {
			return nil, shopErr(ErrShopKey, "the key %s was used for another purchase", r.Key)
		}
		o := s.settle(ctx, st, *prev)
		o.Already = true
		return o, o.err()
	}
	if a, err := s.activeOrder(); err != nil {
		return nil, err
	} else if a != nil {
		o := s.settle(ctx, st, *a) // an open order is finished first; a new one waits for it
		if o.active() {
			return nil, shopErr(ErrShopBusy, "another shop order is still being paid: wait a moment")
		}
	}
	q, err := s.quote(st.Tabs(), r)
	if err != nil {
		return nil, err
	}
	if r.Price > 0 && r.Price != q.price {
		return nil, shopErr(ErrShopPrice, "the price is %s gold now, not %s: look again", bulkid.Thousands(q.price), bulkid.Thousands(r.Price))
	}
	if _, err := s.afford(ctx, q.price); err != nil {
		return nil, err
	}
	if c := s.confirmAt(); c > 0 && q.price >= c && !r.Confirm {
		return nil, shopErr(ErrShopConfirm, "this pays %s gold from your stash: confirm it", bulkid.Thousands(q.price))
	}
	o := ShopOrder{Key: r.Key, PayID: "vs-" + r.Key, Buy: q.buy, Tab: q.tab, Kind: q.kind, Tier: q.tier, Price: q.price,
		State: ShopQueued, At: s.now().Unix()}
	if err := s.put(o); err != nil {
		return nil, shopErr(ErrShopPay, "the order could not be saved (%v): nothing was paid", err)
	}
	s.log("order %s queued: %s for %d gold", o.PayID, o.what(), o.Price)
	if s.crashed("journaled") {
		return &o, ErrShopPending
	}
	out := s.settle(ctx, st, o)
	return out, out.err()
}

func (s *Shop) confirmAt() int {
	if s.Confirm == nil {
		return 0
	}
	return s.Confirm()
}

func (s *Shop) crashed(step string) bool { return s.crash != nil && s.crash(step) }

func (o *ShopOrder) what() string {
	switch o.Buy {
	case BuyTab:
		return "plain tab " + o.Tab
	case BuyAffinity:
		return fmt.Sprintf("affinity tier %d on %s", o.Tier, o.Tab)
	case BuyCurrency:
		return o.Tab + " tab"
	case BuyCap:
		return fmt.Sprintf("cap tier %d on %s", o.Tier, o.Tab)
	}
	return o.Buy
}

// sameAsk reports whether r asks for what the journaled order prev bought (a repeat of the same press).
func sameAsk(prev *ShopOrder, r ShopRequest) bool {
	switch {
	case prev.Buy != r.Buy:
		return false
	case r.Buy == BuyCurrency:
		return prev.Tab == r.Currency
	case r.Buy == BuyAffinity || r.Buy == BuyCap:
		return prev.Tab == r.Tab
	}
	return true
}

// err is the typed error of an order as it stands: nil when done.
func (o *ShopOrder) err() error {
	switch o.State {
	case ShopDone:
		return nil
	case ShopFailed:
		return &ShopError{Code: o.Code, Text: o.Note}
	}
	return &ShopError{Code: ErrShopPending.Code, Text: "the payment is not confirmed yet; it is settled again with the same order"}
}

// applied reports whether the order's target is in the store already (the `tab` line was written before a crash).
func applied(tabs []vault.Tab, o *ShopOrder) bool {
	t, ok := tabByID(tabs, o.Tab)
	switch {
	case !ok:
		return false
	case o.Buy == BuyAffinity:
		return t.AffTier >= o.Tier
	case o.Buy == BuyCap:
		return max(t.CapTier, 1) >= o.Tier
	}
	return true
}

// settle moves an order on from where the journal says it stands. Callers hold mu.
func (s *Shop) settle(ctx context.Context, st *vault.Store, o ShopOrder) *ShopOrder {
	end := func(state string, code *ShopError, note string) *ShopOrder {
		o.State, o.Note, o.Ended = state, note, s.now().Unix()
		if code != nil {
			o.Code = code.Code
		}
		if err := s.put(o); err != nil {
			s.log("order %s: the journal could not be written (%v); it is settled again at the next step", o.PayID, err)
		}
		s.log("order %s %s: %s %s", o.PayID, state, o.what(), note)
		return &o
	}
	if o.State == ShopQueued {
		if applied(st.Tabs(), &o) { // only this order writes its target, so it was paid before the crash
			o.State = ShopPaid
		} else if o.Price == 0 {
			o.State = ShopPaid
		} else {
			if s.Measured != nil && s.Measured() { // left open: the fork may have paid before the run started
				s.log("order %s waits: a measured run never pays", o.PayID)
				return &o
			}
			pr, err := s.Payer.PayGold(ctx, o.Price, o.PayID)
			switch {
			case err == nil:
				if s.crashed("paid-unjournaled") {
					return &o
				}
				o.State = ShopPaid
				if !pr.Already {
					o.StashAfter = pr.StashAfter
				}
				if err := s.put(o); err != nil {
					s.log("order %s: paid, the journal could not be written (%v)", o.PayID, err)
				}
				s.log("order %s paid %d gold from the stash", o.PayID, o.Price)
			case errors.Is(err, d2dctl.ErrPayShort):
				return end(ShopFailed, ErrShopBroke, "short of gold: the stash holds less than the price")
			case errors.Is(err, d2dctl.ErrPayMeasured):
				return end(ShopFailed, ErrShopMeasured, "the vault shop never pays in a measured run")
			case errors.Is(err, d2dctl.ErrPayOff):
				s.log("order %s: the game build was started without --vault-pay", o.PayID)
				return end(ShopFailed, ErrShopPayOff, "this game build cannot take the gold: restart the game with the latest launcher")
			case errors.Is(err, d2dctl.ErrPayAmount):
				return end(ShopFailed, ErrShopPay, "the gold was refused: "+err.Error())
			default: // unanswered: the fork may have paid; the same order id settles it without paying twice
				s.log("order %s: payment unanswered, repeats with the same order id: %v", o.PayID, err)
				return &o
			}
		}
		if s.crashed("paid") {
			return &o
		}
	}
	if o.State != ShopPaid {
		return &o
	}
	tabs := st.Tabs()
	if !applied(tabs, &o) {
		if err := st.SetTab(s.target(tabs, &o), o.Reason()); err != nil {
			s.log("order %s: paid, the tab could not be written yet (%v); it is tried again at the next step", o.PayID, err)
			return &o
		}
	}
	if s.crashed("applied") {
		return &o
	}
	return end(ShopDone, nil, "")
}

// target is the tab line an order writes: a new tab, or the tab it upgrades with the new tier.
func (s *Shop) target(tabs []vault.Tab, o *ShopOrder) vault.Tab {
	switch o.Buy {
	case BuyTab:
		return vault.Tab{ID: o.Tab, Kind: vault.KindPlain, Cols: s.cfg.Grid.Cols, Rows: s.cfg.Grid.Rows}
	case BuyCurrency:
		return vault.Tab{ID: o.Tab, Kind: o.Kind, CapTier: 1}
	}
	t, _ := tabByID(tabs, o.Tab)
	if o.Buy == BuyAffinity {
		t.AffTier = o.Tier
	} else {
		t.CapTier = o.Tier
	}
	return t
}

// Resume finishes an order a restart or a lost reply left open (the bot step and the API call it). It pays nothing new.
func (s *Shop) Resume(ctx context.Context) *ShopOrder {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.store()
	if st == nil || s.Payer == nil {
		return nil
	}
	a, err := s.activeOrder()
	if err != nil || a == nil {
		return nil
	}
	return s.settle(ctx, st, *a)
}

// Pending is true while an order is open.
func (s *Shop) Pending() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, _ := s.activeOrder()
	return a != nil
}

// ---- the view ----

// ShopOffer is one line of the shop sheet: what the next press buys, its price and whether the stash can pay it now.
type ShopOffer struct {
	Buy        string `json:"buy"`
	Tab        string `json:"tab,omitempty"`
	Currency   string `json:"currency,omitempty"`
	Tier       int    `json:"tier,omitempty"`
	Price      int    `json:"price,omitempty"`
	StashAfter int    `json:"stashAfter,omitempty"`
	OK         bool   `json:"ok"`
	Code       string `json:"code,omitempty"`
	Why        string `json:"why,omitempty"`
}

// ShopView is the shop as the page reads it. Locked carries nothing else: before the reveal no price is shown.
type ShopView struct {
	Locked  bool        `json:"locked"`
	Code    string      `json:"code,omitempty"` // why the shop sells nothing now (tabs_off, measured, noshop)
	Why     string      `json:"why,omitempty"`
	Stash   int         `json:"stash,omitempty"`
	Confirm int         `json:"confirm,omitempty"`
	Offers  []ShopOffer `json:"offers,omitempty"`
	Order   *ShopOrder  `json:"order,omitempty"` // the open order, else the last one
}

// View lists the offers. It reads the stash once.
func (s *Shop) View(ctx context.Context) ShopView {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.gate()
	if err != nil {
		var se *ShopError
		errors.As(err, &se)
		if se.Code == ErrShopLocked.Code {
			return ShopView{Locked: true}
		}
		return ShopView{Code: se.Code, Why: se.Text}
	}
	v := ShopView{Confirm: s.confirmAt()}
	if j, err := s.journal(); err == nil && len(j.Orders) > 0 {
		o := j.Orders[len(j.Orders)-1]
		if a, _ := s.activeOrder(); a != nil {
			o = *a
		}
		v.Order = &o
	}
	tabs := st.Tabs()
	reqs := []ShopRequest{{Buy: BuyTab}}
	for _, t := range tabs {
		switch {
		case t.Kind == vault.KindPlain:
			reqs = append(reqs, ShopRequest{Buy: BuyAffinity, Tab: t.ID})
		case !t.Grid():
			reqs = append(reqs, ShopRequest{Buy: BuyCap, Tab: t.ID})
		}
	}
	for _, d := range s.cfg.Currency {
		if _, owned := tabByID(tabs, d.ID); !owned {
			reqs = append(reqs, ShopRequest{Buy: BuyCurrency, Currency: d.ID})
		}
	}
	stash, serr := s.Payer.Stash(ctx)
	if serr == nil {
		v.Stash = stash
	}
	for _, r := range reqs {
		of := ShopOffer{Buy: r.Buy, Tab: r.Tab, Currency: r.Currency}
		q, err := s.quote(tabs, r)
		if err == nil {
			of.Tier, of.Price, of.StashAfter = q.tier, q.price, stash-q.price
			_, err = s.afford(ctx, q.price)
		}
		if err != nil {
			var se *ShopError
			errors.As(err, &se)
			of.Code, of.Why, of.StashAfter = se.Code, se.Text, 0
		}
		of.OK = err == nil
		v.Offers = append(v.Offers, of)
	}
	return v
}
