# Teleport proof diagnosis, 2026-12-01

Author: Claude (agent teleportproof). Card TASK-1459. Input: the three TASK-1292 runs of `loadout.sorceress-blizzard-late-cheated` (seeds 11 to 13, CHEATED clvl 30 hero, writes after start 0) that showed 0 Teleport hop lines and 0 casts.

## Cause (V: bot logs, the run's `cheats.jsonl`, and an offline reproduction with the real extracted tables)

Neither hypothesis of the 1292 report. The hero never learned Teleport.
- V: the run's setup spent 29 skill points through `cmd skillpt` on class indexes 1, 3, 4, 6, 8, 9, 19, 23 (Warmth, Ice Bolt, Frozen Armor, Static Field, Frost Nova, Ice Blast, Glacial Spike, Blizzard); index 7 (Telekinesis) and 18 (Teleport) never appear.
- V: `sorceress_blizzard_endgame90` tags its Telekinesis point `den_of_evil` (quest). The hero library (`internal/scenario/hero`) gave the plan 0 quest points and no prerequisite function, so the plan dropped Telekinesis and then refused Teleport (skills.txt: Teleport needs Telekinesis). The leftover point went to Blizzard.
- V: reproduced offline with the real tables (`~/.local/share/d2bot/cache/tables`): before the fix the plan has no Teleport or Telekinesis; after it has both (Blizzard 2 points instead of 4).
- (a) mana: real but second. V: the hero has 35 mana at clvl 30 (the table buys no Energy), a hop costs 24 (skills.txt Teleport Mana 24). It would limit hops once Teleport is learned; the new row adds mana.
- (b) hotkey map: `Book of Townportal not known` is a separate, harmless failure. U: with the tome in the pack d2d's skill list still lacks the town portal skill, so the TP slot (always the last slot) fails; the slots before it were written, and Teleport was not planned anyway. Not fixed here; the unit tests use a fake binder, no live check of the TP slot was made.

## Fix
`hero.Requirer` (optional half of `hero.Tables`, implemented by `DBTables` from `leveler.DBReq`): `Hero.spend` passes it as `Have.Req`, so the plan buys a missing prerequisite (the leveler's own `buyReqs`). Test `TestPlayedHeroBuysTeleportPrerequisite`, two build tables (blizzard endgame and normal30; Teleport is Sorceress only, the second case is the other table with the same quest-tagged prerequisite). Setup golden regenerated (`setup-played.tsv`).

## New row
`loadout.sorceress-teleport-cheated` (`tools/provingground/scenarios/teleportproof.json`): the blizzard hero plus base Energy 135 (`debug stat 1`, U: sets the base Energy and max mana follows) and four mana potions in the belt; asserts no writes and a Teleport hop or move line. CHEATED, mechanics only.

## Run (one seed, 2026-12-01, load 12 to 13, nice 19, lab slot, writes after start 0)
`PG_DIR=$W/w PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=teleportproof nice -n 19 tools/provingground/run.sh -id loadout.sorceress-teleport-cheated -class Sorceress -seed 11 -parallel 1 -out $W/out` through `tools/agentrun.sh teleportproof`. Result RED (the Teleport assertion), `writes after start: 0`.
- V (cheats ledger): the setup now spends `cmd skillpt 7` (Telekinesis) and `cmd skillpt 18` (Teleport): the fix works live.
- V (bot log): Teleport has a key now: `nav teleport declined, walking why=mana mana=3 max=35` (once). 0 hop lines, 0 `combat move skill=Teleport`.
- V: max mana stayed 35: `debug stat 1 135` (Energy) did NOT raise it, and the four mana potions did not change the hop decision. So the remaining blocker is (a): 35 mana, hop costs 24, the fight spends it. U: which stat write (or Energy plus a recalculation, or `debug stat 9`) lifts max mana; not tried (one seed only).
- Verdict: no, the hero does not Teleport yet. Causes in order: (c) never learned (fixed), (a) mana (open: the setup needs a max mana that works; or the bot should not spend the last 24 mana on Ice Bolt while a hop is wanted).

## Second run (seed 11, load 11, max mana write)
Row now sets `debug stat 9` and `debug stat 8` to 235 x 256 (docs/cheats.md: 8 mana, fixed point 24.8). V: `zone entry mana=235/235`, writes after start 0. Result RED again, but different: V (bot log) 33 `nav teleport did not move` lines (the hero cast or tried to, the position did not change), 4 `nav teleport declined why=mana` (at 116 of 235, so the navigator keeps a reserve above the 24 cost), 1 `nav teleport after a stall, leg rule off`, 0 `nav teleport aimed=` lines, 0 `combat move skill=Teleport`. So mana was the second blocker and is lifted; the third is that the Teleport cast does not relocate the hero in the lab slot. U: whether the key press reaches the game, the target is out of range or not walkable for a landing, or the headless d2d does not run the teleport. Next step: read the `nav teleport did not move` path in internal/nav and the d2d reply to the cast (card for nav owner).
Hammerdin (TASK-1127): V with the real tables, `paladin_hammerdin_guide` at clvl 30 fails to set up without the fix ("main attack Blessed Hammer gets no point") and sets up with it (Blessed Hammer 14, Holy Bolt 1).
