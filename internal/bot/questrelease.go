package bot

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
)

// releaseWake fills the hero facts the quest board's park release wakes on (internal/questboard/release.go): after its
// timed retries a released chunk waits for a level, a change of the worn gear or of the gold.
func releaseWake(snap *d2.Snapshot) (gold int, kit string) {
	if snap == nil || snap.Player == nil {
		return 0, ""
	}
	gold = snap.Player.Gold + snap.Player.StashGold
	if snap.Inventory == nil {
		return gold, ""
	}
	var ids []string
	for _, u := range snap.Inventory.Container(d2.ContEquipment) {
		if u.Item != nil {
			ids = append(ids, fmt.Sprintf("%d:%d", u.Item.Body, u.ID))
		}
	}
	sort.Strings(ids)
	return gold, strings.Join(ids, ",")
}
