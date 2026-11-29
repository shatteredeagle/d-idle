package vaultkeep

// Twin safety (card twinsafe; docs/design/vault-tabs-2026-11-28.md section 7, invariant P1 of
// docs/design/loot-vault-player-agency-2026-11-28.md section 3.4). Every backpack item that is the player's carries a
// player mark; an unmarked backpack item is the bot's own (a twin when its bytes equal a record's). The recoveries of Keep,
// Equip, Sell and Carry count item bytes on the hero, so they leave the bot's items out before they count: a bot-held twin
// never reads as "already created". Where a recovery still cannot tell, it resolves toward the player having the item.
//
// Left unfiltered on purpose, because a twin there errs toward the player already: the merc journal (a twin reads as "the
// copy is still in the pack", the record stays), the Reveal resume (it may identify or remove the bot's twin, never the
// player's item) and the direct Equip's unanswered swap (a twin leaves the order open).

import (
	"context"
	"fmt"
	"strings"

	"d2lod-bot/internal/d2dctl"
)

// split parts a whole-hero listing into the player's items and the bot's own (BotOwned). nil BotOwned: all are the player's.
func (k *Keeper) split(have []d2dctl.VaultRecord) (mine, bot []d2dctl.VaultRecord) {
	if k.BotOwned == nil {
		return have, nil
	}
	for _, h := range have {
		if k.BotOwned(h.UnitID) {
			bot = append(bot, h)
		} else {
			mine = append(mine, h)
		}
	}
	return mine, bot
}

// heroItems is ItemFull(-1) without the bot's own items.
func (k *Keeper) heroItems(ctx context.Context) ([]d2dctl.VaultRecord, error) {
	have, err := k.API.ItemFull(ctx, -1)
	if err != nil {
		return nil, err
	}
	mine, _ := k.split(have)
	return mine, nil
}

// markPack puts the keep mark on a unit created into the backpack for the player (P1). nil Hand: no marks on this bot.
func (k *Keeper) markPack(unit int) {
	if k.Hand != nil && unit > 0 {
		k.Hand.Protect(uint32(unit))
	}
}

// newestNorm is the highest unit id among items with the bytes, 0 when none.
func newestNorm(have []d2dctl.VaultRecord, hexNorm string) int {
	top := 0
	for _, h := range have {
		if strings.EqualFold(h.Norm, hexNorm) {
			top = max(top, h.UnitID)
		}
	}
	return top
}

// consume takes one item with the bytes out of the listing (the newest), so the next record of the same content is judged
// against the units that are left: identical units are completed only as far as the count explains.
func consume(have []d2dctl.VaultRecord, hexNorm string) []d2dctl.VaultRecord {
	u := newestNorm(have, hexNorm)
	for i, h := range have {
		if h.UnitID == u && strings.EqualFold(h.Norm, hexNorm) {
			return append(have[:i:i], have[i+1:]...)
		}
	}
	return have
}

// twinLine is the evidence line of a recovery that set the bot's twins aside, "" when there were none.
func twinLine(flow, id string, bot []d2dctl.VaultRecord, hexNorm string) string {
	if n := countNorm(bot, hexNorm); n > 0 {
		return fmt.Sprintf("twinsafe: set aside %d unmarked backpack twin(s) judging %s %s", n, flow, id)
	}
	return ""
}
