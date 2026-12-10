# Andariel re-certification, Paladin, fresh held-out seeds 104 / 105 / 106 (card recert, 2026-12-03)

> status: current. Tags: V = read this run from the bot logs, cheats files and taps logs (`<lab dir>/recert/out` on the worker host), S = derived, U = not shown. Seeds 104-106 were committed to `data/seeds/heldout.json` (`paladin_recert`) BEFORE the first run (commit b7c9044ed); 101-103 are retired for the Paladin after navfix (103 was used for tuning). Label SETUP-EQUIPPED (kit-solid Paladin/T18 per docs/process/labels-and-claims.md: fixed tier kit written before the start through the ledger, zero writes after the start, levels, quests and kill earned by the bot), accelerated lockstep lab d2d, Proving Ground slots, hidden/lab only, nice 19. Pass rule: Andariel killed on 2 of 3.
> status (2026-12-04, testing methodology review, owner decisions in [variable-control](../process/variable-control.md)): hand-judged, same clone and engine caveats as the first Paladin check, `d2splits compare` was not run, code on another commit; exploratory, not a pass of the release rule (findings 2, 3, 5). Review: [testing-methodology-review-2026-12-04](../research/testing-methodology-review-2026-12-04.md).

## 1. Verdict: PASS, 2 of 3 (V)
| seed | Andariel | deaths | writes after start | cause of failure |
|---|---|---|---|---|
| 104 | NOT attempted (parked before the catacombs) | 0 | 0 | navigation, see section 4 |
| 105 | KILLED (`boss run killed=true`, 2 m 16 s boss run, loot 14) | 0 | 0 | |
| 106 | KILLED (`killed=true`, 1 m 37 s, loot 13, 3 attack/adds rounds) | 0 | 0 | |

`writes after start: 0` for all three: each cheats file has 20 lines and the last is `runstart` (V).

## 2. Setup (identical to docs/probes/andariel-heldout-paladin-2026-12-03.md; only the id and seeds differ)
Scratch row `loadout.recert-t18` (a copy of `loadout.pallheld-t18`, repo rows unchanged): `pre.from_save pal-canary-clvl20` (played clone, clvl 20) + `pre.gear_tier Paladin/T18`, `hero_profile banked`, `goals reach:30`, `quests.board 1`, taps den, burial, act1_done (no boss tap), `boss.retreat` default, budget 3000 virtual min / 240 wall. Bot = origin/main 7adaaf04d (includes navfix), lab d2d `rebase-20261130-d7e6d776`. Command: `tools/agentrun.sh recert --ttl 15000 -- <wrapper>` running `nice -n 19 tools/provingground/run.sh -dir <scratch> -id loadout.recert-t18 -class Paladin -parallel 3 -out <dir>`. Capacity beforehand: 55 percent idle+nice. No code or data change between the seeds. `bot.saveAtSplit` default ON: `saved=true` on both non-pre splits (V).

## 3. Per-seed (V from `split`, `boss run`, `quest auto-started` lines)
| item | 104 | 105 | 106 |
|---|---|---|---|
| auto start (no tap) | yes, at +26 s, then parked | yes | yes |
| Andariel split | none | min 22, clvl 20, kills 204, deaths 0, potionsUsed 14, gold 293152, saved=true | min 19, clvl 20, kills 207, deaths 0, potionsUsed 14, gold 295215, saved=true |
| time to kill (wall from `runstart`) | n/a (parked after 39 s) | 108 s (22 game min) | 84 s (19 game min) |
| deaths | 0 | 0 | 0 |
| `boss.retreat` triggers | 0 | 0 | 0 |
| Act 2 (`Entered Lut Gholein`) | no | yes (2 lines) | yes |
The four earlier splits are `pre=true` (clone, deltas 0). `d2splits compare` was NOT run: the runs have a 3000 virtual minute budget and I stopped them after the outcomes were read, so there is no `results.json`; tables are read from the bot logs. Accelerated wall time per seed: 84 to 108 s to the kill (all three slots in parallel, whole batch about 2 wall minutes).

## 4. Seed 104: why it failed (V diagnosis, NOT fixed)
The board auto-started Andariel. A pre-start chore `travel to Cathedral` and then the quest step `quest.sisters_to_slaughter/to-catacombs` failed on the same exit: `exit to Jail Level 3: nav: no path: gate to level 31 is on the map but not reachable from {115 75} (cause=cut_off, no way out found)`, three tries within about 2 s of wall time, then `quest board: parked ... gave up after 3 tries: needs_attention` (park reason `no_path`). Earlier levels were passed (Outer Cloister to Barracks to Jail 1 and 2 through many doors, `nav: door used`), so the navfix cured the seed-103 defect (Outer Cloister to Barracks) but this seed shows another cut-off gate, Jail Level 2 to Jail Level 3. Also seen: `nav door interact failed ... interact with unit type 2 (a field object listed by d2dsrc has an id in the NPC range)` and `door used ... target 0 mode -99` on the door at (175,105). Hero stayed alive, 0 deaths, never saw Andariel. U: whether the gate is really behind a door the map reader does not list or a door the bot cannot operate; next step an offline replay of that level with the nav tracer. Same proposal as before: a `no_path` park should retry on a timer.

## 5. Notes for the release rule
Second held-out Paladin set also 2 of 3. SETUP-EQUIPPED evidence only ("kills Andariel wearing the fixed T18 kit, setup-equipped"), not "uncheated" or "earned". Both held-out sets together: 4 kills in 6 seeds; both failures are map-navigation defects, none a combat, kit or retreat failure.
