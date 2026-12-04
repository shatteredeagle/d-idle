# Sorceress atk table in the Andariel arena, 2026-12-03 (card andy2)

> status: current. CHEATED/IMPOSSIBLE-setup rows (level, position, gear tier T10, potions, scrolls, merc, strength 20 are SETUP writes): MECHANICS ONLY, never evidence for balance, pace or what a played hero survives. `writes after start: 0` in all 24 cells (the `no_writes` assert of every result file, V). Tags: V = read from the run files, U = not shown. Compares with [bossarena-sweep-2026-12-03.md](bossarena-sweep-2026-12-03.md) section 4.2 (default table).
> status (2026-12-04, testing methodology review, owner decisions in [variable-control](../process/variable-control.md)): CHEATED arena, 3 independent seeds per cell: direction only, no number for a gate or a tier; the arena hero must be faithful and n >= 8 per cell to set a readiness level (findings 1, 11). Review: [testing-methodology-review-2026-12-04](../research/testing-methodology-review-2026-12-04.md).

> update 2026-12-04 (card sorcfireball, owner decision): the Fire Ball table `sorceress_normal30_atk` is now the DEFAULT Sorceress build and the cold table is `sorceress_normal30` (opt-in); the Andariel gate rows are 18. Runs in this doc that say "default table" mean the cold table.

## 1. Method (V)
- Same arena, lab d2d `rebase-20261130-d7e6d776`, T10 gear, Rogue merc on at the hero's level, belt `hp1,hp1,mp1,mp1`, strength 20, one cell at a time, `nice -n 19`, `tools/agentrun.sh`, 1-minute load at most 18 before each cell (start loads 9 to 14).
- Plan (the `-build` flag, new since the sweep): `go run ./cmd/d2scenario bossarena plan -class Sorceress -build sorceress_normal30_atk -axis level -values 16,18,20,22 -gear T10 -belt hp1,hp1,mp1,mp1 -strength 20 -merc on -retreat off|on -attempts N -seed S -out OUT`, each cell `tools/provingground/run.sh -dir OUT/scenarios -id <cell> -class Sorceress -seed S -repeat N -parallel 1`. Seed 11 with 3 attempts (replays, see the method limit of the sweep doc: ONE sample), seeds 12 and 13 with 1 attempt.
- Is the table applied from a field start? YES (V): the `class-aware start` log line of a cell reads `combatProfile=sorceress/fire combatBuild=fire levelerBuild=sorceress_normal30_atk` (the default-table cells carry `sorceress_normal30`). The Fire Ball casts appear in the bot log (72 lines of one cell). U: the Fire Ball skill level of the hero was not read from memory.

## 2. Result per seed (K = clean kill, D = died without a kill; every cell identical with retreat off and on)
| clvl | seed 11 (x3 replays) | seed 12 | seed 13 | clean kills of 3 seeds | default table, retreat off (clean of 3 seeds) |
|---|---|---|---|---|---|
| 16 | KKK | K | D | 2 | 0 |
| 18 | KKK | K | K | 3 | 0 (1 kill after a death) |
| 20 | KKK | K | K | 3 | 2 |
| 22 | KKK | K | K | 3 | 1 |

Lowest life percent of the cell (minute resolution, V `report`): clvl 16: 90 (s11), 40 (s12), 0 (s13 died); 18: 48, 48, 38; 20: 49, 52, 81; 22: 41, 53, 73. The report's median kill time column is empty for these cells (U: the boss-run elapsed was not parsed). Retreat on: 0 town trips and 0 tries cancelled by the safety portal in all 12 cells (the kills are fast, life never fell to the 45 percent line for long enough): the on and off rows are the same fight. Deaths: only seed 13 at clvl 16 (both modes).

## 3. Reading
- The Fire Ball table turns the Sorceress arena from 0 of 3 seeds at 16 and 18 into 2 of 3 and 3 of 3, and 20 and 22 from 2 and 1 to 3 and 3: 11 of 12 seed-cells clean per retreat mode against 3 of 12 (off) with the default table. Same kit, same seeds, only the leveler table differs (V, the two docs).
- This supports the damage plan (docs/research/sorceress-andariel-damage-plan-2026-12-04.md): the lever is the attack skill, not the retreat line. The retreat is inert for the caster in this arena.
- Limits: one seed set (3 independent samples per cell, seed 11 is replays), all cells are a duel on a cleared level with T10 gear and a living merc; the board gate readiness for a played Sorceress is not shown by this (see the earned row `loadout.sorceress-atk-andariel-board`, not run here). With the atk table the caster rows of `actgates.json` (level 16, merc 15) are no longer contradicted by the arena at 16 (2 of 3) and 18 (3 of 3); proposal only, nothing edited: re-test at 14 and 15 and with a no-merc cell before lowering anything.
