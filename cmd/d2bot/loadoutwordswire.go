package main

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/loadoutwords"
	"d2lod-bot/internal/watch"
)

// The loadout words in the bot (card wordsreveal; docs/loadout-words.md). The account's words live beside the profile's
// unlock file: every ladder event also reaches the current hero's word reveals (watch.Unlocks.Words), GET/POST
// /api/loadout/words reach the account through the loadout API, and the loadout PUT refuses a word the hero may not use.
// The payment is the vault shop's stash-gold path (d2dctl.Pay: ledgered first, idempotent by order id, never the purse,
// refused in a measured run) with the words' ledger reason; the shop's reserve rule protects the bot's own upkeep.

// activeWords is the account's words once the watch screen exists; nil before (every word is then locked).
var activeWords atomic.Pointer[loadoutwords.Account]

// wordUsable is the loadout PUT's lock check: the current hero revealed the word and the account owns it.
func wordUsable(word string) bool {
	a := activeWords.Load()
	return a != nil && a.Usable(word)
}

// bindLoadoutWords builds the account over the profile's state dir and binds it to the ladder and the loadout API.
// Without a state dir, a ladder or a loadout API nothing is bound and the words answer "off".
func bindLoadoutWords(f *watch.Fun, stateDir, profile string, hero func() string, log *slog.Logger) {
	if f == nil || f.Unlocks == nil || f.Loadout == nil || stateDir == "" {
		return
	}
	a, err := loadoutwords.New(nil, nil)
	if err != nil {
		if log != nil {
			log.Warn("loadout words: off: the word table does not load", "err", err)
		}
		return
	}
	a.Dir, a.Profile, a.Hero = stateDir, profile, hero
	a.Payer = wordsPayer{}
	a.Upkeep = wordsUpkeep
	a.Measured = measuredRun
	if log != nil {
		a.Log = func(line string) { log.Info(line) }
	}
	f.Unlocks.Words = a.Observe
	f.Loadout.BindWords(a)
	activeWords.Store(a)
}

// wordsPayer pays through the hero's vault shop payer (built by wireVaultKeep) with the words' ledger reason. Before the
// vault is wired there is nothing to pay with, and the account refuses (noshop).
type wordsPayer struct{}

var errNoStashPath = errors.New("the stash-gold path is not wired yet")

func (wordsPayer) payer() (shopPayer, error) {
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
	wp := *p
	wp.ReasonPrefix = loadoutwords.ReasonPrefix
	return shopPayer{stash: sp.stash, pay: &wp}, nil
}

func (w wordsPayer) Stash(ctx context.Context) (int, error) {
	p, err := w.payer()
	if err != nil {
		return 0, err
	}
	return p.Stash(ctx)
}

func (w wordsPayer) PayGold(ctx context.Context, amount int, order string) (d2dctl.PayResult, error) {
	p, err := w.payer()
	if err != nil {
		return d2dctl.PayResult{}, err
	}
	return p.PayGold(ctx, amount, order)
}

// wordsUpkeep is the vault shop's reserve rule (one upkeep round plus the bot's reserve line).
func wordsUpkeep(ctx context.Context) (appetite.Costs, int, error) {
	s := activeShop.Load()
	if s == nil || s.Upkeep == nil {
		return appetite.Costs{}, 0, errNoStashPath
	}
	return s.Upkeep(ctx)
}

// heroName is the hero in the game now, from the status poll ("" before one).
func heroName(status func() goals.Status) func() string {
	return func() string {
		if status == nil {
			return ""
		}
		return status().Character.Name
	}
}
