# Paladin Hammerdin proof from a fresh hero, 2026-12-01 (TASK-1453, card paladinhammer3)

Author: Claude (agent paladinhammer3). > status: FINAL for seed 12, result RED (Blessed Hammer not reached, hero stopped at clvl 15). Follows [paladin-hammer-rerun2-2026-11-30.md](paladin-hammer-rerun2-2026-11-30.md). Tags: V = verified, U = unverified.

## Finding (V, read of tools/provingground/scenarios/loadout.json and cmd/d2scenario/run.go)
- A fresh Paladin row exists: `loadout.paladin-example-fresh` (seeds 11, 12, 13, zero setup writes). It sets no `trigger.build`, so it plays the class default `paladin_normal30_v2` and never selects `paladin_hammerdin_guide`.
- The only row that selects the Hammerdin table is `loadout.paladin-hammerdin-clone`, which stages the clvl 20 clone `pal-canary-clvl20` (seed 11 only). That is the run that went RED in rerun 2.
- The leveler build comes only from the scenario row (`trigger.build` is written as `levelerBuild` into the bot config by the runner, `cmd/d2scenario/run.go`); `d2scenario run` has no flag or env to override it (V: no such flag in `cmds.go`).

So a fresh Hammerdin run needs a new row (a copy of `loadout.paladin-example-fresh` with `trigger.build: paladin_hammerdin_guide`, seed 12, the build line and Blessed Hammer assertions of the clone row). The coordinator then approved adding it (below).

## Row added (card paladinhammer3b, TASK-1455)
`loadout.paladin-hammerdin-fresh` in tools/provingground/scenarios/loadout.json: copy of `loadout.paladin-example-fresh`, seed 12, `trigger.build: paladin_hammerdin_guide`, budget 1,200 virtual min (U), assertions of the clone row. `d2scenario validate` ok (306), golden `setup-banked.tsv` +1 row, `go test ./cmd/d2scenario` ok (V).

## Run (V, bot log and results.json of the run)
Command: `PG_D2D_BIN=<lab d2d d7e6d776> D2D_AGENT=paladinhammer3 nice -n 19 tools/provingground/run.sh -id loadout.paladin-hammerdin-fresh -class Paladin -seed 12 -parallel 1` via `tools/agentrun.sh paladinhammer3 --ttl 14400`. Start 06:23 EST (load 10.3), end 08:35 EST, rc 0, 2h12m wall, budget reached. Bot commit 325fb6819.

| item | value |
|---|---|
| build | `levelerBuild=paladin_hammerdin_guide`, profile `paladin/hammerdin` (V: class-aware start line) |
| clvl timeline | 2 at 06:24, 8 at 06:31, 9 at 06:37, 15 at 08:17 (last skill block); final level 15 (results.json); no later level in 18 min |
| skill block at clvl 15 | `Smite=6,Might=1,Prayer=1,Holy Bolt=1,Defiance=1,Blessed Aim=1,Cleansing=1` |
| Blessed Hammer | learned: NO; cast: 0 kill lines (last_skill Smite 14,513, Attack 222) |
| deaths | 1 hero (`character died`, Stony Field area, Carver, clvl about 4 to 5), no merc deaths |
| stalls | `points not spent` 12 lines; levelling slowed from clvl 9 (1h40 for 6 levels); no hard stall recorded, zone choice kept moving to Cave Level 1 (12,641 kills, 187k xp counter) |
| writes after start | 0 (ledger holds only the `runstart` line) |
| verdict | RED: `skill block ... Blessed Hammer=[1-9]` got 0 lines |

## Finding
The Hammerdin table is not at fault yet: its Hammer rows start at clvl 18 (rerun 2) and this fresh hero never got past clvl 15 in the budget, so the Hammer proof is not decided either way (U). Smite carried all damage (6 points). Next: a longer budget or a faster levelling fix before this row can go green; the `points not spent` lines (12) are worth a look by the leveler owner.

## Finding for the leveler owner: `points not spent` (V, bot log)
12 lines, `msg` "points not spent" with `attempt`=1..3 and `skill`=1 (stat 0), in four bursts of 3 about 3 s apart: 06:43:58, 07:01:58, 07:18:26 and 08:17:02 EST (the last burst is the clvl 15 spend). Each time one skill point stayed unspent after three attempts; cause not traced (U). Worth a look next to the 1h40 stretch from clvl 9 to 15.

## Row loadout.paladin-hammerdin-late-cheated (TASK-1455)
Pattern of `loadout.sorceress-blizzard-late-cheated`: `hero_profile played`, `level 30` set by ledgered SETUP before the runstart, points spent by `paladin_hammerdin_guide`, assertions no_writes, the build line and a Blessed Hammer kill. Listed CHEATED in docs/probes/test-characters.md; mechanics only. 
Run result: BLOCKED at setup in 3 s (V, run 08:51 EST, load 11.6): `hero: build paladin_hammerdin_guide at clvl 30: main attack Blessed Hammer gets no point from the plan (banked: 1 skill points) [CHEATED setup]`. Same cause as TASK-1127 (S, from its note in combatdrills.json): the guide buys Holy Bolt, the Blessed Hammer prerequisite, with the Den of Evil quest point, and the scenario runner passes no `quest_skill_pts` to `hero.Decl` (V: no caller of `QuestSkillPts` in internal/scenario or cmd/d2scenario). No game was started, no writes. To unblock: a Go change in internal/scenario (pre field for quest skill points, owner of the runner), then rerun seed 12.
