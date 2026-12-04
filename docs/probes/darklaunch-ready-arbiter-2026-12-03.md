# Are the arbiter control switches ready to be default-on? (card readyarb, 2026-12-03)

> status: current. TEST AND REPORT only: no default was changed. Tags: V = read this run from logs, results.json and the cheats files; S = derived; U = not shown. All runs are lab runs (lockstep d2d, hidden slots, nice 19), label EARNED, `writes after start: 0` (V: each `cheats.jsonl` holds only the `runstart` line; the incident rows are CHEATED by their setup and count as mechanics only). Seeds 320 to 325 are exploratory (not the held-out register); only seed 320 was run.

## 1. Verdict per family (mask bit)

| family (bit) | offline replay | incident rows (lockstep, seed 1) | A/B earned, clvl 1 to 11/12, seed 320 | verdict | mask |
|---|---|---|---|---|---|
| survive (1) | pass: hard hits chain 2, arbiter 0 | m3 4/6 green, off 3/6 | m3 vs off: no hard hit, Paladin 0 vs 1 deaths, Sorceress 1 vs 0 | NOT PROVEN (no regression a drill can show, no gain either; one seed) | 1 |
| player (2) | NO CASES (no outcome rows, `Judge` lists no family); the watch-page orders never occur in a bot-only run | same | same | NOT TESTABLE offline or in a bot-only lockstep run | 2 |
| chores (4) + claim (8) | pass (chores 5 cases, claim 1) | m15 2/6 green | m15 Sorceress: 3 deaths, two with `BUG: 2 healing potions in the belt and none drunk` (autopsy, V); off 0 deaths | FAIL (Sorceress) | 15 |
| goldfarm (16), recovery (32), quest (64), level (128) | pass (goldfarm 2, recovery 3, quest 2, level 1 cases) | m255 1/6 green | m255 is byte-identical to m15 in deaths, potions, kills, gold (Paladin and Sorceress): bits 16 to 255 changed no action in 200 virtual min | NOT TESTABLE here (their triggers, a gold farm order and a purse recovery, did not occur); inherits FAIL while 15 is in the mask | 255 |
| time to clvl 20 | | | no run reached clvl 20 (see section 4) | NOT TESTABLE | |

Recommendation: do NOT graduate mask 3 or any larger mask on this evidence. KEEP DARK; review_by stays 2026-12-09, graduate_by 2026-12-10 should move to at least 2026-12-17. The only candidate is mask 1 (survive) or 3 (survive+player), after a repeat with at least three seeds per class that reaches clvl 20 and shows 0 `BUG: ... none drunk` autopsies. Masks containing 4 or 8 stay off: the Sorceress deaths under 15 and 255 are the first concrete bug the control path produced here.

## 2. Offline: `d2scenario arbiter-replay` (V)
`go run ./cmd/d2scenario arbiter-replay -strict tools/provingground/arbiter-outcomes/*.json`, exit 0. Verdicts, hard hits chain vs arbiter: survive 2 vs 0, level 1 vs 0, all other families 0 vs 0 hard, soft hits fewer for the arbiter in every family, "no new kind". Families with cases: chores 5, claim 1, goldfarm 2, level 1, quest 2, recovery 3, survive 2. Player has none. These are model verdicts (the monitor is modelled, U for live).

## 3. Lockstep: incident rows, 4 masks (V)
Command: `~/d2d-lab/readyarb/run.sh inc -id readyinc. -parallel 4` = `tools/provingground/run.sh -dir tools/provingground/readyarb -id readyinc. -parallel 4` (3 incident rows of `tools/provingground/incidents/questy-2026-11-25.json` copied per arm with `bot.arbiterControl`/`bot.arbiterFamilies` in `trigger.knobs`, both classes, seed 1, 15 virtual min each; the incident states are Paladin states, so Sorceress rows die in every arm including off). Green rows (6 per arm): off 3, m3 4, m15 2, m255 1. Deaths: off 1 Paladin / 4 Sorceress; m3 0 / 4; m15 1 / 5; m255 2 / 4. Invariant hits (summed): 10 to 12 in every arm, `field-entry-no-kit` 7 to 10; `arbiter-starved` 3 also in the off arm (shadow, always on), so it is not new. One seed per row: S, noise level.

## 4. A/B accelerated earned runs, seed 320 (V)
Rows `ready.off`, `ready.m3`, `ready.m15`, `ready.m255` (`tools/provingground/readyarb/ready.json`): fresh hero, `quests.board` 1 with act 1 taps, `resource.pointsDecisions` 1, goal `reach:20`, budget 200 virtual min (wall about 2 h for 8 runs on 3 to 4 slots; ratio about 2.5 to 3.5 game min per wall min under load 38, so the 1300-min budget I started with was cut after 55 min: it would have needed 7 h a wave). Command: `~/d2d-lab/readyarb/run.sh ab320 -id ready. -seed 320 -parallel 4`; summary `python3 tools/provingground/readyarb/summ.py <out dir>`. Masks: off, m3 = 1+2, m15 = 1+2+4+8, m255 = all. All 8 results GREEN (the only assert is no_writes).

| arm | class | clvl | deaths | potions used | kills | invariant hits (soft) | BUG autopsies |
|---|---|---|---|---|---|---|---|
| off | Paladin | 11 | 1 | 124 | 2290 | 3 (stuck-in-pack 1, town-thrash 2) | 0 |
| m3 | Paladin | 11 | 0 | 130 | 2272 | 10 (town-thrash 8, stuck 1, field-entry-hurt 1) | 0 |
| m15 | Paladin | 11 | 0 | 104 | 2251 | 0 | 0 |
| m255 | Paladin | 11 | 0 | 104 | 2251 | 0 | 0 |
| off | Sorceress | 12 | 0 | 219 | 2377 | 36 (field-entry-no-kit 20, town-thrash 14, stuck 1, fight-stall 1) | 0 |
| m3 | Sorceress | 12 | 1 | 227 | 2361 | 32 | 0 |
| m15 | Sorceress | 11 | 3 | 178 | 2158 | 33 (+ arbiter-starved 1) | 2 |
| m255 | Sorceress | 11 | 3 | 178 | 2158 | 32 | 2 |

Hard invariants (cmd/d2scenario/invariants.json): 0 hits in all 8 runs. Time to clvl 20: NOT TESTABLE (budget; all runs ended at clvl 11 or 12 at game minute 200). The earlier 1300-min start gave the same picture (m15 Sorceress had its first death at game minute about 20, V in `out-ab320-aborted`).
The m15 Sorceress deaths: Stony Field (Carver, twice, 21 s after leaving town with 2 healing potions in the belt) and Cave Level 1 (Dark Ranger), autopsy "BUG: 2 healing potions in the belt and none drunk in the last minute". The `potion-not-drunk` hard invariant did NOT fire for them (its threshold differs from the autopsy rule), so the monitor would not auto-revert this: a gap worth a card (S).

## 5. Old chain fall-back (V code, internal/bot/arbiter_control.go)
`runGoalControlled` takes the arbiter decision first; a family under control whose hook acts wins; if the arbiter chooses nothing, panics, or the controlled hook declines (`Decline`, back-off at most `arbiter.DeclineMax`), the unchanged chain `runGoal` runs the same tick. Quest and level bits only veto the quest step (`arbHoldsQuest`). Bits 4 to 8 therefore change behaviour only when the hook acts, which matches m15 differing from m3 and m255 equal to m15.

## 6. Risks and what is missing
- ONE seed per cell (320), clvl 11/12 not 20, no Necromancer or other class; deaths 0 to 3 are within what seed noise can do, except the "none drunk" autopsies, which are a defect pattern, not noise (S).
- Lab and lockstep only; the incident rows are CHEATED setups; the live 24 h watch of the enable criteria was not run (no live game used).
- Run was shared with other agents' slots (3 to 4 of the slots), so wall times are not a speed measure.
- Needs before graduation: 3+ seeds (320 to 325) x 2 classes, a budget of about 900 virtual min per run (about 5 h a wave at today's load, so run it in the 23:00 to 07:00 window), a fix or an explanation for the m15 Sorceress deaths, then the 24 h watch.

## 7. Reproduce
Scratch rows are in `tools/provingground/readyarb/` (`ready.json`, `readyinc.json`); the wrapper sets `PG_DIR`, `PG_D2D_BIN` (lab d2d `rebase-20261130-d7e6d776`), `PG_DATA`, `D2D_AGENT` and runs `nice -n 19 tools/provingground/run.sh -dir tools/provingground/readyarb -out <dir> ...` through `tools/agentrun.sh readyarb`. Bot at the branch base `5eb6fd74c` plus docs only.
