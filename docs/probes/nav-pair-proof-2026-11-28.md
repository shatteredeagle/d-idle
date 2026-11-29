# Nav pair proof: `nav.warpRead` and `nav.fullGrid` on versus off (2026-11-28)

> status: current. Card navproof (TASK-1180). Answers `docs/probes/ledger-review-2026-11-28.md` sections 3.18 and 3.19 by synthetic proof (user policy 2026-11-28: no human look needed). Tags: V = read from a result of the runs named here, S = from another doc, U = unverified.

## Method (V)

- Bot commit: this branch on top of main `3f3b6a892` (navbarracks and navdodge are in). Hero: the scenario's own setup (Paladin, CHEATED SETUP position, mechanics evidence only: `provenance` of `tools/provingground/scenarios/navexit.json` and `act1.json`). A behaviour result from these is a mechanics result, not parity.
- Builder, long lane, nice 19, hidden lab slots with the virtual lockstep clock: `tools/provingground/knobs3way.sh <scenario> Paladin <seed> off= grid=nav.fullGrid=1 warp=nav.warpRead=1 both=nav.fullGrid=1,nav.warpRead=1`. Four arms, so each knob is read alone (the earlier nights ran off/grid/gridwarp only).
- Nav drill: the five areas of the ledger criterion, seeds 11, 3, 21 (job `20261128-203206-2d6c29-df1485`, 60 runs). Countess A/B: `act1.forgotten.countess`, Paladin seeds 11, 12, 13 (job `20261128-210013-326e83-b5aeaa`, 12 runs).
- `writes after start` is `writes_after_start` of each run's result JSON (V). It is 0 in all 72 runs, so none is CHEATED after the start. (The setup writes are declared and ledgered as for every scenario.)
- `nav stuck`, `max rung`, `clicks` and `warptriggers lines` are counted from each run's pulled bot log (`provingground-out/<dir>/<arm>-Paladin-<seed>/`; the logs are the trace, not the whole journal, so the counts differ from the journal counts of the lab night docs and only compare within this doc).

## Verdict

1. `nav.warpRead`: CAN GRADUATE (default on, delete the knob), with one honest caveat. V: in 15 area-seed pairs the verdict of `warp` equals `off` every time (13 GREEN, 2 RED in both arms), and `nav stuck`, max rung and clicks are identical (the read leaves the nav drills untouched). V: Countess GREEN in all three seeds with the read on. The `warptriggers` verb appears only in the `warp` and `both` arms (U how many reads: the trace log shows 1 to 2 lines a run). Caveat: the fifth area `nav.barracks-return` is RED on seeds 11 (off, warp) and 21 (all arms): that is TASK-1102, red with the knob off too, so it does not speak against the read; but the ledger criterion "warp drill across 5 areas" is met for 4 areas, not 5. The previous lab nights' "mouth gate refusals 55 to 0" benefit (S `docs/probes/countess-knobs-2026-11-22.md`) did not repeat here: mouth gate lines are 41/41, 98/139, 23/25 off/warp, so the read does no harm on these seeds but this run proves little about its benefit (U).
2. `nav.fullGrid`: CANNOT GRADUATE. V regression: with the grid on, the Countess scenario is RED on seeds 11 and 13 (GREEN with the grid off, 3 of 3 seeds). Cause (V, bot log notes): the boss locate phase asks the goto for the Countess preset and nav now answers `no path: goal {12578 11043} is outside the whole level grid` and gives up (`boss not found in the arena`, chunk parked after 3 tries); with the grid off the same call answers `reached the closest reachable point {122 131}` and the hero walks there and finds her. The goal is a sub-tile or world-unit value outside the grid: the whole-grid refusal needs a clamp to the nearest reachable cell (as the off path does) before the default can move. The nav drill alone would have passed it (no verdict differs for the worse): it is better on two pairs (`barracks-return` seed 11 and `catacombs-hop-33-34` seed 21 are GREEN with the grid, RED without), equal (RED in every arm) on `nav.barracks-return` seed 21, and shows a stuck rise on `nav.catacombs-hop-34-35` seed 3 (12 to 41, clicks 545 to 780, max rung still 0, GREEN).
3. The two rows are not tied together: `warpRead` can go alone. Both rows live in `internal/env/tuning_nav.go`; the review proposed one builder for both, which now means two: graduate warpRead, keep fullGrid dark with this finding as its blocker. Proposed follow-up card (not created, needs the coordinator): clamp an out-of-grid goal to the nearest reachable cell under the grid, then rerun `act1.forgotten.countess` on seeds 11 to 13 with `nav.fullGrid=1`.

## Nav drill tables

#### nav.barracks-return

| seed | arm | verdict | writes after start | nav stuck | max rung | clicks | warptriggers lines | run dir |
|---|---|---|---|---|---|---|---|---|
| 11 | off | RED | 0 | 26 | 1 | 859 | 0 | k3-203451 |
| 11 | grid | GREEN | 0 | 15 | 1 | 571 | 0 | k3-203451 |
| 11 | warp | RED | 0 | 26 | 1 | 859 | 1 | k3-203451 |
| 11 | both | GREEN | 0 | 15 | 1 | 571 | 1 | k3-203451 |
| 3 | off | GREEN | 0 | 5 | 3 | 260 | 0 | k3-204325 |
| 3 | grid | GREEN | 0 | 9 | 2 | 316 | 0 | k3-204325 |
| 3 | warp | GREEN | 0 | 5 | 3 | 260 | 0 | k3-204325 |
| 3 | both | GREEN | 0 | 9 | 2 | 316 | 0 | k3-204325 |
| 21 | off | RED | 0 | 25 | 2 | 918 | 0 | k3-205346 |
| 21 | grid | RED | 0 | 3 | 0 | 506 | 0 | k3-205346 |
| 21 | warp | RED | 0 | 25 | 2 | 918 | 0 | k3-205346 |
| 21 | both | RED | 0 | 3 | 0 | 506 | 0 | k3-205346 |

#### nav.bloodmoor-coldplains

| seed | arm | verdict | writes after start | nav stuck | max rung | clicks | warptriggers lines | run dir |
|---|---|---|---|---|---|---|---|---|
| 11 | off | GREEN | 0 | 2 | 0 | 799 | 0 | k3-203206 |
| 11 | grid | GREEN | 0 | 2 | 0 | 795 | 0 | k3-203206 |
| 11 | warp | GREEN | 0 | 2 | 0 | 799 | 1 | k3-203206 |
| 11 | both | GREEN | 0 | 2 | 0 | 795 | 1 | k3-203206 |
| 3 | off | GREEN | 0 | 7 | 0 | 783 | 0 | k3-203901 |
| 3 | grid | GREEN | 0 | 7 | 0 | 771 | 0 | k3-203901 |
| 3 | warp | GREEN | 0 | 7 | 0 | 783 | 2 | k3-203901 |
| 3 | both | GREEN | 0 | 7 | 0 | 771 | 2 | k3-203901 |
| 21 | off | GREEN | 0 | 15 | 1 | 745 | 0 | k3-205038 |
| 21 | grid | GREEN | 0 | 15 | 1 | 744 | 0 | k3-205038 |
| 21 | warp | GREEN | 0 | 15 | 1 | 745 | 1 | k3-205038 |
| 21 | both | GREEN | 0 | 15 | 1 | 744 | 1 | k3-205038 |

#### nav.catacombs-hop-33-34

| seed | arm | verdict | writes after start | nav stuck | max rung | clicks | warptriggers lines | run dir |
|---|---|---|---|---|---|---|---|---|
| 11 | off | GREEN | 0 | 17 | 2 | 181 | 0 | k3-203748 |
| 11 | grid | GREEN | 0 | 17 | 2 | 214 | 0 | k3-203748 |
| 11 | warp | GREEN | 0 | 17 | 2 | 181 | 0 | k3-203748 |
| 11 | both | GREEN | 0 | 17 | 2 | 214 | 0 | k3-203748 |
| 3 | off | GREEN | 0 | 6 | 1 | 281 | 0 | k3-204547 |
| 3 | grid | GREEN | 0 | 6 | 1 | 278 | 0 | k3-204547 |
| 3 | warp | GREEN | 0 | 6 | 1 | 281 | 0 | k3-204547 |
| 3 | both | GREEN | 0 | 6 | 1 | 278 | 0 | k3-204547 |
| 21 | off | RED | 0 | 54 | 1 | 708 | 0 | k3-205656 |
| 21 | grid | GREEN | 0 | 26 | 2 | 763 | 0 | k3-205656 |
| 21 | warp | RED | 0 | 54 | 1 | 708 | 0 | k3-205656 |
| 21 | both | GREEN | 0 | 26 | 2 | 763 | 1 | k3-205656 |

#### nav.catacombs-hop-34-35

| seed | arm | verdict | writes after start | nav stuck | max rung | clicks | warptriggers lines | run dir |
|---|---|---|---|---|---|---|---|---|
| 11 | off | GREEN | 0 | 0 | - | 90 | 0 | k3-203827 |
| 11 | grid | GREEN | 0 | 1 | 0 | 92 | 0 | k3-203827 |
| 11 | warp | GREEN | 0 | 0 | - | 90 | 0 | k3-203827 |
| 11 | both | GREEN | 0 | 1 | 0 | 92 | 0 | k3-203827 |
| 3 | off | GREEN | 0 | 12 | 1 | 545 | 0 | k3-204734 |
| 3 | grid | GREEN | 0 | 41 | 1 | 780 | 0 | k3-204734 |
| 3 | warp | GREEN | 0 | 12 | 1 | 545 | 1 | k3-204734 |
| 3 | both | GREEN | 0 | 41 | 1 | 780 | 1 | k3-204734 |
| 21 | off | GREEN | 0 | 0 | - | 194 | 0 | k3-205911 |
| 21 | grid | GREEN | 0 | 0 | - | 188 | 0 | k3-205911 |
| 21 | warp | GREEN | 0 | 0 | - | 194 | 0 | k3-205911 |
| 21 | both | GREEN | 0 | 0 | - | 188 | 0 | k3-205911 |

#### nav.inner-cloister-cathedral

| seed | arm | verdict | writes after start | nav stuck | max rung | clicks | warptriggers lines | run dir |
|---|---|---|---|---|---|---|---|---|
| 11 | off | GREEN | 0 | 6 | 1 | 214 | 0 | k3-203718 |
| 11 | grid | GREEN | 0 | 6 | 1 | 219 | 0 | k3-203718 |
| 11 | warp | GREEN | 0 | 6 | 1 | 214 | 0 | k3-203718 |
| 11 | both | GREEN | 0 | 6 | 1 | 219 | 0 | k3-203718 |
| 3 | off | GREEN | 0 | 3 | 0 | 312 | 0 | k3-204503 |
| 3 | grid | GREEN | 0 | 3 | 0 | 311 | 0 | k3-204503 |
| 3 | warp | GREEN | 0 | 3 | 0 | 312 | 0 | k3-204503 |
| 3 | both | GREEN | 0 | 3 | 0 | 311 | 0 | k3-204503 |
| 21 | off | GREEN | 0 | 6 | 0 | 375 | 0 | k3-205549 |
| 21 | grid | GREEN | 0 | 3 | 0 | 324 | 0 | k3-205549 |
| 21 | warp | GREEN | 0 | 6 | 0 | 375 | 0 | k3-205549 |
| 21 | both | GREEN | 0 | 3 | 0 | 324 | 0 | k3-205549 |

## Countess A/B (Paladin, `act1.forgotten.countess`)

| seed | arm | verdict | writes after start | nav stuck | mouth gate lines | boss killed | locate note | run dir |
|---|---|---|---|---|---|---|---|---|
| 11 | both | RED | 0 | 215 | 43 | false/false/false/false | outside the whole level grid | k3-210014 |
| 11 | grid | RED | 0 | 215 | 43 | false/false/false/false | outside the whole level grid | k3-210014 |
| 11 | off | GREEN | 0 | 232 | 41 | false/true | closest reachable point | k3-210014 |
| 11 | warp | GREEN | 0 | 232 | 41 | false/true | closest reachable point | k3-210014 |
| 12 | both | GREEN | 0 | 258 | 93 | false/false/true | outside the whole level grid | k3-211445 |
| 12 | grid | GREEN | 0 | 206 | 36 | false/false/true | outside the whole level grid | k3-211445 |
| 12 | off | GREEN | 0 | 200 | 98 | false/true | closest reachable point | k3-211445 |
| 12 | warp | GREEN | 0 | 229 | 139 | false/true | closest reachable point | k3-211445 |
| 13 | both | RED | 0 | 219 | 16 | false/false/false | outside the whole level grid | k3-212558 |
| 13 | grid | RED | 0 | 219 | 16 | false/false/false | outside the whole level grid | k3-212558 |
| 13 | off | GREEN | 0 | 182 | 23 | true | closest reachable point | k3-212558 |
| 13 | warp | GREEN | 0 | 197 | 25 | false/true | closest reachable point | k3-212558 |

Reading: `grid` and `both` are identical on seeds 11 and 13 (RED, goal outside the whole level grid); `warp` follows `off` (GREEN). Seed 12 is GREEN in all four arms but the grid arms hit the same refusal (three boss runs: false, false, true) and only succeed on a later try: the same fault, hidden by a retry. The `boss killed` column lists each `boss run` of the log in order.

## Limits

- One class (Paladin), CHEATED setup positions, hero level fixed by the scenario: mechanics evidence only; no Sorceress or caster arm (the Sorceress Countess scenario was BLOCKED by mana in the earlier A/B, S TASK-809 result), so build-flexibility is not shown.
- Results JSON files are not kept by the labrun pull (only logs), so the verdicts above come from the job output of the two jobs; the bot logs are in the worktree's `provingground-out/` (not committed).
