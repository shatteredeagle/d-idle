# Earned Paladin to Andariel, held-out seeds 411-413, 2026-12-04 (card earnedpal)

> status: INFORMATIONAL. Stopped early by the owner (decision 2026-12-04: unkitted earned runs are never quality gates; their lab slots go to the staged-tier chains). Not a gate, not a pass count. Seeds registered before the runs in data/seeds/heldout.json (`earned_paladin`, status stays pending). Tags: V = read from the bot logs, board snapshots and cheats files of the run (`<lab dir>/earnedpal/out` on the worker host). Follows [earned-paladin-andariel-accel-2026-12-03.md](earned-paladin-andariel-accel-2026-12-03.md).

## 1. Setup (V)
- Scratch row `loadout.earnedpal` (copy of `loadout.paladin-andariel-board`: fresh Paladin, `quests.board` 1, board-taps for `den_of_evil,sisters_burial_grounds,act1_done`, goal reach:30, `boss.retreat` default), budget 8000 virtual / 480 wall minutes, asserts reduced to `no_writes` and `boss_killed`. Seeds 411, 412, 413 in one `run.sh -parallel 3` at nice 19; bot at origin/main b7a287a0a; lab d2d `rebase-20261130-d7e6d776`. No tier, no clone, no setup verb. EARNED label; `writes after start: 0` (cheats file holds only the runstart line, V).
- Pace was far below the earlier run (about 1 to 4 game minutes per wall minute, load 28 to 35 on the worker host shared with the Sorceress earned runs); the runs were stopped after about 5 h wall.

## 2. Result per seed (stopped, INFORMATIONAL)
| seed | game min | clvl | deaths | potions used (last log line) | areas reached | what stopped it |
|---|---|---|---|---|---|---|
| 411 | 1188 | 20 | 1 | 8 | Catacombs 1 to 3 (area 36 max) | owner stop |
| 412 | 1127 | 19 | 0 | 4 | Catacombs 1 to 3 (area 36 max) | owner stop |
| 413 | 759 | 17 | 1 | 4 | Catacombs 1 (area 33 max) | owner stop |

Andariel was NOT reached and NOT killed on any seed (V: no `combat kill` of Andariel, no area 37 (Catacombs 4) visit, no Act 2 entry). Verdict per seed: not reached, no kill. Leveler-path kill: no evidence, the leveler stayed in Catacombs 1 to 3 (Catacombs 1 on 413) plus Tower Cellars and never entered Catacombs 4 (V: no minute line with area 37). The Sorceress finding (leveler cleared Catacombs 4 at clvl 18) was not reproduced by the Paladin leveler within these runs (clvl 17 to 20; U whether more time would).

## 3. Quest splits (V, last board snapshot and split captures)
- Den of Evil: done on all three (capture at game minute 40 / 51 / 16 for 411 / 412 / 413, clvl 5 / 6 / 4).
- Blood Raven: 412 done (minute 78, clvl 8), 413 done (minute 85, clvl 8); 411 `blocked gave_up` in the last snapshot.
- Cain (`scroll` chunk): stayed `ready`, never started, on all three, as in the 2026-12-03 run. Smith (`malus`): `ready`, never started. Countess: `ready`, never started. Andariel chunk (`sisters_to_the_slaughter`): `available` throughout.
- Cain stayed unstarted although the Cain hand-in hold fix is on main: the first chunk (`scroll`) itself never starts; worth a card (diagnosis only, nothing was changed).

## 4. Act gate (V)
`act gate unmet: the board holds the boss back` repeated (411: 153 lines, 412: 207, 413: 117 at the stop). Last line on every seed: `gate_torso: have no body armour on`. Earlier lines also carried `gate_potions: carry 3 healing potions of the 6 the boss wants` (411: 76 lines, 412: 103, 413: 58 mention gate_potions). clvl was at or over the gate (15 / 14 with merc) from about game minute 400 to 600, so the torso item (never equipped by design, auto-equip is a later unlock) and the potion count were the only holds. Same plateau as the 2026-12-03 seed 13 run.

## 5. Findings
1. The earned Paladin cannot start Andariel through the board: `gate_torso` is permanent without auto-equip (unchanged since the first earned run).
2. The Cain `scroll` chunk never starts in about 1100 game minutes, so Cain, Smith and the later Act 1 quests stay at `ready`; this limits quest progress to Den and Blood Raven.
3. The leveler path did not reach Catacombs 4 (planner: Catacombs 1 to 3 and Tower Cellars, `catacombs_late` plan); no plain-monster Andariel kill happened for the Paladin.
4. Under shared load the accelerated runs gave only 0.2 to 0.25 game minutes per wall second: three runs plus the Sorceress agent's runs put the box at load 28 to 35.

## 6. Characters
Runner-named `Pgloadoutep411`, `Pgloadoutep412`, `Pgloadoutep413`; registered in docs/probes/test-characters.md. Split snapshots in the cold-dir fallback `splits-cold` (labels EARNED).
