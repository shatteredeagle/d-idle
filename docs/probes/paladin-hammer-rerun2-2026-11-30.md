# Paladin clone rerun 2, Hammerdin guide, 2026-11-30 (TASK-1409, card paladinhammer2)

Author: Claude (agent paladinhammer2). > status: INTERIM, the lab run starts at 23:00 EST (window rule) and is not in this doc yet. Follows [paladin-hammer-rerun-2026-11-30.md](paladin-hammer-rerun-2026-11-30.md) on branch agent/paladinhammer. Tags: V = verified (offline test or log), U = unverified.

## What the first rerun got wrong, and the fix
1. The row `loadout.paladin-example-clone` plays `paladin-normal30-v2`; nothing selected the opt-in build (V, its log). New row `loadout.paladin-hammerdin-clone` (same clone `pal-canary-clvl20`, seed 11 only) sets `trigger.build: paladin_hammerdin_guide` (V: `cmd/d2scenario` test `TestHammerdinCloneRowSelectsTheHammerTable`: the build file resolves, its first Blessed Hammer point after clvl 20 is at clvl 21, the row asserts the build line and a Blessed Hammer kill). `d2scenario validate` ok (305 scenarios); golden `setup-banked.tsv` regenerated.
2. Base is origin/main at 45c6888a4, which contains both tome-id commits (V: `git merge-base --is-ancestor` for 160579566 and f15f20757).
3. The guide spends Hammer points at clvl 18 (8) which the clone already passed on the default table; at clvl 21 it adds Blessed Hammer +1 (V: table rows). At 60 to 100 XP per virtual minute clvl 21 (about 94k XP) is reachable only late in the 1,400 minute budget (U).

## New logging
`skill block level=N skills=Name=pts,...` after each point spend (`internal/bot/leveling.go` `skillBlock`, V: unit test `TestSkillBlockListsLearnedSkillsInIDOrder`). The row asserts `skill block ... Blessed Hammer=[1-9]`.

## Run (pending)
Waiter plus run script `~/d2d-lab/paladinhammer2/runseed.sh` under `tools/agentrun.sh paladinhammer2 --ttl 50000`: waits for 23:00 EST, then lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, `tools/provingground/run.sh -id loadout.paladin-hammerdin-clone -class Paladin -seed 11 -parallel 1` at nice 19, out `~/d2d-lab/paladinhammer2/out1`, milestones in `seeds.log`. The clone is CHEATED/IMPOSSIBLE by the brief: mechanics evidence only. Writes after start must be 0 (`d2cheat ledger --since-run`, or the cheats.jsonl in out1).

Results (Hammer cast yes/no, clvl reached, deaths, tome counts): not yet.
