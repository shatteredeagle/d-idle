# Official held-out Andariel check, Paladin, seeds 101 / 102 / 103 (card pallheld, 2026-12-03)

> status: current. Tags: V = read this run from the bot logs, cheats files and taps logs of the run (the lab out dir on the worker host), S = derived, U = not shown. Seeds fixed by the user on 2026-12-03 (popup); never run before this check; nothing was tuned on them. Label SETUP-EQUIPPED (fixed tier kit written before the start through the ledger, zero writes after the start, levels, quests and the kill earned by the bot), accelerated lockstep lab d2d, Proving Ground slots, hidden/lab only. Pass rule: Andariel killed on 2 of 3.
> status (2026-12-04, testing methodology review, owner decisions in [variable-control](../process/variable-control.md)): hand-judged on a clvl 20 clone with 294 k gold (the gate is clvl 15), agent-branch code and the lab engine, no runner verdict; it supports only that the board and the fight work from that state, not a pass of the release rule (findings 2, 3). Review: [testing-methodology-review-2026-12-04](../research/testing-methodology-review-2026-12-04.md).

## 1. Verdict: PASS, 2 of 3 (V)
| seed | Andariel | hero | Act 2 | writes after start |
|---|---|---|---|---|
| 101 | KILLED (`boss run killed=true`, `lifePct 0 mode 12`) | alive, 0 deaths | `Entered Lut Gholein` 0.03 s after the split | 0 |
| 102 | KILLED | alive, 0 deaths | `Entered Lut Gholein` | 0 |
| 103 | NOT attempted (parked before the catacombs) | alive, 0 deaths | no | 0 |

`writes after start: 0` for all three: each cheats file has 20 lines (clearinv, 7 gear give+equip, 4 kit gives, `runstart`) and the last line is `runstart` (V).

## 2. Setup (identical to the exploratory seed-13 run of andyfix2, only the id and the seeds differ)
- Scratch row `loadout.pallheld-t18` (copy of `loadout.andyfix2-t18`, repo rows unchanged): `pre.from_save pal-canary-clvl20` (played clone, clvl 20: Den, Cain, Blood Raven, Countess done) + `pre.gear_tier Paladin/T18` (3 antidotes and 1 portal scroll from the tier kit), `hero_profile banked`, `goals reach:30`, `quests.board 1`, taps den, burial, act1_done (NO boss tap: the board starts Andariel), `boss.retreat` at its default, budget 3000 virtual minutes, 240 wall.
- Code: branch `agent/pallheld` = tip of `agent/andyfix2` (7773941c9; andyfix2 was not on origin/main yet). No code or data change between the seeds or after the first start. Lab d2d `rebase-20261130-d7e6d776` (same as seed 13).
- Command (worker host, one process group, three slots in parallel): `tools/agentrun.sh pallheld --ttl 15000 -- <wrapper script>`, which runs `nice -n 19 tools/provingground/run.sh -dir <scratch> -id loadout.pallheld-t18 -class Paladin -parallel 3 -out <dir>` (seeds 101, 102, 103 from the row matrix). Capacity check beforehand: about 50 percent idle at load 9 on 16 cores.
- `bot.saveAtSplit` default ON: `saved=true` on every non-pre split (V).

## 3. Per-seed results (V from the `split`, `boss run` and `minute` lines)
| item | 101 | 102 | 103 |
|---|---|---|---|
| auto start (`quest auto-started` sisters_to_the_slaughter/andariel, no tap) | yes | yes | yes, then parked within 2 s |
| boss run | `killed=true`, 59 s, loot 8, phases stage,locate,attack,hazard:adds,loot | `killed=true`, 1 m 39 s, loot 13, 3 attack/adds rounds | none |
| Andariel split | min 24, clvl 20, kills 239, deaths 0, potionsUsed 10, gold 294578, saved=true | min 18, clvl 20, kills 165, deaths 0, potionsUsed 10, gold 295100, saved=true | none |
| time to kill | 95 s wall from `runstart`, 24 game min | 73 s wall, 18 game min | n/a |
| deaths | 0 | 0 | 0 |
| `boss.retreat` triggers | 0 | 0 | 0 (no attempt) |

The four earlier splits (den, cain, blood_raven, countess) are `pre=true` in all three seeds (done in the clone, deltas 0). Split counts for the game minute are game minutes (accelerated, S: 24 game min took under 2 wall min). `d2splits compare` was not run: no `results.json` (the lab runs have a 3000 virtual minute budget and the hero keeps playing after the kill; I stopped them, same as the earlier probes), so the table is read from the logs.

## 4. Seed 103: why it failed (V diagnosis, not fixed)
After `quest auto-started` the first step `quest.sisters_to_slaughter/to-catacombs` could not leave the Outer Cloister: `nav no usable gate from 27 to 28 (exits 0, adjacent 0, pending 2, closedDoors 1 to 3, fullyKnown true, badTTL true)`, `exit to Barracks: nav: no exit to that level: level 28 from 27`. The bot opened one door (`the gate is cut off by a door, opening it`), failed 3 times inside 2 s of wall time and the board parked the chunk (`gave up after 3 tries: needs_attention`). The retry rule waits for +2 levels (docs above; at about 50 xp per game minute at clvl 20 not reachable in the cap), so the hero levelled in Act 1 (clvl 20, xp 580k to 584k over 134 game minutes, 0 deaths, the Outer Cloister reported explored 100). This is a navigation failure on this map seed (no exit from the Outer Cloister to the Barracks found although the level is fully known), NOT a combat, kit or retreat failure: Andariel was never seen. U: the cause inside nav (door state, an exit behind a closed door that the unproven-gate logic skips, or a level link the d2d does not report for this seed); a next step is an offline replay of that level with the nav tracer. Proposal for an owner card: park reason `nav: no exit` should retry on a timer (and from the other side via the waypoint) instead of waiting for levels.

## 5. Notes for the release rule
Two of three held-out seeds killed Andariel with the T18 kit (clvl 20 clone). This is SETUP-EQUIPPED evidence: gear is not earned and the clone is a played clvl 20 hero, so it supports "kills Andariel wearing the fixed T18 kit (setup-equipped)", not "uncheated" or "earned". The Sorceress check is a separate run (not part of this card).
