package main

import (
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/watch"
)

// The Vault Tidy (card vaulttab): one planner (internal/vaulttabs.PlanTidy) for the page's previewed Tidy order and the
// automatic town-visit tidy. tabs.json is the only source of the tab chain, the game's item table of the sizes.

// wireTidy gives the keeper the automatic tidy and the player chain's placer: the knob loot.vaultTidyAuto is laid only by the earned automation
// auto_vault_tidy (data/unlocks/automations.json), so a locked hero never reaches it.
func wireTidy(k *vaultkeep.Keeper, e *env.Env) {
	k.TidyAuto = func() bool { return e.Tune.Loot.VaultTidyAuto != 0 }
	if c, err := loot.VaultTabsConfig(); err == nil && e.Data != nil {
		k.TidyPlacer, k.TidySize = vaultplace.New(c), vault.DataFootprint(e.Data)
		// The player chain (card placerwire): the displaced piece of an Equip and a stowed charm land on a tab, not the shelf.
		k.Placer, k.Footprint = k.TidyPlacer, k.TidySize
	}
}

// NoteTidy puts the page's finished Tidy on the orders strip.
func (f actFace) NoteTidy(moved, left int, err error) {
	if k := f.k(); k != nil {
		k.NoteTidy(moved, left, err)
	}
}

// wireDeskTidy gives the page desk the placer and sizes: the Tidy order and the first-fit move onto a tab.
func wireDeskTidy(d *watch.VaultDesk, db *data.DB) {
	if c, err := loot.VaultTabsConfig(); err == nil && db != nil {
		d.Placer, d.Footprint = vaultplace.New(c), vault.DataFootprint(db)
	}
}
