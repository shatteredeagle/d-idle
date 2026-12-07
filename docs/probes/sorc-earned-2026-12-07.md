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
| 2712 (bot 0e76c6835) | STOPPED at game minute about 350, clvl 8: Sash stuck on the cursor (blocker 1) | | | | | | | |
| 2712 (bot c3b31534a = branch + beltslotlift) | running | | | | | | | |
| 2713 (bot c3b31534a) | running | | | | | | | |

## Blockers found
1. Belt grade click lifts the worn belt (class-agnostic; fixed by card beltslotlift, TASK-5420, queued #2345). V seed 2712: at game minute 52 (den hand-in, town) `belt grade: could not move a potion out ... belt box 3 did not lift`, then the worn set lost body 8 and the cursor held the Sash; the pack was full and six ground clicks did not drop it; from then on `leveler: equip failed Sash -> belt: cursor not empty`, `wp: not usable: item on the cursor blocks the waypoint panel`, 378 `cursor: stuck` lines in 22 wall minutes, restarts 3 to 27, gold 995 to 4, clvl 8 at game minute 350 farming Blood Moor and Cold Plains. Cause: `beltToPack` clicks `lay.Slots["belt"]`, the paper-doll belt slot (inventory.txt), not a belt box: in d2d that lifts the worn belt. The same storm is in the Paladin 2601 arm A logs of 2026-12-06 (736 and 389 `cursor: stuck`). The swap has never moved a potion in any of the 21 earned logs read (0 repaired). The fix puts a lifted belt straight back; the swap itself stays without effect in d2d (no belt-box click point known, U).
2. Andariel tapped below the antidote kit level parks the quest (class-agnostic; fixed by card andykit, TASK-5430, queued #2347). V seed 2711: the tapper started `sisters_to_the_slaughter/andariel` at clvl 13 (01:29 EST); the gate's chores step ran, `ran but is still needed (evidence 2)`, the chunk parked `gave up after 3 tries`. The gate (`task.bossGates` QAndariel) checks 2 antidotes from the boss floor (clvl 10/11); the shop buys them only from the act gate level minus 2 (`antidotesWanted`, clvl 16 for Sorceress and Paladin; first antidote bought 02:02 EST at clvl 16). Seed 2710 parked the same chunk 8 times. The Paladin seeds of 2026-12-06 were tapped at clvl 18 and never met the gap. The park release retries later, so it costs time, not the run. Fix: the gate's chores run buys the Andariel antidote stock at any level.
