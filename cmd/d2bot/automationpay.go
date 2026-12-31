package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/bulkid"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/savingspot"
)

// The payer of the buy rows (ADR 0046 item 2, docs/automation-unlocks.md "Buying a buy row"): gold comes out of the hero's
// savings pot (docs/savings-pot.md) and out of the stash through the ADR 0029 path (d2dctl.Pay, once per order id, never the
// purse, never in a measured run), after the bot's own reserve (one upkeep round plus its reserve line); Ether comes out of
// the account wallet. The route and the Buy button call automation.Gate.Buy with this payer (cards of lane-api and lane-ui).

// activeBuyPayer is the hero's payer once wired; nil before (a buy then answers "not available").
var activeBuyPayer atomic.Pointer[buyPayer]

// buyReason starts the fork's ledger reason of an automation purchase; the order id follows it.
const buyReason = "automation buy "

// etherSpender is the account wallet as a buy needs it (internal/ether Wallet.Pay).
type etherSpender interface{ Spend(key string, n int) error }

// buyPayer implements automation.Payer. Every field is a seam so the rules are tested without a game.
type buyPayer struct {
	Pot      *savingspot.Pot
	Stash    func(ctx context.Context) (int, error)
	PayStash func(ctx context.Context, amount int, order string) (d2dctl.PayResult, error)
	Upkeep   func(ctx context.Context) (appetite.Costs, int, error)
	Ether    func() etherSpender
	Measured func() bool
}

var _ automation.Payer = (*buyPayer)(nil)

// PayGold buys with the hero's saved gold. It refuses, with nothing paid, when the pot holds less than the price, when the
// stash does not cover it, or when paying would take the stash under the bot's own reserve. The pot line and the stash payment
// share the order id, so a crash between them is mended by the retry (the pot's key and the fork's order both book once).
func (b *buyPayer) PayGold(ctx context.Context, amount int, order string) error {
	switch {
	case b.Measured != nil && b.Measured():
		return errors.New("Automations are never bought in a measured run.")
	case b.Pot == nil || b.Stash == nil || b.PayStash == nil:
		return errors.New("This bot cannot pay from the stash yet.")
	}
	if !b.Pot.Has(order) {
		saved, err := b.Pot.Balance()
		if err != nil {
			return err
		}
		if saved < amount {
			return fmt.Errorf("Not saved up yet: %s of %s gold put aside.", bulkid.Thousands(saved), bulkid.Thousands(amount))
		}
		stash, err := b.Stash(ctx)
		if err != nil {
			return fmt.Errorf("The stash gold could not be read: %v", err)
		}
		if amount > stash {
			return fmt.Errorf("The stash holds %s gold, the price is %s.", bulkid.Thousands(stash), bulkid.Thousands(amount))
		}
		if b.Upkeep == nil {
			return errors.New("The bot's own upkeep cost is not known, so nothing is bought.")
		}
		round, reserve, err := b.Upkeep(ctx)
		if err != nil {
			return fmt.Errorf("The bot's own upkeep cost could not be read (%v), so nothing is bought.", err)
		}
		if spare := appetite.Wealth(stash, round, reserve); amount > spare {
			return fmt.Errorf("The stash keeps %s gold for the bot's potions, repairs and merc revive; %s is free and the price is %s.",
				bulkid.Thousands(stash-max(spare, 0)), bulkid.Thousands(max(spare, 0)), bulkid.Thousands(amount))
		}
	}
	if _, err := b.PayStash(ctx, amount, order); err != nil {
		return fmt.Errorf("The payment failed: %v", err)
	}
	return b.Pot.Spend(order, amount, "automation buy", time.Now())
}

var errNoEtherWallet = errors.New("There is no Ether wallet (the vault is off).")

// SpendEther pays from the account wallet; the wallet books the key once.
func (b *buyPayer) SpendEther(key string, amount int) error {
	if b.Measured != nil && b.Measured() {
		return errors.New("Automations are never bought in a measured run.")
	}
	if b.Ether == nil {
		return errNoEtherWallet
	}
	w := b.Ether()
	if w == nil {
		return errNoEtherWallet
	}
	return w.Spend(key, amount)
}

// stashPay is the shop's stash-gold path with the automation ledger reason; errNoStashPath until wireVaultKeep ran.
func stashPay() (shopPayer, error) {
	s := activeShop.Load()
	if s == nil {
		return shopPayer{}, errNoStashPath
	}
	sp, ok := s.Payer.(shopPayer)
	if !ok {
		return shopPayer{}, errNoStashPath
	}
	p, ok := sp.pay.(*d2dctl.Pay)
	if !ok {
		return shopPayer{}, errNoStashPath
	}
	bp := *p
	bp.ReasonPrefix = buyReason
	return shopPayer{stash: sp.stash, pay: &bp}, nil
}

// goldReading is the total gold the hero holds (purse plus stash) in the snapshot, ok false without one.
func goldReading(s *d2.Snapshot) (int, bool) {
	if s == nil || s.Player == nil {
		return 0, false
	}
	return s.Player.Gold + s.Player.StashGold, true
}

// startSavings feeds the pot: every `every` it reads the hero's total gold and sets a share of the income aside (card
// savingspot). It stops with ctx; a measured run never gets here (no gate).
func startSavings(ctx context.Context, f *savingspot.Feed, snap func() *d2.Snapshot, every time.Duration, log *slog.Logger) {
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-t.C:
				if g, ok := goldReading(snap()); ok {
					if n, err := f.Observe(g, now); err != nil && log != nil {
						log.Warn("savings pot", "err", err)
					} else if n > 0 && log != nil {
						log.Debug("savings pot", "set aside", n)
					}
				}
			}
		}
	}()
}

// wireBuyPayer builds the hero's pot, feed and payer next to its state dir. It does nothing without a gate (a measured run and
// the lab build none, so they never save or pay).
func wireBuyPayer(ctx context.Context, gate *automation.Gate, ref *runnerRef, stateDir, currencyDir string, log *slog.Logger) {
	if gate == nil || ref == nil || stateDir == "" {
		return
	}
	rate, err := savingspot.RatePct()
	if err != nil {
		log.Warn("savings pot off: " + err.Error())
		return
	}
	pot := &savingspot.Pot{Path: filepath.Join(stateDir, savingspot.FileName)}
	snap := func() *d2.Snapshot {
		if r := ref.p.Load(); r != nil {
			return r.LastSnapshot()
		}
		return nil
	}
	upkeep := func(ctx context.Context) (appetite.Costs, int, error) {
		s := activeShop.Load()
		if s == nil || s.Upkeep == nil {
			return appetite.Costs{}, 0, errNoStashPath
		}
		return s.Upkeep(ctx)
	}
	feed := &savingspot.Feed{Pot: pot, RatePct: rate, Reserve: func() int {
		round, reserve, err := upkeep(context.Background())
		if err != nil {
			return 1 << 30 // the upkeep is unknown: nothing is free, so nothing is saved
		}
		return round.Total() + max(reserve, 0)
	}}
	startSavings(ctx, feed, snap, 30*time.Second, log)
	activeBuyPayer.Store(&buyPayer{
		Pot: pot,
		Stash: func(ctx context.Context) (int, error) {
			p, err := stashPay()
			if err != nil {
				return 0, err
			}
			return p.Stash(ctx)
		},
		PayStash: func(ctx context.Context, n int, order string) (d2dctl.PayResult, error) {
			p, err := stashPay()
			if err != nil {
				return d2dctl.PayResult{}, err
			}
			return p.PayGold(ctx, n, order)
		},
		Upkeep: upkeep,
		Ether: func() etherSpender {
			if h := etherFor(currencyDir, "", nil, nil); h != nil {
				if w := h.Wallet(); w != nil {
					return w.Pay()
				}
			}
			return nil
		},
		Measured: func() bool { return os.Getenv("D2BOT_RUN") != "" },
	})
}
