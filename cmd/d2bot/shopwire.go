package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync/atomic"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/watch"
)

// The vault tab shop in the bot (card shopwire; the shop itself is card tabshop, internal/vaultkeep/shop.go). The hero's
// Shop is built next to the Keep queue (it pays through the same d2dctl.Pay, with the shop's ledger reason), its open order
// is finished at the bot's vault step, and GET/POST /api/vault/shop reach it through vaultShopAPI.

// VaultShopUnlockID is the ladder row that reveals the shop (data/unlocks/ladder.json, card revealoverlay).
const VaultShopUnlockID = "vaultshop"

// vaultShopAPI is the process's shop route; the hero's shop is bound once wireVaultKeep built it, until then the route
// answers "not available".
var vaultShopAPI = watch.NewVaultShopAPI()

// activeShop is the hero's shop (one hero per process); nil before wireVaultKeep.
var activeShop atomic.Pointer[vaultkeep.Shop]

// vaultShopRevealed is the ladder's test for VaultShopUnlockID once the watch screen exists; before that the shop is locked.
var vaultShopRevealed atomic.Pointer[func() bool]

func shopRevealed() bool {
	f := vaultShopRevealed.Load()
	return f != nil && (*f)()
}

// upkeeper is what the shop's reserve reads from the town (*town.Town).
type upkeeper interface {
	CycleCosts(s *d2.Snapshot) appetite.Costs
	BotReserve() int
}

// shopUpkeep is the bot's own reserve the shop protects (ADR 0029 amended 2026-11-28): one worst-case upkeep round at the
// hero's level plus the reserve line. No town or no snapshot is an error, and the shop then refuses rather than guesses.
func shopUpkeep(tw func() upkeeper, snap func() *d2.Snapshot) vaultkeep.Upkeep {
	return func(context.Context) (appetite.Costs, int, error) {
		t := tw()
		if t == nil {
			return appetite.Costs{}, 0, errors.New("the town is not wired yet")
		}
		s := snap()
		if s == nil || s.Player == nil || s.Inventory == nil {
			return appetite.Costs{}, 0, errors.New("no reading of the hero yet")
		}
		return t.CycleCosts(s), t.BotReserve(), nil
	}
}

// shopPay is the reveal's payer with the shop's ledger reason: one fork verb carries both costs and the ledger tells them
// apart. The reveal's payer is not changed.
func shopPay(p *d2dctl.Pay) *d2dctl.Pay {
	sp := *p
	sp.ReasonPrefix = d2dctl.ReasonShop
	return &sp
}

// newVaultShop builds the hero's shop over its vault (the knob loot.vaultTabs is the store's TabsOn).
func newVaultShop(e *env.Env, home *vaultHome, payer vaultkeep.ShopPayer, tw func() upkeeper, snap func() *d2.Snapshot,
	hero func() string, log *slog.Logger) (*vaultkeep.Shop, error) {
	s, err := vaultkeep.NewShop(nil)
	if err != nil {
		return nil, err
	}
	s.Store = func() *vault.Store { return home.Existing(hero()) }
	s.Payer = payer
	s.Upkeep = shopUpkeep(tw, snap)
	s.Revealed = shopRevealed
	s.Measured = measuredRun
	s.Confirm = func() int { return e.Tune.Loot.VaultRevealGoldConfirm }
	s.Journal = func() string {
		h := hero()
		if h == "" || vault.ValidHero(h) != nil {
			return ""
		}
		return filepath.Join(vault.HeroDir(home.root, h), vaultkeep.ShopFile)
	}
	if log != nil {
		s.Log = func(line string) { log.Info(line) }
	}
	return s, nil
}

// shopPayer is the shop's ShopPayer: a fresh stash read and the fork's paygold with the shop reason.
type shopPayer struct {
	stash func(context.Context) (int, error)
	pay   d2dctl.GoldPayer
}

func (p shopPayer) Stash(ctx context.Context) (int, error) { return p.stash(ctx) }

func (p shopPayer) PayGold(ctx context.Context, amount int, order string) (d2dctl.PayResult, error) {
	return p.pay.PayGold(ctx, amount, order)
}

// keepShop is bot.Deps.VaultKeep: the Keep queue, plus the shop's open order finished at the same step (a restart or a lost
// reply left it paid without its tab line, or unanswered) and the vault cube's open order (card cubewire). Resume pays
// nothing new and combines nothing new.
type keepShop struct {
	k    *vaultkeep.Keeper
	shop func() *vaultkeep.Shop
	cube func() *vaultcube.Desk
}

func (w keepShop) Pending() int {
	n := w.k.Pending()
	if s := w.shop(); s != nil && s.Pending() {
		n++
	}
	if d := w.cubeDesk(); d != nil && d.Pending() {
		n++
	}
	return n
}

func (w keepShop) cubeDesk() *vaultcube.Desk {
	if w.cube == nil {
		return nil
	}
	return w.cube()
}

func (w keepShop) Run(ctx context.Context) []string {
	var out []string
	if s := w.shop(); s != nil {
		if o := s.Resume(ctx); o != nil {
			out = append(out, fmt.Sprintf("vault shop: order %s resumed: %s", o.PayID, o.State))
		}
	}
	if d := w.cubeDesk(); d != nil {
		if o := d.Resume(ctx); o != nil {
			out = append(out, fmt.Sprintf("vault cube: order %s resumed: %s", o.ID, o.State))
		}
	}
	return append(out, w.k.Run(ctx)...)
}

func (w keepShop) TripWanted() bool { return w.k.TripWanted() }
