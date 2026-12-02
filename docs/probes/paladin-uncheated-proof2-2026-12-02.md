# Paladin default plan, uncheated proof 2 on main after palroute, 2026-12-02 (card palproof2)

> status: three seeds (11, 12, 13) finished, all RED on the row's asserts; verdict in section 4. Tags: V = read from the run's result JSON or bot log on the worker host (`d2d-lab/palproof2`), S = counted from those V lines by a small script (not committed; line types `minute`, `combat kill`, `combat aura up`, `death report`), U = unverified. Baseline: [paladin-uncheated-proof-2026-12-02.md](paladin-uncheated-proof-2026-12-02.md) (card palproof1), recounted with the same script from `d2d-lab/palproof1`.

## 1. Setup (V)

Same row and invocation as the baseline: row `loadout.paladin-example-fresh` (fresh clvl 1 EARNED Paladin made by the lab d2d, `verbs: null`, plan `paladin-normal30-v2`, class-aware start line `levelerBuild=paladin-normal30-v2`), lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, 1200 virtual minutes, parallel 1, nice 19, one run at a time, each through `tools/agentrun.sh palproof2` (ttl above the wall cap), no game instance, no OOG tooling.
`PG_DIR=<lab>/palproof2/w PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab>/data D2D_AGENT=palproof2 nice -n 19 tools/provingground/run.sh -id loadout.paladin-example-fresh -class Paladin -seed N -parallel 1 -out <lab>/palproof2/sN`.
Bot commit `e5b051641` (main after the palroute merge, clean tree; it carries Hammer band from clvl 23, Holy Fire in place of Smite/Charge, belt mana columns from clvl 23, Catacombs 1 and Cathedral in the late windows, cellar exit 22). Started 07:37 (seed 11), 09:28 (seed 12), 12:12 EST (seed 13). The worker host load average was 15 to 21 from other lab work during seeds 12 and 13 (wall time 9808 s for seed 12 against 6673 and 6644 s); `tools/capacity.sh` was not used. Load only changes wall time, not the virtual clock. No run was cut: all three reached 1200 of 1200 virtual minutes.

## 2. Per seed (V from result JSON and bot log; counts S)

| field | seed 11 | seed 12 | seed 13 |
|---|---|---|---|
| status, vmin, wall | RED, 1200, 6673 s | RED, 1200, 9808 s | RED, 1200, 6644 s |
| writes after start | 0 | 0 | 0 |
| clvl at minute 500 / 800 / end | 16 / 17 / 19 | 15 / 17 / 17 | 16 / 18 / 20 |
| first minute at clvl 10 / 15 / 17 / 19 | 138 / 373 / 617 / 1092 | 135 / 442 / 773 / never | 144 / 398 / 631 / 938 |
| xp at the end | 469,297 | 341,759 | 539,802 |
| deaths (max of `minute.deaths`, no autopsy line) | 0 | 0 | 0 |
| kills by last skill | Zeal 9711, Attack 2936 | Zeal 10338, Attack 3798 | Zeal 10795, Attack 2980 |
| auras up | Might 147, Prayer 90, Holy Fire 143 | Might 115, Prayer 54, Holy Fire 107 | Might 170, Prayer 81, Holy Fire 164 |
| Blessed Hammer kills | 0 | 0 | 0 |
| share of clvl 15+ minutes in areas 4/5/6 | 46.5 % (383 of 823) | 33.6 % (252 of 751) | 50.4 % (403 of 799) |
| other big areas at clvl 15+ (minutes) | 33 (91), 35 (73), 36 (73), 34 (53) | 27 Outer Cloister (270), 28 (47) | 33 (80), 36 (65), 35 (57), 34 (29) |
| potions used (end) | 774 | 710 | 848 |
| belt at minute 800 | Light Healing x2, Light Mana x1, Minor Healing x2 | Minor Healing x2, Light Healing, Light Mana | Light Mana, Minor Healing, Rejuvenation |
| restarts at the end | 28 | 15 | 28 |

Failed asserts, identical on all three seeds: `combat kill ... last_skill=Blessed Hammer`, `combat aura up ... skill=Concentration`, `combat buff ... skill=Holy Shield`, `combat move ... skill=Charge` (V). Passed: `no_writes`, plan selected, Attack, Might, Prayer.
Highest clvl reached is 20, so the Hammer band (clvl 23 after palroute) was never entered; "Hammer after clvl 23" cannot be judged on this budget.

## 3. Against the baseline (palproof1, same script on its logs)

| metric | baseline 11 / 12 / 13 | now 11 / 12 / 13 |
|---|---|---|
| clvl at end | 18 / 17 / 19 | 19 / 17 / 20 |
| first minute at clvl 15 | 453 / 548 / 446 | 373 / 442 / 398 |
| first minute at clvl 17 | 802 / 1129 / 657 | 617 / 773 / 631 |
| first minute at clvl 19 | never / never / 1024 | 1092 / never / 938 |
| clvl at minute 800 | 16 / 16 / 18 | 17 / 17 / 18 |
| deaths | 1 / 1 / 0 | 0 / 0 / 0 |
| 4/5/6 share of clvl 15+ minutes | 63.3 / 35.7 / 49.4 % | 46.5 / 33.6 / 50.4 % |
| Holy Fire aura lines | 81 / 19 / 103 (kill lines, baseline doc) | 143 / 107 / 164 |
| writes after start | 0 / 0 / 0 | 0 / 0 / 0 |

(The baseline doc says 49 / 36 percent for the two seeds the diagnosis used; with this script the baseline seed 12 is 35.7 and seed 13 is 49.4, seed 11 is 63.3.)

## 4. Flip criteria and verdict

From paladin-pace-diagnosis-2026-12-02 (candidate 1, test seeds 13 and 12):
- Share of clvl 15+ minutes in areas 4/5/6 at most 20 percent: NOT met (46.5 / 33.6 / 50.4 percent; no seed under 33). The fall-through to the Act 1 fields is unchanged.
- clvl 19 by minute 800 on seed 13 (baseline 1024): NOT met (clvl 18 at 800, clvl 19 at 938, so 86 minutes earlier than the baseline but 138 late).
- Deaths at most 2: met (0 / 0 / 0; baseline 1 / 1 / 0).
- Writes after start 0: met (all three).

Better or not: better, modestly. Every seed reaches clvl 15 and clvl 17 earlier (clvl 15 by 48 to 106 minutes, clvl 17 by 26 to 356 minutes), end clvl is equal or one higher (19 / 17 / 20 against 18 / 17 / 19), deaths fell from 2 to 0, Holy Fire aura lines are higher (counts not strictly comparable: the baseline doc counted kill or aura lines). The diagnosed cause is not fixed: the late Catacombs windows added areas 33 to 36 to seeds 11 and 13, yet 47 to 50 percent of clvl 15+ minutes still fall through to areas 4/5/6 on those seeds; seed 12 spends 270 minutes in the Outer Cloister instead and never passes clvl 17.
Solid or not: NOT solid. 0 of 3 uncheated zero-write seeds are green on the row's asserts (promotion needs 2 of 3): Blessed Hammer, Concentration, Holy Shield and Charge fail on all three, and the hero never gets near clvl 23 within 1200 minutes. Next lever remains the fall-through route (U on mechanism; diagnosis section on the cleared-state reset), then a longer budget; more seeds of this row add nothing.

## 5. Cleanup (V)

Three runs started through `tools/agentrun.sh palproof2`, all exited; `tools/agentreap.sh palproof2` reports nothing registered; `tools/jobs.sh` shows no job of this card. No game instance was used.
