# Paladin default plan, uncheated proof seeds, 2026-12-02 (card palproof1)

> status: seed 12 finished (RED, not promotable); further seeds in section 3. Tags: V = read in the run's result JSON, bot log or run ledger on the worker host (`d2d-lab/palproof1`), U = unverified.

## 1. Setup (V)

Row `loadout.paladin-example-fresh` (fresh clvl 1 EARNED Paladin made by the lab d2d, `verbs: null`, default plan `paladin-normal30-v2`; the shipped example, not the cheated late clone). No live game instance is involved: the Proving Ground path runs the bot against a hidden lab d2d slot, so no instance was started and the OOG tooling was not used (the hero is created by the lab d2d, as in paladin-proof-2026-11-29). Bot commit `4c7b93c49` (clean), d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, lockstep clock, nice 19, parallel 1, started under `tools/agentrun.sh palproof1`.
`PG_DIR=<lab>/palproof1/w PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab>/data D2D_AGENT=palproof1 nice -n 19 tools/provingground/run.sh -id loadout.paladin-example-fresh -class Paladin -seed 12 -parallel 1 -out <lab>/palproof1/s12`.
Window: started 00:27 EST (inside 23:00 to 07:00), load average 9 to 16 from other lab work, idle CPU about 50 percent; `tools/capacity.sh` hung and was skipped (checked load by hand).

## 2. Seed 12 (V)

Ran to the full budget: 1200 virtual minutes, wall 6210 s (104 min), not cut. Status RED, rc 3. Writes after start: 0 (`no_writes` assert ok; cheats file holds only the runstart marker). Reason of the RED: no `combat kill ... last_skill=Blessed Hammer` line (plan learns it at clvl 21).

| field | seed 12 |
|---|---|
| clvl reached | 17 (xp 281,425) |
| deaths | 1 (minute 884, clvl 16, area 28 Barracks) |
| areas visited (minutes) | 1 (104), 2, 3 (92), 4 (148), 5 (151), 6 (112), 9 (114), 10 (77), 13, 20 to 23, 26, 27 (266), 28 (33) |
| first minute at clvl | 5: 26, 8: 84, 10: 135, 12: 250, 13: 350, 14: 447, 15: 548, 16: 787, 17: 1129 |
| minutes per level | about 10 to 30 up to clvl 10, 55 to 100 at 11 to 15, 239 for 15 to 16, 342 for 16 to 17 |
| skills (kill or aura lines) | Attack 5061, Zeal 8269 (from clvl 11), Might 53, Prayer 45, Holy Fire 19 (from clvl 16); Blessed Hammer, Concentration, Thorns, Holy Shield, Charge 0 |

clvl 30 (the Normal plan target) was not reached; the hero stalled at clvl 16 to 17 from minute 787.

## 2b. Seed 11 (V)

1200 virtual minutes, wall 7555 s, not cut, RED, writes after start 0. (A first launch of seed 11 died at once when my own `timeout` wrapper killed it; it was restarted clean and is the only seed-11 run.) clvl 18 (xp 388,568), 1 death (minute 1160, clvl 18, area 1 after a return to town). First minute at clvl 10: 138, 12: 220, 14: 353, 16: 614, 17: 802, 18: 1023 (about 160 to 220 min per level from clvl 15). Areas include 27 to 36 (Catacombs and deeper, 33 to 36 for about 100 min). Skills: Attack 3829, Zeal 10354 (from clvl 11), Might 125, Prayer 91, Holy Fire 81 (from clvl 16); Blessed Hammer, Concentration, Thorns, Holy Shield, Charge 0.

## 3. Comparison

- Earlier uncheated Paladin seeds (paladin-proof-2026-11-29, same row, older build): seeds 11/12/13 reached clvl 17/14/18, deaths 0/1/0, all RED on the same skills. This seed (17, 1 death) sits inside that range: no improvement in pace, the plateau at clvl 16 to 18 within 1200 min is unchanged.
- Sorceress rerun3 (sorceress-rerun3-2026-12-01, seed 12): clvl 17 at minute 1595 of 1677, 1 death, RED. The Paladin reaches clvl 17 at minute 1129, so it is faster than the Sorceress by about 470 min to the same level, but both are RED and both far from clvl 30.

## 4. Verdict

NOT solid. One seed is one data point and it is RED: clvl 17 of 30, Blessed Hammer, Concentration and Holy Shield unreachable in the budget, Thorns and Charge never learned by the plan. Promotion needs 2 of 3 uncheated zero-write seeds green; seed 12 does not count toward it. Zeal/Might/Prayer/Holy Fire are attributed again (same as the earlier doc).
