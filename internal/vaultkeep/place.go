package vaultkeep

import (
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaulttabs"
)

// roomTabs is vaultRoom's answer with loot.vaultTabs on: the shelf takes what no tab can (design 5.2).
const roomTabs = 1 << 20

// addPlayer records an item that enters by the player's own action (the displaced piece of an Equip, a stowed charm, an
// item sent back). With loot.vaultTabs on it runs the player chain (claimers, main, plain tabs, any grid tab with room,
// then the shelf): never filtered, never refused for want of room. Off: Store.Add, as before.
func (k *Keeper) addPlayer(st *vault.Store, it vault.Item) (*vault.Rec, error) {
	var size vaulttabs.Sizer
	if k.Footprint != nil {
		size = k.Footprint
	}
	rec, _, err := vaulttabs.AddPlayer(k.Placer, size, st, it)
	return rec, err
}
