package main

import (
	"sync/atomic"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/unlock"
	"d2lod-bot/internal/watch"
)

// Vault tabs wiring (card tabwire; docs/design/vault-tabs-2026-11-28.md): the recorder's seen events reach the unlock
// ladder of the watch screen (the reveal trigger vault_nowhere), and the appetite band gets its read-only route. The
// recorder itself is wired in vaultwire.go; the store reads data/vault/tabs.json through vaultpage.go.

// vaultSeenSink is the ladder's Seen once the watch screen exists; before that (or without -watch) a seen event is
// dropped, and the next process sends it again at its first drop with nowhere to go.
var vaultSeenSink atomic.Pointer[func(string)]

func vaultSeen(what string) {
	if f := vaultSeenSink.Load(); f != nil {
		(*f)(what)
	}
}

// vaultMissSink is the ladder's SeenMiss (the seen event with the drop behind it, card revealanim); without it the
// plain seen event goes out.
var vaultMissSink atomic.Pointer[func(string, unlock.Miss)]

func vaultSeenMiss(what string, m loot.SeenMiss) {
	if f := vaultMissSink.Load(); f != nil {
		(*f)(what, unlock.Miss{Name: m.Name, Quality: m.Quality, W: m.W, H: m.H, HasPos: m.HasPos, X: m.X, Y: m.Y, HeroX: m.HeroX, HeroY: m.HeroY})
		return
	}
	vaultSeen(what)
}

// appetiteBand is the process's band. Nothing updates it yet (the Porter cards feed it at town visits), so it shows the
// state a new hero starts in.
var appetiteBand = func() *appetite.Band {
	b, err := appetite.New(appetite.Default())
	if err != nil {
		return nil
	}
	return b
}()

// bindVaultTabs hangs the seen sink and the appetite route on the watch screen.
func bindVaultTabs(f *watch.Fun) {
	if f == nil {
		return
	}
	if f.Unlocks != nil {
		seen := f.Unlocks.Seen
		vaultSeenSink.Store(&seen)
		miss := f.Unlocks.SeenMiss
		vaultMissSink.Store(&miss)
		if eng := f.Unlocks.Engine; eng != nil {
			open := func() bool { return eng.Allowed(VaultShopUnlockID) }
			vaultShopRevealed.Store(&open)
			recipes := eng.Allowed
			recipesOpen.Store(&recipes)
		}
	}
	f.VaultShop = vaultShopAPI       // the shop answers locked or off by itself (Shop.View); no hero yet: "not available"
	f.VaultRecipes = vaultRecipesAPI // the cube's recipe book (card vaultrecipes); no hero yet: "not available"
	f.VaultCube = vaultCubeAPI       // the desk answers off or nocube by itself (Desk.View); no hero yet: "not available"
	if appetiteBand != nil {
		f.BindAppetite(appetiteBand)
	}
}
