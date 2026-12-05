# vaultverbs: `item full` answers a `#-1` unit on the rebase-20261130 d2d line (card vaultverbs, 2026-12-05)

Tags: V verified by a command or run, S read from source, U unverified.

## Question
On the lab line `rebase-20261130` the verb `item full` (all carried items) answered a record line starting `#-1`, and `d2dctl.ParseVaultLine` refused it (`#` must be followed by a digit), so every vault scenario was BLOCKED at seeding (6 of 6 in docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md section 3). Which side is wrong?

## What the fork does (S)
`item full` prints one line per entry of the hero's item list (`item_full` in the fork's vault verbs header, answered from `session.world.actor->character.items`), using the item's own `id`. An item the list holds without a unit id carries `id = -1` (the direct-equip and cube code use -1 as "no unit" and erase such entries; belt potions and items loaded from the save are the candidates, U which). The line is a normal record (raw, norm, view fields); only the id is the sentinel. Nothing in the fork can address such an item (`item vault <id>`, `item full <id>`).

## Decision (lowest risk, no fork change)
The bot reads it. The fork stays as it is (nothing to push, no commit on the private remote). `d2dctl.ParseVaultLine` now accepts exactly `#-1` as the first field and sets `VaultRecord.NoUnit` (typed reading, UnitID -1, every other field parsed). `parseVaultLines` (the reader behind `GroundFull`, `ItemFull`, `ItemVault`, `GroundTake`) drops NoUnit records: a record with no unit id cannot be taken, vaulted or matched, so no caller can use it. Callers that need the raw reading call `ParseVaultLine` themselves. `#-2`, `#-1x` and a bare `#-1` are still refused.

Tests (first red, then green): `TestParseVaultLineNoUnit`, `TestParseVaultLinesSkipsNoUnit` in internal/d2dctl/vault_verbs_test.go; `go test -p 1 ./internal/d2dctl ./internal/vaultkeep ./internal/d2dloot` green.

## Live (V)
Mac lab (engine commit d7e6d7769 of this line, the one that answered `#-1`), hero seeding through `item create`, `item full`, `item vault` with the fix: `vault.tabs-place` Paladin 11 GREEN (the first run of that row that got past seeding on this line). See docs/probes/vault-tabs-graduation-runs-2026-12-05.md for the run table.

## Which items (V)
A Mac lab run without the fix (2026-12-05, same engine) stopped at seeding with the line itself: `#-1 raw=4a4d1000... norm=4a4d1000... code=ssd q=2 ilvl=1 uid=2578635595 id'd=1 eth=0 sock=0 def=-1 dur=24/24 qty=-1 ... inv_tint=2 inv_colour=-1 inv_pic=-1`, a Short Sword at quality normal and item level 1: the hero's own starting weapon (a Paladin start, loaded from the save, never given a unit id), not an item the seeding gave. So the `#-1` entries are the starter gear a hero carries from its saved file.

## Not done
A fork-side fix (give every loaded item a real id, or skip id -1 in `item_full`) stays an option if a later reader needs those items; the bot has no use for them.
