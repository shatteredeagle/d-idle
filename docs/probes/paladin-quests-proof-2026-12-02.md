# Paladin with quest taps and the free Rogue, uncheated proof seeds, 2026-12-02 (card palproof3)

> status: three seeds (11, 12, 13) finished, all RED; verdict in section 4. Tags: V = read from the run's result JSON, bot log, tap log or ledger on the worker host (`d2d-lab/palproof3`), U = unverified. Baseline: [paladin-uncheated-proof-2026-12-02.md](paladin-uncheated-proof-2026-12-02.md) (same hero and plan without the quest taps).

## 1. Setup (V)

Row `loadout.paladin-quests-fresh` (queue #1979, card palboard, merged to main before the runs): fresh clvl 1 EARNED Paladin made by the lab d2d, default plan `paladin-normal30-v2`, a tap driver that starts and hands in Den of Evil and Sisters' Burial Grounds (Blood Raven) over the board API, the free act 1 Rogue claimed from clvl 8 to 11. No live game instance and no OOG tooling (Proving Ground path, hidden lab d2d slot). Bot commit `6d7e261c7` (seed 11) and `ff2688d45` (seeds 12, 13; the second is the same tree plus this card file), d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, lockstep clock, nice 19, parallel 1, one seed at a time, started through `tools/agentrun.sh palproof3`:
`PG_DIR=<lab>/palproof3/w PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab>/data D2D_AGENT=palproof3 nice -n 19 tools/provingground/run.sh -id loadout.paladin-quests-fresh -class Paladin -seed N -parallel 1 -out <lab>/palproof3/sN`.
Window: load average 11 to 17 (another Paladin proof ran beside, `tools/capacity.sh` skipped). All three ran the full 1200 virtual minutes, none cut by wall time (wall 6086 / 7276 / 5941 s). Writes after start: 0 / 0 / 0 (`no_writes` assert ok, cheats file holds only the runstart marker).

## 2. Results per seed (V)

| field | seed 11 | seed 12 | seed 13 | baseline 11 / 12 / 13 |
|---|---|---|---|---|
| clvl at end (min 1200) | 20 | 17 | 20 | 18 / 17 / 19 |
| clvl at min 500 / 800 / 1200 | 16 / 19 / 20 | 15 / 16 / 17 | 16 / 19 / 20 | not in the baseline doc |
| first minute at clvl 10 | 154 | 121 | 121 | 138 / 135 / 144 |
| first minute at clvl 15 | 393 | 460 | 405 | - / 548 / - |
| first minute at clvl 17 | 510 | 841 | 562 | 802 / 1129 / 657 |
| first minute at clvl 19 | 748 | never | 763 | never / never / 1024 |
| deaths of the hero | 1 (min 333, clvl 13, area 28) | 1 (min 851, clvl 17, area 28) | 1 (min 452, clvl 15, area 35) | 1 / 1 / 0 |
| Attack / Zeal kills | 2980 / 8075 | 2927 / 8370 | 2908 / 9517 | 3829 / 10354, 5061 / 8269, 3248 / 10441 |
| aura-up lines Might / Prayer / Holy Fire | 178 / 66 / 167 | 64 / 20 / 62 | 177 / 74 / 167 | - |
| Blessed Hammer, Concentration, Holy Shield, Charge | 0 | 0 | 0 | 0 |
| minutes at clvl 15+ | 803 | 733 | 790 | - |
| of those in areas 4, 5, 6 | 95 (11.8 %) | 94 (12.8 %) | 179 (22.7 %) | not in the baseline doc |
| minutes at clvl 15+ in 33 to 36 (11, 13) / 27, 28 (12) | 539 | 446 | 415 | areas to 36 (about 100 min each at 33 to 36) |

Quest and merc lines (V, bot log and tap log):

| field | seed 11 | seed 12 | seed 13 |
|---|---|---|---|
| Den of Evil: tap start, claimed | min 0, claimed at min 30 | min 0, auto-finished at min 30 | min 0, handin tap at min 41 (claimed) |
| Blood Raven tap start (tap log time against the claim line) | about min 99 (wall 5070 s) | about min 68 | about min 90 |
| free Rogue claim (clvl) | min 100 (clvl 8) | min 69 (clvl 8) | min 91 (clvl 8) |
| merc deaths / revives | 28 / 28 | 22 / 21 | 19 / 19 |
| zone entries since claim, merc alive | 639 of 1033 (61.9 %) | 316 of 702 (45.0 %) | 806 of 931 (86.6 %) |
| "revive skipped (revive cap)" lines | 67 | 56 | 22 |

Potions and belt (V, `minute` lines): potions in belt+pack median 5 / 6 / 4 (max 8 / 8 / 6), minutes with 0 potions 16 / 12 / 14 of about 1195. The last belt of every seed is mostly Minor Healing Potions with 2 to 3 mana potions: the potion tier does not follow the clvl 17 to 20 hero (no Greater or Super potions).

## 3. Comparison with the baseline

- Pace: clvl 17 comes earlier on all three seeds (510 / 841 / 562 against 802 / 1129 / 657, i.e. 292, 288 and 95 minutes earlier); seeds 11 and 13 reach clvl 19 at minute 748 and 763 and end at clvl 20 (baseline 18 and 19). Seed 12 ends where the baseline seed 12 ended (clvl 17). Nobody reaches clvl 21, where Blessed Hammer is learned.
- Deaths: 1 / 1 / 1 against 1 / 1 / 0, same range.
- Skills: the same loop (Attack, Zeal, Might, Prayer, Holy Fire) is all that is cast; the clvl 15+ time is spent mostly deep (539 / 446 / 415 minutes in areas 33 to 36 or 27 and 28).
- Merc: claimed on 3 of 3 seeds between minute 69 and 100 (clvl 8), the Rogue dies often (19 to 28 times in about 1100 minutes) and the revive is blocked for many minutes by the revive cap (price 750 to 900 gold against "need" 800 to 950); alive share of zone entries 45 to 87 percent, lowest on seed 12, which is also the slowest seed.

## 4. Verdict

Quests plus the free Rogue change the picture a little: faster to clvl 17 by 95 to 290 minutes and two seeds at clvl 20, no more deaths than before. They do not change the shape: the hero still stalls at clvl 16 to 20 inside 1200 minutes, never reaches clvl 21, and 0 of 3 uncheated zero-write seeds are green (9 of 14 asserts pass on each seed; promotion needs 2 of 3). The failed asserts are the same on all three seeds: Blessed Hammer, Concentration, Holy Shield and Charge (plan skills at clvl 21 and later, or no driver, as in the baseline), and `quest claimed ... quest=sisters_burial_grounds` (0 lines). The last one is probably a row assert problem, not a bot failure (U): the Rogue claim itself succeeded on 3 of 3 (`merc: claimed free rogue`, `claim verified`), but the log never prints a `quest claimed` line for Blood Raven; the board logged `auto-finish sisters_burial_grounds/blood_raven: the quest reads done` (seed 11) and seed 12 got a `handin blood_raven` 202 awaiting_handin tap. The tap driver itself worked: Den of Evil and Blood Raven started on 3 of 3 (first tap at minute 0; the Blood Raven tap was refused with "readiness too_hard" in the tap log until the level allowed it, then started a minute or so before the Rogue claim).

Build solid? No: not for the full Normal-to-30 plan (0 of 3 green) and not as a promotion candidate of this row until the Sisters assert is fixed and the late-skill asserts are moved to a longer budget row. The core loop and the quest and merc path work uncheated with 0 writes on 3 of 3. Next levers: the merc revive cap (price above `need` blocks revives for 20 to 60 minutes per death) and the clvl 17 to 21 pace; potion tier follow-up.
