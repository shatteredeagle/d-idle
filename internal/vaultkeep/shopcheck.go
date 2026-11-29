package vaultkeep

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ShopFile is the tab shop's journal next to the vault log (shop.go).
const ShopFile = "shop.json"

// FindOrphanShop is an open tab shop order: queued (the payment may or may not have reached the fork) or paid without its
// `tab` line yet. The bot's vault step (Shop.Resume) finishes it with the same order id, so it never pays twice.
const FindOrphanShop = "orphan-shop-order"

// CheckShop reads the shop journal in dir (read only). No journal is clean; an unreadable one is a finding, because the
// shop itself refuses to buy over it.
func CheckShop(dir string) []Finding {
	b, err := os.ReadFile(filepath.Join(dir, ShopFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	var j shopJournal
	if err == nil {
		err = json.Unmarshal(b, &j)
	}
	if err != nil {
		return []Finding{{Kind: FindOrphanShop, Text: fmt.Sprintf("the shop journal %s is unreadable (%v): the shop buys nothing until it is fixed", ShopFile, err)}}
	}
	var out []Finding
	for _, o := range j.Orders {
		switch o.State {
		case ShopQueued:
			out = append(out, Finding{Kind: FindOrphanShop, ID: o.PayID, Text: fmt.Sprintf(
				"shop order %s (%s, %d gold) is queued: the payment may have reached the fork; the next vault step settles it with the same order id", o.PayID, o.what(), o.Price)})
		case ShopPaid:
			out = append(out, Finding{Kind: FindOrphanShop, ID: o.PayID, Text: fmt.Sprintf(
				"shop order %s (%s) paid %d gold and has no tab line yet: the next vault step writes it", o.PayID, o.what(), o.Price)})
		}
	}
	return out
}
