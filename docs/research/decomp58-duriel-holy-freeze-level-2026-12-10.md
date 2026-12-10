# decomp58: Duriel's Holy Freeze, the level d2d gives it against game.exe (2026-12-10)

> status: REFUTED 2026-12-10 by decomp58c, see docs/research/decomp58c-duriel-hf-verify-2026-12-10.md: game.exe sets Duriel's Holy Freeze level to aip1 (5 / 5 / 6) in his think before the skill start, so d2d's `max(aip1, 1)` is correct. The 1 / 4 / 8 claim, the -30 / -40 / -46 slow and the reach 6 / 9 / 13 below are WRONG (kept for history).

> status: current, 2026-12-10 (card decomp58, Sonnet; docs and `tools/emu/d58_*` only: no game, no Go change, no fork change, nothing pushed or posted). Continues decomp57 (`decomp57-andariel-poison-and-modes-2026-12-10.md`) (Andariel, branch `agent/decomp57`) and decomp56 (branch `agent/decomp56`), both pending merge, cited by name. Picks item D6 of [act2-monster-fidelity-d-bosses](act2-monster-fidelity-d-bosses-2026-12-05.md) (ranking row 4, the one Duriel item that moves every swing of the hero) because Andariel's think, modes, poison and missiles are already V run equal. Data: [decomp58-hf-game.txt](data/decomp58-hf-game.txt), [decomp58-hf-d2d.txt](data/decomp58-hf-d2d.txt), [decomp58-hf-compare.txt](data/decomp58-hf-compare.txt).

Tags: **V read** disassembly read; **V run** game.exe's own code run under the emulator (checkout of upstream `tools/emu` at `32caac44`, the shared act1refresh scratch build for the d2d side); **D** tables; **I** inferred; **U** unverified.

## 0. Answer

1. **d2d gives Duriel's Holy Freeze the wrong skill level.** game.exe: the aura's level is the unit's own skill level, Sk4lvl 1 plus the difficulty bonus = **1 / 4 / 8** (Normal / Nightmare / Hell). d2d (`ai.cpp:1740`, upstream main `32caac44`): `monster.aura_lvl = std::max(input.aip[0], 1)`, and for Duriel `aip[0]` is MonStats `aip1` = 5 / 5 / 6, a column his think never uses for the aura (V read d2d, V run table).
2. **The values that follow (V run both sides, the calc evaluator itself equal on 75 of 75 cases):** slow on the player (velocity, attack rate, other_animrate, equal) and reach, game against d2d: Normal -30% and 6 subtiles against -42% and 10; Nightmare -40% and 9 against -42% and 10; Hell -46% and 13 against -44% and 11. So d2d slows a Normal-difficulty hero 12 points more and from 4 subtiles further out, and a Hell hero 2 points less and from 2 subtiles nearer (reach is I as subtiles, section 3 Q4).
3. **No PR candidate under the rule**: no existing differential covers the aura's level source (the aura harnesses hook the calc evaluator or take the level as an input), so there is no "mismatches before > 0, after 0" run. The fix is one line and this card's script is the oracle for it (section 4); an independent verifier should rerun it before anything is drafted.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | What does Holy Freeze (Skills id 114) compute? | srvdofunc 81, aurarangecalc `ln12` (6 + 1 x (lvl - 1)), aurastat velocitypercent / attackrate / other_animrate (67 / 68 / 69) each `-dm34` (Param3 25 to Param4 60, diminishing: lvl 1 -> 30, 4 -> 40, 5 -> 42, 6 -> 44, 8 -> 46), cold damage 2 to 3 plus per level | Skills.txt row, `skills.txt` of the tables | D |
| Q2 | Does d2d's calc evaluator give game.exe's value for these calcs? | Yes: game.exe's own `FUN_00646ca0` (skill_calc_at) with the real Duriel unit as the source and the real Skills row (calc offsets read from the row: range at +0x64, stat calcs +0x68..) against `rules::eval_calc` for levels 0 to 24, three difficulties: 75 of 75 equal (range and the three stat values) | `tools/emu/d58_hf_game.py`, `d58_hf_d2d.cpp`, `d58_hf_cmp.py` | V run both |
| Q3 | What level does game.exe put on Duriel's aura? | `FUN_005701b0` (the skill start his think reaches through `FUN_006201d0`, monster-ai.md) finds the unit's own node (`6439b0`), `FUN_0056ff10` (`0x56ff83`: `6442a0(unit, node, 1)` = node level +0x28) tags the aura's list with that level (stat 0x15f) and the pulse reads it. Run natively on the spawned Duriel: the list carries stat 0x15f = 1 / 4 / 8 and stat 0x15e = 114 on Normal / Nightmare / Hell; `FUN_006447b0` (the unit's level of skill 114) answers the same 1 / 4 / 8 | `5701b0`, `56ff83`, `d58_hf_game.py` | V run (start and list tag), V read (the pulse side) |
| Q4 | What is the 1 / 4 / 8? | MonStats Sk4lvl 1 (Duriel row, D) plus the difficulty's monster skill bonus (+0, +3, +7, `rules::monster_skill_level`, the same rule d2d uses for every other skill of his and of other monsters: `ai.cpp:981-984`). The reach unit (subtiles) is I: the pulse walk `FUN_0056b7e0` tests an integer-subtile squared distance against the radius (decomp-boss aura docs, `enemy_aura_pulse.py`) | monsters.cpp:601, ai.cpp:981 | V run (levels), D, I (unit of reach) |
| Q5 | What level does d2d use? | `ai.cpp:1740`: the think's `ThinkEffect::aura` sets `aura = skill 114` and `aura_lvl = max(input.aip[0], 1)`; `input.aip` is `per_difficulty.aip` (`ai.cpp:1516`); Duriel's aip1 = 5 / 5 / 6 (D), aip2 = 33 and aip3 = 50 are what his think uses (`thinks/act2.hpp`). 5 / 5 / 6 reaches `strike.cpp:298-317` (reach and slow on the player) and `tick.cpp:1358-1423` (reach, cold pulse). Printed by `d58_hf_d2d`: `D 0 5 5 1`, `D 1 5 5 4`, `D 2 6 6 8` (aip1, level used, game level) | `d58_hf_d2d.cpp`, `d58-hf-d2d.txt` | V read, V run (the numbers) |
| Q6 | Is the Aura Enchanted boss aura the same path? | No. A unique's Aura Enchanted aura gets its level from `boss_aura` (`ai.cpp:3738`); only Duriel's own aura (the think effect) uses `aip[0]`. Other monsters whose think emits `ThinkEffect::aura`: `act2.hpp:19` is the only emitter in the Act 2 header; the other acts were not grepped here | `ai.cpp:1740`, `thinks/act2.hpp:19` | V read (Act 2), U (other acts) |

## 2. Method

`tools/emu/d58_hf_run.sh OUTDIR` (about 30 s, run with `nice`): `d58_hf_game.py` spawns Duriel with `FUN_00555230` in a booted game of each difficulty (the `mm_launch.py` rig of decomp56), reads Skills row 114 from the loaded table (`[0x744304] + 0xb98`, stride 0x23c), runs `FUN_00646ca0(unit, offset, 114, level)` for the range and the three stat calcs at levels 0 to 24, then runs `FUN_005701b0` itself on the unit and reads stats 0x15e / 0x15f back with `FUN_00625480`. `d58_hf_d2d.cpp` (built by `d58_hf_build.sh` against the scratch build's libraries) prints `rules::eval_calc` for the same levels, Duriel's aip1 and `monster_skill_level` per difficulty. `d58_hf_cmp.py` prints the equality count and the two levels' values.

## 3. Deviations D1.. (d2d against game.exe)

| D | Rule on each side | Tag | Differential |
|---|---|---|---|
| D1 | game.exe: aura level = unit's skill level 1 / 4 / 8 (V run). d2d: `max(aip1, 1)` = 5 / 5 / 6. Effect (V run values): reach 6 / 9 / 13 against 10 / 10 / 11, slow -30 / -40 / -46 against -42 / -42 / -44; the cold damage per pulse also follows the level (`EMinLev`, `EMaxLev`, U not run: `enemy_aura_pulse.py` takes the level as an input) | V run (game), V read (d2d), V run (the resulting numbers) | YES, built here: `d58_hf_run.sh`. The d2d side is the table and the one source line; a unit test that spawns Duriel in a `Fight`, ticks his think and dumps `aura_lvl` would make it a behavioural differential (build: `tests/game/test_monster_aura_pulse.cpp` already builds a boss with `aura` and `aura_lvl`; add the think step) |
| D2 | (from decomp57, still open) first poison tick order; Andariel's thinks while the hero is in town | I / U | no, see decomp57 |

Fix shape, for a later PR once verified: in `ai.cpp:1740` use `skill_level(game_data, monster, monster.aura)` (the same helper `ai.cpp:981` the other skills use) in place of `max(input.aip[0], 1)`. Heads: upstream main `32caac44` only; the lab pin, `didle/rebase-20261208` and the shipped line were NOT checked (U): the same line may or may not be there.

## 4. Bot findings B1.. (described, not changed)

[REFUTED by decomp58c; correct values: level 5 / 5 / 6 = d2d, slow -42 / -42 / -44 percent, reach 10 / 10 / 11] - B1. `internal/boss/act2.go:112` `ColdAura(7, 12, 55)`: steps away when Duriel is within 7 subtiles and life is under 55 percent, to 12. In game.exe the aura reaches 6 subtiles on Normal, 9 on Nightmare and 13 on Hell (V run, unit I), so 7 is one over the Normal edge, short of the Nightmare edge, and 12 stays inside the Hell aura. The constants are one set for all difficulties (build flexibility: they belong in the boss row by difficulty). On d2d today the aura reaches 10 / 10 / 11, which the bot would have seen as "inside the aura at 7" most of the time; fixing D1 changes what the bot meets on Normal (a smaller aura, a milder slow). I (the bot's use of `near` was not drilled).
[REFUTED by decomp58c; correct values: level 5 / 5 / 6 = d2d, slow -42 / -42 / -44 percent, reach 10 / 10 / 11] - B2. `internal/boss/act2.go:99-100` calls the aura "cold damage and slow while close" (S): confirmed as slow -30 / -40 / -46 percent on velocity, attack rate and cast rate together on game.exe (V run values), cold 2 to 3 plus level steps (D); the level steps are why Hell hurts more than Normal on both sides.
- B3. `internal/boss/act4.go:52`: "Holy Freeze-like chill is old lore (U)" for Mephisto's Act 4 relative is outside this card.

## 5. Drill recipe for the fork verbs (NOT run)

Lab binary `d2d.lab-debug-skills` (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); one hidden slot, a throwaway Sorceress; Normal first, then a Nightmare and a Hell character (cheated setup is allowed for a mechanic probe, never as evidence about balance).
- U1 (D1, the level on the running build): `debug goto` Duriel's chamber, `debug spawn duriel 1 near`, `step 1`, `dump stats` on the hero: velocity percent / attack rate / other_animrate. Expect on game.exe's rule -30 / -30 / -30 on Normal; the head that still has `ai.cpp:1740` as above shows -42. Repeat at distances 5, 7, 9, 11 subtiles to read the reach (expect the edge at 6 on Normal with the fix, 10 without).
- U2 (the lab pin and the shipped line): the same drill on both; record which one prints -42.
- U3 (cold pulse by level): `dump stats` cold damage taken per `perdelay` 50 frames at a fixed distance; game.exe's value follows the level (V run not done for the pulse).

## 6. Matrix cell updates (proposed text, not applied)

[REFUTED by decomp58c; correct values: level 5 / 5 / 6 = d2d, slow -42 / -42 / -44 percent, reach 10 / 10 / 11] - act2-monster-fidelity-d-bosses D6: "V run: the aura's calc values equal on 75 of 75 (decomp58); D6 split: the level source is a real d2d deviation (D1 of decomp58: aip1 5 / 5 / 6 against the unit's skill level 1 / 4 / 8); the stat clamp and the area walk stay as read."
[REFUTED by decomp58c; correct values: level 5 / 5 / 6 = d2d, slow -42 / -42 / -44 percent, reach 10 / 10 / 11] - fidelity-matrix, Duriel row (Holy Freeze): "level 1 / 4 / 8 in game.exe (V run); d2d 5 / 5 / 6 (DEVIATION, upstream main 32caac44)".
- ranking row 4 (the Duriel layer): D6 narrowed to the level source and the pulse's cold part; D7 (stun on a player) and D4 (sequence frames) still open.

## 7. Dead ends and open

- Not run: the pulse's cold damage (`FUN_005d07c0` with a level-3 against level-8 `EMin`), the stun on a player (D7: `57aae0` with a player defender; decomp56 ran the El stun length 15 / 20 / 30 only), the sequence skills' frame count (D4).
- The pulse event reads the level from the list tag; that read (the pulse side of Q3) is V read in monster-ai/combat docs and the Hurricane pulse oracle, not re-run for Duriel's own event here.
- Other `ThinkEffect::aura` emitters outside Act 2 were not grepped (Q6).

Missing glossary term: none new.
