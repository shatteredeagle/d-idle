# Paladin quests, long budget (3000 virtual minutes), seeds 13 and 11, 2026-12-02 (card palproof5)

> status: two seeds finished, both full 3000 virtual minutes (not cut by wall time). Tags: V = read from the run's result JSON and bot log on the worker host (`d2d-lab/palproof5`), U = unverified. Follows [paladin-quests-proof-2026-12-02.md](paladin-quests-proof-2026-12-02.md) (1200 minutes).

## 1. Setup (V)

Row `loadout.paladin-quests-long-fresh`: copy of `loadout.paladin-quests-fresh` with `budget.virtual_min` 3000 and `wall_min` 420, tier T4 in tiers.json, golden regenerated (`go run ./cmd/d2scenario setup-golden -write`). Run through `tools/provingground/run.sh -id loadout.paladin-quests-long-fresh -class Paladin -seed N -parallel 1`, started with `tools/agentrun.sh palproof5 --ttl 57600` (agentrun ttl runs are not under the 60-minute `tools/live.sh --bg` limit; no game instance used), nice 19, seed 13 then seed 11, load 14.7 and 8.3 at launch. Wall 10583 s (2.9 h) and 10161 s (2.8 h), faster than the 1.5 to 2 h per 1200 minutes estimate. Writes after start: 0 and 0 (`no_writes` ok, cheats file holds only the runstart marker).
Assert changes (V): the Blood Raven assert now matches the real line `quest board: (handed in|auto-finish) sisters_burial_grounds/blood_raven` (the claim is done by the board, which logs `quest board: ...`; `quest claimed` is printed only by the leveler for the Den; passes on both seeds). On this long row only: the Holy Shield assert is dropped (the plan `paladin-normal30-v2` has no Holy Shield point at all; it is in `paladin_hammerdin_zeal_endgame90`) and the at-most-2-deaths assert is dropped (log_line cannot express 0 to 2; an unset min means 1, and seed 11 died 0 times). The Sisters fix is also applied to the two sorceress mirror rows.

## 2. Results (V)

| field | seed 13 | seed 11 |
|---|---|---|
| clvl at min 500 / 1000 / 1500 / 2000 / 2500 / 3000 | 16 / 20 / 21 / 22 / 22 / 23 | 16 / 20 / 21 / 22 / 23 / 23 |
| first minute at clvl 20 / 23 | 909 / 2521 | 904 / 2499 |
| first minute at clvl 25 / 28 / 30 | never | never |
| deaths | 1 (min 133, clvl 8, area 4, Carver) | 0 |
| Rogue: deaths / revive-cap skips / alive share of sightings | 22 / 47 / about 92 % | 28 / 6 / about 98 % |
| Blessed Hammer, Concentration (first minute) | both from 2520, 2236 hammer kills | both from 2498, 2059 hammer kills |
| Holy Shield | not in the plan | not in the plan |
| Charge | 0 lines | 0 lines |
| areas reached | 1 to 36 (all Act 1) | 1 to 36 |
| asserts | 13 of 15 ok (RED: Holy Shield, Charge) | 12 of 15 ok (RED: Holy Shield, Charge, deaths min 1) |
| potions in belt+pack | median 4, max 4, 40 minutes at 0 | median 4, max 4, 45 minutes at 0 |
| stash gold at end | about 161000 | about 99000 |

## 3. Reading (V unless marked)

- The long budget does what the 1200 row could not: Blessed Hammer and Concentration fire as soon as clvl 23 is reached (minute 2520 and 2498) and kill thousands of monsters. Pace: clvl 20 near minute 905, clvl 21 near 1160 to 1210, clvl 23 near minute 2500. That is far below the pace floor curve of the diagnosis (clvl 24 by minute 1100): clvl 20 to 23 takes 1600 minutes and nobody reaches clvl 25 in 3000.
- The hero never leaves Act 1 (highest area 36, no Act 2, no Andariel).
- Potions: the belt stays 4 Minor Healing Potions (one Rejuvenation) at clvl 23 while 99000 to 161000 gold sits in the stash (gold is hoarded, not spent on potions or gear: U for the cause).
- Rogue: dies 22 to 28 times but is alive 92 to 98 percent of the time; revive cap skips fell to 6 and 47.
- Charge is in the plan (F5 from clvl 12) but the bot does not use it (the plan tags say so): a bot gap, not a pace issue.

## 4. Verdict

Solid? No. The loop is stable (2 of 2 seeds 3000 minutes, 0 and 1 deaths, 0 writes), but progression stalls at clvl 22 to 23 and Act 1 for 1500+ minutes, the late skills only appear in the last 500 minutes, and the row cannot be green (Charge unused). Next lever: leave Act 1 (Act 2 progression, U on the clvl to leave at) and spend the hoarded gold (potion tier, gear); a clvl 20 to 23 plateau of 1600 minutes in the same 33 to 36 areas is the pace problem, not the merc.
