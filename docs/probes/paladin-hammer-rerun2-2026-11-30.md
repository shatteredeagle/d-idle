# Paladin clone rerun 2, Hammerdin guide, 2026-11-30 (TASK-1409, card paladinhammer2)

Author: Claude (agent paladinhammer2). > status: FINAL for seed 11, result RED. Follows `paladin-hammer-rerun-2026-11-30.md` (interim note, only on branch agent/paladinhammer, commit f0ab70b3a, never merged to main) on branch agent/paladinhammer. Tags: V = verified (offline test or log), U = unverified.

## What the first rerun got wrong, and the fix
1. The row `loadout.paladin-example-clone` plays `paladin-normal30-v2`; nothing selected the opt-in build (V, its log). New row `loadout.paladin-hammerdin-clone` (same clone `pal-canary-clvl20`, seed 11 only) sets `trigger.build: paladin_hammerdin_guide` (V: `cmd/d2scenario` test `TestHammerdinCloneRowSelectsTheHammerTable`: the build file resolves, its first Blessed Hammer point after clvl 20 is at clvl 21, the row asserts the build line and a Blessed Hammer kill). `d2scenario validate` ok (305 scenarios); golden `setup-banked.tsv` regenerated.
2. Base is origin/main at 45c6888a4, which contains both tome-id commits (V: `git merge-base --is-ancestor` for 160579566 and f15f20757).
3. The guide spends Hammer points at clvl 18 (8) which the clone already passed on the default table; at clvl 21 it adds Blessed Hammer +1 (V: table rows). At 60 to 100 XP per virtual minute clvl 21 (about 94k XP) is reachable only late in the 1,400 minute budget (U).

## New logging
`skill block level=N skills=Name=pts,...` after each point spend (`internal/bot/leveling.go` `skillBlock`, V: unit test `TestSkillBlockListsLearnedSkillsInIDOrder`). The row asserts `skill block ... Blessed Hammer=[1-9]`.

## Run (V, bot log of the paladinhammer2 run output on the worker host)
Started 23:00 EST, ended 00:36 EST (rc 0, 1,400 virtual minutes, budget reached), nice 19, lab d2d d7e6d776. The bot played `levelerBuild=paladin_hammerdin_guide`, combat profile `paladin/hammerdin` (V: class-aware start line). Writes after start: 0 (the cheats ledger holds only the `runstart` line). Hero set is CHEATED/IMPOSSIBLE per the brief: mechanics evidence only.

| item | value |
|---|---|
| clvl reached | 22 (21 at 23:13, 22 at 23:49) |
| Blessed Hammer cast | NO: `last_skill` is Smite in 13,298 kill lines, Attack in 10, never Blessed Hammer |
| skill block | 4 lines. clvl 21: `Sacrifice=1,Smite=2,Might=11,Prayer=1,Zeal=5`, then Smite=3; clvl 22: Smite=3, then Smite=4. Blessed Hammer and Concentration never appear |
| deaths | 0 hero, 2 `merc: died` |
| `points not spent` | 0 |
| tome counts | no `tome addr` dump lines in this log, so no tome collision seen (U: the dump format may differ on this main) |
| scenario verdict | RED: assertion `skill block ... Blessed Hammer=[1-9]` got 0 lines (the kill assertion is also unmet) |

## Finding (V from the skill block, U for the cause)
The skill block logging worked and shows the answer: each clvl 21 and 22 point went to Smite, not Blessed Hammer. The clone's points were spent by the default table (Might 11, Zeal 5, Smite 2, no Hammer), and the Hammerdin table's Smite rows (6 points over clvl 3 to 7) were not yet filled, so the leveler spends toward those first (U: reading of the leveler's behaviour, not traced in code). With 1 or 2 points per level the Hammer rows (8 at clvl 18, 1 per level from 21) are never reached by clvl 22. So the Hammerdin guide cannot be shown on this clone: it is already past clvl 18 on a different table.

## Next
Prove Hammer on a fresh Paladin or a clone below clvl 18 with `trigger.build: paladin_hammerdin_guide` (the skill block line is now available for it), or add a catch-up rule (owner: leveler) if a mid-game build switch should reach Hammer first. Row `loadout.paladin-hammerdin-clone` stays as a RED mechanics row; consider marking it pending until a below-18 clone exists.
