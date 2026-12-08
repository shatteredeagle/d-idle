# Danger score: the elemental term and the monlvl DM row (2026-12-08)

> status: current (card dangerelem). Offline: extracted tables, unit tests; no game, no lab run. Follow-up to docs/research/monster-damage-units-2026-12-08.md (branch agent/dmgunits). `combat.dangerScore` stays 0 (user 2026-12-08); this keeps the model correct for later.

## 1. Finding

`internal/danger` scaled the physical mean hit by the monlvl `L-DM` row but added the elemental term (`El*MinD/MaxD`) as raw points. The units doc said "too low"; the direction is the other way: scaling divides by 100/DM, so the unscaled term is TOO HIGH (Andariel Normal poison 33 points against 2.64).

## 2. Original game (V read of the columns, S for the engine)

- The elemental columns are on the same scale as the physical ones in the same row (V, extracted monstats.tsv): clawviper3 A1 51 to 92, A2 59 to 101, El1 fire 50 to 91; sandraider3 S1 80 to 100, fire 100 to 130; vampire1 A1 47 to 116, cold 38 to 115. Read as points a level 18 viper would burn 70 per hit against a 9 point physical hit: not a game value. They are percent of the DM row, flat across difficulties in the column (one set), scaled by the difficulty's `L-DM`, `L-DM(N)`, `L-DM(H)` of the monster level.
- The engine rule for the elemental slots is S (act2-monster-fidelity-d-bosses, "fire 100 to 130 percent of MonLvl damage"); game.exe's V run (monster-stats-trace Q2, Q6) covers A1..S1 only. Poison is a per-frame damage over a duration (El1 length, not extracted): modelled here as the per-hit mean only (U).
- Andariel Normal, monster level 12 (DM 8): physical mean 157 percent = 12.56 points, 37 percent under the measured 17 to 23 per hit; with poison 33 percent = 2.64 it is 15.2, within 30 percent. Hell, level 75 (DM 85): 170 plus 28.05.

## 3. Change

`danger.Params.ElemDMPct` (json `elemDmgPct`, default false = shipped table, zero diff: `TestElemDMPctDefaultOff`, the existing danger, power and agency tests unchanged). true scales the elemental mean by the monster's DM row (NoRatio rows keep points); a missing monlvl row is an error naming the monster, difficulty and table, never a flat guess. Callers that derive a table from the bot knobs set it from `bot.monDmgPct` (same opt-in; there is no such caller in the shipped code today, so no new knob and no dark-launch row). Tests: `TestElemDMPctGolden` over extracted rows (Andariel Normal and Hell, skeleton1 physical only, clawviper3 elemental), NoRatio, error text. Not changed: monsters with only an elemental attack and no A1/A2/S1 (skmage rows) still get dmg 0 in `stats` (U, separate defect).
