# Earned Paladin: defence 40 to 5 between clvl 13 and 17 (2026-12-06)

> status: current. Card `brokengear` (TASK-4300). Evidence: Proving Ground job 20261206-183352-61d8d-c306c6 (level.fresh-andariel-a, Paladin, seed 2601, M4, d2d lab line d7e6d776), bot log `zone entry` (def), `worn at zone entry` (body:id/class), `character died`, `corpse decision`, `poverty rebuy`, `gear equip`, `chores done`.

Tags: V = read in that log or proven by an offline test named here; I = inferred from the numbers; U = unverified.

## Timeline (V, log lines; worn = body location:unit id/item class, armor.txt classes 306 Cap, 307 Skull Cap, 313 Quilted, 314 Leather, 315 Hard Leather, 316 Studded, 328 Buckler, 329 Small Shield, 335 Heavy Gloves, 339 Boots, 344 Sash)

| time | clvl | def | worn (armor) | what |
|---|---|---|---|---|
| 18:45:03 | 10 | 58 | 307 315 329 344 339 335 | full bought set (Skull Cap, Hard Leather, Small Shield, Heavy Gloves) |
| 18:53:04 | 12 | 40 | same pieces | no change of items, defence already falling |
| 18:54:50 | 13 | 5 | naked | first Monastery Gate death (Dark Stalker), corpse retrieved |
| 19:00:48 | 14 | 40 | 307 315 329 344 339 335 | corpse gear back |
| 19:15:42 | 16 | 38 | 307 316 329 344 339 335 | Studded worn |
| 19:17:15 | 16 | 14 | same items (new ids after a chicken) | -24 in one Monastery Gate fight, no item changed |
| 19:19:14 | 16 | 26 | 307 313 329 344 339 335 | rebuy (Axe, Quilted) + corpse pieces; Studded stays in the pack (`leveler: equip failed ... no free space in target`) |
| 19:32:59 | 17 | 5 | 307 313 329 344 339 335 (all seven slots worn) | a full worn set adds nothing |
| 19:54:00 to 19:57:48 | 18 | 5 | full set | same |

Twelve deaths, eleven in Monastery Gate (area 26). `chores done` skipped `repair (not needed)` on every one of the 76 visits that listed it; no `repair` chore ran in the whole run (V).

## Cause
1. Durability ran out and nothing repaired it (I, strong). Defence 5 is the Paladin's dexterity share alone (naked reads 5, V); a set of seven worn armor pieces reading 5 means every piece adds 0, which in game.exe is a broken item (durability 0). The drops come inside fights with no item change (19:15:42 to 19:17:15), as items break one by one. The run is not a named run (d2scenario sets no `D2BOT_RUN`), so the town has the player's repair gate, default mode `manual` (user decision 2026-11-09, docs/repair.md): only "Repair now" repairs, and nobody presses it in a Proving Ground run (V, `cmd/d2bot/repairwire.go`, `internal/repair/modes.json`). U: the log has no durability reading; the journal holds hashes only.
2. The leveler rated a broken piece at its full base, so a whole spare in the pack or a cheap vendor piece never replaced it, and the corpse pickup (`corpse: found in town at start`) put the same broken pieces back on (V code, `internal/leveler/equip.go` gearState).
3. Secondary: after a death the rebuy and the corpse fill slots twice and the swap back to the better piece failed on a full pack (`leveler: equip failed ... cursor not empty: hand: no free space in target`, 19:12 to 19:19, V). Not fixed here.
4. Not a cause: the rebuy (TASK-3900) buys weapon and body armor (`town.rebuyGearTier` 1) and only the weapon below clvl 15 (`resource.earlyGearMax` 15, early-gear policy); the other pieces came back from the corpse. Potions: Akara sells Minor Healing only (docs/research/akara-potion-stock-2026-12-03.md); carrying Minors at clvl 16 to 18 in Act 1 is the real shop, not a reader bug.

## Fix (this card)
The leveler rates a worn item at durability 0 as 0 and drops broken pack items from its candidates (`Leveler.broken`, stats 72/73; a pinned slot stays the player's). Equip then wears any whole spare, and the gear shop (PlanBuys over the same worn map) buys the cheapest piece that beats nothing. Class-free; V `TestBrokenWornArmorIsReplaced`, `TestBrokenPackItemNotWorn` (Paladin and Sorceress). It does not repair, so the manual repair decision stands.

## Open (for the coordinator / user)
- Whether an unattended earned run should repair: the "Repair now" press is the player's; a Proving Ground earned run has no player. Options: the scenario tap presses Repair now when a slot is under the warn percent, or earned runs start with the `repair_break` unlock. Not decided here.
- The gear shop runs once per clvl (or when gold doubles, `internal/bot/leveling.go`); a piece that breaks mid-level waits for the next level unless a pack spare exists.
- The full-pack swap failure of item 3.
