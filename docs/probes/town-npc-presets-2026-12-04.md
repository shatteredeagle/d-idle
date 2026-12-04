# Town NPC presets: what a fresh hero can know on arrival (card townnpcpreset)

> status: current. Tags: V = measured in a named run, S = source reading, U = unverified. Setup: one throwaway Sorceress on a lab d2d slot (headless, lockstep, no save, lab verbs), `debug goto <town>` is the ONLY setup verb (a position write, CHEATED position: mechanics only, no evidence about play). No rooms-up verb, no warp inside the town. Seed 11. Binary: the fork lab build `d2d.rebase-20261130-d7e6d776` (the lab binary of the worker host). Replies: `docs/probes/townnpc/run1-levelmonsters.txt` (raw), the JSON lines of acts 2 to 5 in `internal/town/testdata/townnpc/`. Run: `docs/probes/townnpc/run.sh LABEL 'verb;verb;...'`.

## Finding (V)
Every town NPC the table names is a `monster` preset in `debug levelmonsters` (`presets`, with id, name, cell x y, room and `up`), including those whose room is NOT up. On arrival only 9 rooms are up in every town (V: `rooms_up` length 9 in acts 2 to 5), `monsters` (made units) is empty. So the position of an NPC is in the reply the bot reads on every level fetch; `internal/d2dworld` (`mergeMonsterPresets`) discards every kind but `superunique`, so `town.presetPos` has nothing to return and `openNPC` fails with `ErrNoNPC` before the room is up (S: `internal/town/npc.go`).

Fix (this card, bot side): `town.NPCPresets(level, presets, sub)` keeps the monster presets whose id is a class of the act's town table (`Act.NPCClasses`, data in `internal/town/acts.go`) as NPC presets; the call site is in `internal/d2dworld/world.go` (navbot's file), patch `docs/probes/townnpc/d2dworld-npc-presets.patch` (V: `git apply --check`, builds and `go test ./internal/d2dworld` passes through `-overlay`). The walk to the preset, the room building and the interact were already in `openNPC` (walk to `approx`, re-read the unit table, retry).

## Table per act (V, run 1; `up` = the room was up on arrival, so the unit table could list the NPC)
### Act 3 (level 75): rooms_up 9, presets 21, made monsters 0

| NPC | class | `debug levelmonsters` monster preset (cells x y of the level) |
|---|---|---|
| Hratli | 253 | not a monster preset in this reply |
| Ormus | 255 | monster preset ormus at (23.7, 17.1), room up: NO |
| Alkor | 254 | monster preset alkor at (16.7, 1.7), room up: NO |
| Asheara | 252 | monster preset asheara at (6.7, 18.1), room up: NO |
| Deckard Cain | 245 | monster preset cain3 at (27.9, 12.7), room up: NO |
| Meshif | 264 | monster preset meshif2 at (22.3, 33.1), room up: NO |
### Act 2 (level 40): rooms_up 9, presets 34, made monsters 0

| NPC | class | `debug levelmonsters` monster preset (cells x y of the level) |
|---|---|---|
| Warriv | 175 | monster preset warriv2 at (29.3, 40.1), room up: NO |
| Atma | 176 | monster preset atma at (26.3, 8.9), room up: NO |
| Fara | 178 | monster preset fara at (23.1, 16.1), room up: yes |
| Drognan | 177 | monster preset drognan at (17.7, 5.3), room up: NO |
| Elzix | 199 | monster preset elzix at (6.1, 19.3), room up: NO |
| Greiz | 198 | monster preset greiz at (5.7, 9.7), room up: NO |
| Lysander | 202 | monster preset lysander at (22.7, 21.5), room up: yes |
| Meshif | 210 | monster preset meshif1 at (42.7, 15.7), room up: NO |
| Deckard Cain | 244 | monster preset cain2 at (26.1, 17.3), room up: yes |
| Jerhyn | 201 | not a monster preset in this reply |
### Act 5 (level 109): rooms_up 9, presets 12, made monsters 0

| NPC | class | `debug levelmonsters` monster preset (cells x y of the level) |
|---|---|---|
| Larzuk | 511 | not a monster preset in this reply |
| Malah | 513 | monster preset malah at (16.5, 6.1), room up: NO |
| Qual-Kehk | 515 | monster preset qual-kehk at (11.7, 16.3), room up: yes |
| Nihlathak | 514 | not a monster preset in this reply |
| Anya | 512 | not a monster preset in this reply |
| Deckard Cain | 520 | monster preset cain6 at (15.5, 17.3), room up: yes |
### Act 4 (level 103): rooms_up 9, presets 4, made monsters 0

| NPC | class | `debug levelmonsters` monster preset (cells x y of the level) |
|---|---|---|
| Tyrael | 367 | monster preset tyrael2 at (4.1, 4.1), room up: NO |
| Jamella | 405 | monster preset jamella at (16.7, 11.7), room up: yes |
| Halbu | 257 | monster preset halbu at (16.7, 4.7), room up: yes |
| Deckard Cain | 246 | monster preset cain4 at (4.3, 5.7), room up: NO |
| Deckard Cain | 146 | not a monster preset in this reply |
| Akara | 148 | not a monster preset in this reply |
| Charsi | 154 | not a monster preset in this reply |
| Gheed | 147 | not a monster preset in this reply |
| Kashya | 150 | not a monster preset in this reply |
| Warriv | 155 | not a monster preset in this reply |

### Act 1 (level 1), run 2 (V)
`debug levelmonsters` is EMPTY on arrival (`rooms_up []`, no presets, no object presets); the town is small and fully up, `debug presets` lists the NPCs by name: Warriv (11.3, 20.1), Kashya (15.7, 18.7), Akara (24.5, 14.3), Charsi (4.9, 16.5), Gheed (5.1, 28.7). Act 1 needs no fix (the units exist on arrival; S: the existing drills never needed a setup verb there).

## Where the other NPCs are (V, runs 1 and 2)
- Hratli (Act 3), Jerhyn and Kaelan (Act 2), Nihlathak (Act 5) are NOT monster presets: they are named rows of `debug presets` (id 0, the NPC name) and `dummy`/named object presets of `objpresets` (`built: true`, `npc` index), listed only for rooms that are up. They sat in the arrival rooms in every run, so they were already reachable; a room that is not up lists nobody (U for a different seed or start cell).
- Larzuk (511) and Anya (512), Act 5: in NO reply of run 1 or 2 (neither a monster preset nor a named row; 12 monster presets in the whole level). Their position cannot be read from the replies. U: the fork may name unbuilt `dummy` object presets (Hratli's sibling rows show the name only after the room is built). Until then Larzuk's repair in Harrogath parks with `ErrNoNPCPreset` unless the hero walks there (typed cause, `internal/town/npcpreset.go`).
- `monsters` (the made-unit table) is empty in every town of the recording, also for rooms that are up (V; the verb lists hostile units only, so it is not a source of NPCs).

## What the tests prove (V, offline)
- `go test -p 1 -run 'NPCPresets|NPCClasses|NoPreset|Act3NPC' ./internal/town`: the recorded replies of acts 2 to 5 give NPC presets for every NPC in the table above that is a monster preset (also those with `up: false`); the Act 3 test walks to Ormus' preset position and heals with the unit table empty (the walker spawns him only on arrival); without the presets the same chore parks with `ErrNoNPCPreset` in the step error.
- RED BEFORE: before this card `mergeMonsterPresets` kept only `superunique`, so `presetPos` returned nothing and `openNPC` stopped at `ErrNoNPC` (S: `internal/d2dworld/world.go`, `internal/town/npc.go`); the new Act 3 test needs `NPCPresets` and the d2dworld call, the second test shows the parked state.

## Not done (U)
- The live uncheated verify (a hero in the Act 3 town shops, repairs and hands in a quest without `pre.rooms_up`, writes after start 0): needs the d2dworld patch in the bot first (not this card's file) and a Proving Ground row; the worker host had no free lab slot for about 2 hours (load 70 to 90 per run, slots 0 to 3 held, 4 to 6 refused by admission), so it was not started. Act 2 boat travel, Warriv's caravan and Anya's portal were not reached (T3 stays U).
- Characters: one throwaway Sorceress per run, `debug goto 40|75|103|109|1` (CHEATED position), no other write; gone with the slot. Not added to `docs/probes/test-characters.md` (not in the card's owns; line for the coordinator: 2026-12-04, Drilly, Sorceress, townnpcpreset, `docs/probes/townnpc/run.sh`, `debug goto` only, scratch slot).

## Uncheated live run on the Mac lab (V, 2026-12-04, job 20261204-152825-ac255-7f2958 on the M4 mini)
Row `townnpc.act3.uncheated` (`docs/probes/townnpc/sc/townnpc.json`, a copy of `drill.act3.lam_esen` without `pre.rooms_up`), Sorceress seed 11, `tools/labmac.sh run --sc ... run -id townnpc.act3.uncheated -class Sorceress -seed 11 -parallel 1`, bot = this branch plus the d2dworld patch (scratch tree, not committed here; navbot's commit lands it). Setup writes (before start, CHEATED position/level/gold/quest words 4, 6, 7, 15: mechanics only): the row's `pre`. Results in `docs/probes/townnpc/mac-run1/`:
- writes after start: 0 (ok). Quest word 17 reads 0x2001, the done bit set by play (the row's `pre` writes records 4, 6, 7, 15 only) (ok): Lam Esen's tome chunk finished.
- `npc: menu open` for class 255 (Ormus) and 254 (Alkor), try 1, no walk failure; `chores done` lists `shop` (and sell, identify, belt) many times with the unit table empty at arrival. One early chore at virtual time 0 failed with the typed cause (the first level fetch had not read the presets yet); every later one succeeded. Repair did not run (the hero's gear was undamaged) and Act 2 / Act 5 were not run (U). The merc revive failed (Asheara not found or no gold: not analysed).
- Runner verdict RED, only because my own assert wanted at least one `not in the unit table after the walk` line (got 0, which is the better outcome). The assert is fixed in the row (min 0); the rerun for a green verdict was refused by the Mac capacity guard (M4 4 of 4 slots, load 14 to 20; M1 busy) for 15 minutes, so there is NO green runner verdict yet. Label: V for the uncheated NPC interaction and 0 writes, runner verdict RED (assert error), not a certified pass.

## Larzuk (511) and Anya (512), Act 5: ErrNoNPCPreset parks
Neither is in `debug levelmonsters` or `debug presets` on arrival, so `openNPC` ends with `ErrNoNPCPreset` for the Larzuk repair and the Anya chores. Next step: a fork read that names the unbuilt `dummy` object presets (the way Hratli, Jerhyn and Nihlathak are named once their room is built) or lists town NPC spawns of every room, so `debug levelmonsters` carries them; until then the walk has to explore Harrogath.
