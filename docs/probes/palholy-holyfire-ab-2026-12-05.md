# Paladin Holy Fire first against our default: clean A/B in the Andariel arena (2026-12-05)

> status: current (card palholy, TASK-2320, branch agent/palholy). Tags: V = run or read this session, S = derived, I = interpretation, U = not shown. Arena cells are CHEATED/IMPOSSIBLE setup (level, tier kit, merc, potions are SETUP writes before the start): direction and mechanics only, never a game-balance claim. Every run is runner-judged (`boss_killed`, `no_writes`), `writes after start: 0`, kit read back at start and end (`worn_start_ok` true in all 120 counted arena runs of the A/B). The kit is SETUP-EQUIPPED (set up before the start, declared); NO strength write was needed in any arm (ours str 53, Holy Fire first str 48 at clvl 18). Companion to [sololeveling-builds-test-2026-12-05](sololeveling-builds-test-2026-12-05.md) (branch agent/slotest) and [necro-cell-reconcile-2026-12-05](necro-cell-reconcile-2026-12-05.md).

## 1. The two arms
- ours = `paladin-normal30-v2` (explicit `-build`, the current default).
- hf = `paladin_holyfire_first` (internal/plandata/build-paladin_holyfire_first.json, opt-in by build name, off by default): slotest's `sololeveling_paladin_start` table (build facts of a GPL-3.0 prior-art repository re-written as data, ideas only; provenance and licence note in the table) with ONE change of ours: row clvl 18 strength 5 and vitality 0 (theirs 4 and 1), so strength ends at 48 (the Chain Mail requirement of the T18 kit) and vitality at 80, and no setup write is needed. At clvl 18 it has Holy Fire 6, Might 1, Zeal 4, Charge 1, Resist Fire 5; ours has Might 7, Holy Fire 4, Zeal 4.
- The T10 kit at clvl 16 needs no strength write for either arm (V: `worn_start_ok`).

## 2. Setup (V)
`tools/labmac.sh run ... bossarena -class Paladin -axis level -values L -gear auto -merc on -retreat on -from-town -build TABLE -tag T -seeds ...` (T18 at clvl 18, T10 at clvl 16, crowd of the level, start in town, retreat on, merc on). 12 fresh seeds per arm per cell, registered before the runs in data/seeds/heldout.d/palholy.json (`palholy_arena`, three dated amendments, each before the runs it names). One run per seed; a lab-refused job (rc 75, nothing ran) was resubmitted unchanged. Host is part of the cell: the M1 mini runs a different engine build from the M4 (RUN.txt sha256), so arms are only compared inside one host. Intervals are Clopper-Pearson 95 percent; p is Fisher one-sided for "hf has more kills".

## 3. Result
| cell | host | arm | seeds | kills of 12 | interval |
|---|---|---|---|---|---|
| clvl 18 | M1 | ours | 5000-5011 | 12 | 74-100 |
| clvl 18 | M1 | hf | 5024-5035 | 12 | 74-100 |
| clvl 18 | M4 | ours | 5100-5111 | 10 | 52-98 |
| clvl 18 | M4 | ours, A/A | 5124-5135 | 12 | 74-100 |
| clvl 18 | M4 | hf | 5112-5123 | 11 | 62-100 |
| clvl 16 | M4 | ours | 5140-5151 | 4 | 10-65 |
| clvl 16 | M4 | ours, A/A | 5170-5181 | 2 | 2-48 |
| clvl 16 | M4 | hf | 5152-5163 | 8 | 35-90 |
| clvl 16 | M1 | ours | 5040-5051 | 1 | 0-38 |
| clvl 16 | M1 | hf | 5052-5063 | 9 | 43-95 |

- clvl 18: a ceiling. Both arms kill 22 to 24 of 24 across the two hosts; M4 hf 11 against ours 10 and A/A 12 (p = 0.5): no difference. (Slotest's 6 of 8 for ours on older code is not reproduced: the A/A here is 12 of 12 on the current tree.)
- clvl 16, M4: hf 8 against ours 4 (p = 0.11) and A/A 2 (p = 0.018); the A/A pair differs by 2 kills, the arm gap is 4 to 6. Pooled ours 6 of 24 against hf 8 of 12: p = 0.020.
- clvl 16, M1: hf 9 against ours 1 (p = 0.0014).
- Deaths: no run of any arm was lost to the boss by power. Over the red runs of the clvl 16 cells d2why -attempts classes the attempts as void/harness (cancelled by the runner at the end, no decisive fight) 22 and 31 for ours and A/A against 3 for hf on the M4, behaviour/left_route 4 and 1 against 0; a few reds carry one death in the bot summary (ours 1, A/A 3) and the hero is alive in town at the end of the rest. Reds are runs where the kill did not happen inside the budget (I: ours at clvl 16 has Might 5 to 7 and Holy Fire 1 to 3 and does not kill fast enough or the merc dies; S: the merc is gone at the end in 17 of 29 red ours runs (M4 and M1, A/A included) against 0 of 7 red hf runs, U as a cause).

## 4. Reading (I)
Holy Fire first beats ours beyond A/A noise at clvl 16 (M4 and M1, same direction, the M1 gap is large), and ties it at clvl 18 where the cell is a ceiling for both. The pre-registered rule (hf above ours and outside the A/A spread: gap above the A/A difference, p below 0.1 against the pooled ours) is met at clvl 16 only. A clvl 16 arena is a harder hero (T10 kit); the benefit shows where Might-first is weak. Not shown: clvl 14 and below, other bosses, earned play (fewer potions or kits), and any effect on leveling speed (the table spends points on Resist Fire as filler: 5 by clvl 18, which our own analysis calls a poor spend, U).

## 5. Proposal for the coordinator
Consider `paladin_holyfire_first` as the Paladin default row. It is data only and OFF by default (selectable as `-build paladin_holyfire_first`); nothing in a default path changed. Before adopting: an earned-leveling comparison (time to clvl 16 and 18, deaths on the way), a clvl 14 cell, and the Resist Fire spend (the table-derived filler; a row with Holy Fire and Zeal first and no Resist Fire is the cheap next variant, card holyfirst TASK-1903). Not done here: that earned run, the Windows PC lab (every slot busy or the owner guard said no during the whole session).

## 6. Not done and caveats
- The M1 and M4 cells differ in engine; no cross-host pooling was done.
- Seeds are per-run samples: the same seed twice on the same code gave different outcomes in the necromancer reruns (see the companion doc), so a seed number is not a replay.
- The M1 A/A at clvl 18 (seeds 5012 to 5023) was registered and not run (replaced by the M4 A/A); seeds 5012-5023 are unused.
