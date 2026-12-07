# Fresh earned Sorceress to Andariel (card sorcearned, TASK-5410, 2026-12-07)

> status: INTERIM, runs in progress. Tags: V = read from the run's own files (bot log, results.json, cheats file), S = derived, U = not shown.

## Setup
- Rows `level.fresh-andariel-sorc-a` (default Sorceress table, default equip) and `-sorc-b` (`trigger.build sololeveling_sorceress_leveling`) in `tools/provingground/scenarios/levelfresh.json`: copies of the Paladin rows `level.fresh-andariel-a/-b` (same knobs `quests.board` 1, `resource.pointsDecisions` 1, `resource.gearDecisions` 1, `boss.retreat` 1, driver `board-taps` over the Act 1 quests in board order, stop on `boss_killed` Andariel + 90 s, cap 4000 virtual minutes).
- Seeds 2710 to 2713 (arm A, then B on the same seeds) registered in `data/seeds/heldout.d/sorcearned.json` and committed (087abf7b2) before any run; 2714 to 2717 spare.
- Host: the brief asked for the M1 Mac. It was blocked the whole time by an orphan `d2d.lab` (ppid 1, own process group, seed 2601, `Pglevelfrep2601`) left by the timed-out Paladin job 20261206-200220-173a4b-f1fcec (rc 124): `capacity-mac.sh` counts it as the one M1 slot, so every submission gets exit 75. Not registered, so not ours to stop (AGENTS.md cleanup rule); left for the coordinator. The M4 was over its cap (5 of 4). The runs went to the worker host instead (owner grant of 2026-12-05 for lab runs there), `tools/capacity.sh --add 2` OK, same lab d2d line as the Mac (`rebase-20261130-d7e6d776`, Linux build), `tools/provingground/run.sh` under `tools/agentrun.sh`, `nice -n 19`, one worktree per run, `MIRROR_FACTS.json` sent with each job.

## Runs (arm A)
| seed | outcome | game min | clvl at fight | deaths | mana potions | merc revives | writes after start | label |
|---|---|---|---|---|---|---|---|---|
| 2710 | running | | | | | | | |
| 2711 | running | | | | | | | |
| 2712 | not started | | | | | | | |
| 2713 | not started | | | | | | | |

## Blockers found
(none yet)
