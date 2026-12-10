# Boss arena sweeps, Andariel, 2026-12-03 (card arenarun)

> status: current. First arena sweeps (the lab d2d, not the live game). Tool: docs/process/boss-arena.md. EVERY row is CHEATED/IMPOSSIBLE-setup (level, position, fixed gear tier T10, potions, scrolls, merc, strength for the Sorceress and the dead level are SETUP writes): MECHANICS ONLY, never evidence for balance, pace or what a played hero survives. `writes after start: 0` in all 80 runs (the `no_writes` assert of every result file). Tags: V = read from the run files named here, U = not shown.
> status (2026-12-04, testing methodology review, owner decisions in [variable-control](../process/variable-control.md)): the section 4.1 pooled table counts replays of one seed as samples; use section 4.2 only, and arena results are direction only, never a gate level (findings 1, 11). Review: [testing-methodology-review-2026-12-04](../research/testing-methodology-review-2026-12-04.md).

## 1. What ran

- Lab d2d build `rebase-20261130-d7e6d776` (linux build of the fork), bot of branch agent/arenarun (merged on agent/bossadapter 73dabd409 and agent/bossarena 400dd0249), one cell at a time on the worker host, `nice -n 19`, `tools/agentrun.sh arenarun`, 1-minute load at most 18 before each cell (V `sweeps.log`: the start loads were 7 to 17). Output of the runs: `provingground-out`-style directories under the lab dir (not committed).
- Cells: Paladin clvl 15, 17, 19, 21 and Sorceress clvl 16, 18, 20, 22; gear T10 (`data/gearTiers`), Rogue merc on at the hero's level, 8 `hp1`, 6 `mp1`, 4 antidotes, 3 town portal scrolls, belt `hp1,hp1,hp1,hp1` (Sorceress `hp1,hp1,mp1,mp1` and strength 20 so the leather armor can be worn).
- Sweeps: `boss.retreat` off and on, each over the four levels. Seed 11 with 3 attempts per cell (the brief), then seeds 12 and 13 with 1 attempt each (see 3).
- Commands (sweep wrapper = the loop of tools/provingground/bossarena.sh with the load wait; per cell):
  `go run ./cmd/d2scenario bossarena plan -class Paladin -axis level -values 15,17,19,21 -gear T10 -merc on -retreat on -attempts 3 -seed 11 -out OUT` then per cell
  `PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab dir>/data nice -n 19 tools/provingground/run.sh -dir OUT/scenarios -id <cell> -class Paladin -seed 11 -repeat 3 -parallel 1 -out OUT/<cell>`
  (Sorceress: `-class Sorceress -values 16,18,20,22 -belt hp1,hp1,mp1,mp1 -strength 20`), reports with `go run ./cmd/d2scenario bossarena report [-json] OUT`.

## 2. Infrastructure problems found and fixed on the way (V, each by a smoke run)

1. The original row (`goal boss:Andariel` from a field start) never ran the boss script: that goal only farms the boss's area. The row now drives the quest board chunk `sisters_to_the_slaughter/andariel` (board-taps) like the questdrill rows, and the tapper presses the owner's "Try anyway" because the board refuses clvl 15 to 21 as too hard (readiness is not what is tested).
2. The hero started at 57 of 187 life (level verbs leave the old life) in a crowd of 19 monsters and died in two seconds: new `pre.full_life` (`debug stat 6`) and `pre.clear_spare` (`debug kill spare andariel`, the rest of the level is dead, the row is a duel).
3. Bug in the bot (internal/combat/target.go): a monster with the player's unit id was dropped from the targets. Ids are per unit type; Andariel was id 1 and so was the hero, so every attack ended `combat: target not found`. Fixed (unit test). Unit ids this small are a d2d lab fact; U whether the real game can collide too.
4. Retreat on first never retreated: the staging cast used the hero's only town portal source and the bot then had none (`d2d town portal: no portal source (empty)`, town trip abandoned). The kit now holds 3 `tsc`. A Sorceress cannot wear the T10 leather armor at strength 10 (`debug stat 0 20`).
5. The report counted deaths after the boss died (the quest chunk keeps walking: deaths in the Cathedral minutes later). The attempt now ends at the first killed `boss run` line.

## 3. Method limit that matters

The runs are lockstep and deterministic: the three attempts of seed 11 are replays (identical outcome in 14 of 16 cells; the retreat-on cells differ a little in time because of wall-clock threads). So seed 11 is ONE sample per cell, not three. Seeds 12 and 13 (other maps and monster rolls) add two independent samples, so every cell has 3 independent samples, not 15. Read the per-seed table in 4.2 first; the pooled table in 4.1 weights seed 11 three times.

## 4. Results

Columns: kills = the boss died in the attempt; clean = it died and the hero did not die before it; the bot revives and walks back after a death, so a kill after a death is not a clean kill. Time to kill = the `boss run` elapsed, virtual seconds of the last try. Lowest life = the minute lines' `hpMinPct` (minute resolution, 0 once the hero died). Safety cancel = tries ended by `boss: escaped to town` over all tries.

### 4.1 Pooled attempts (seed 11 x3, seed 12, seed 13)

### Paladin, retreat off

| clvl | attempts (seed 11 x3 / 12 / 13) | kills | clean kills (no death) | deaths | safety cancel (tries) | median ttk s | lowest life % | trips/attempt | potions/attempt | per seed (11 / 12 / 13) |
|---|---|---|---|---|---|---|---|---|---|---|
| 15 | 5 | 1 (20%) | 1 (20%) | 4 | 0 of 8 | 47 | 0 | 0.0 | 1.0 | 0/3 / 0/1 / 1/1 |
| 17 | 5 | 5 (100%) | 2 (40%) | 3 | 0 of 12 | 81 | 0 | 0.0 | 5.8 | 3/3 / 1/1 / 1/1 |
| 19 | 5 | 2 (40%) | 2 (40%) | 3 | 1 of 20 | 43 | 0 | 0.0 | 2.4 | 0/3 / 1/1 / 1/1 |
| 21 | 5 | 4 (80%) | 4 (80%) | 0 | 0 of 6 | 70 | 31 | 0.0 | 0.0 | 3/3 / 0/1 / 1/1 |

### Paladin, retreat on

| clvl | attempts (seed 11 x3 / 12 / 13) | kills | clean kills (no death) | deaths | safety cancel (tries) | median ttk s | lowest life % | trips/attempt | potions/attempt | per seed (11 / 12 / 13) |
|---|---|---|---|---|---|---|---|---|---|---|
| 15 | 5 | 5 (100%) | 5 (100%) | 0 | 0 of 7 | 111 | 25 | 1.4 | 3.0 | 3/3 / 1/1 / 1/1 |
| 17 | 5 | 5 (100%) | 5 (100%) | 0 | 0 of 12 | 22 | 14 | 0.6 | 8.0 | 3/3 / 1/1 / 1/1 |
| 19 | 5 | 5 (100%) | 5 (100%) | 0 | 0 of 5 | 44 | 23 | 0.2 | 1.0 | 3/3 / 1/1 / 1/1 |
| 21 | 5 | 4 (80%) | 4 (80%) | 0 | 0 of 9 | 104 | 29 | 0.8 | 3.0 | 2/3 / 1/1 / 1/1 |

### Sorceress, retreat off

| clvl | attempts (seed 11 x3 / 12 / 13) | kills | clean kills (no death) | deaths | safety cancel (tries) | median ttk s | lowest life % | trips/attempt | potions/attempt | per seed (11 / 12 / 13) |
|---|---|---|---|---|---|---|---|---|---|---|
| 16 | 5 | 0 (0%) | 0 (0%) | 5 | 0 of 4 | - | 0 | 0.0 | 0.0 | 0/3 / 0/1 / 0/1 |
| 18 | 5 | 1 (20%) | 0 (0%) | 5 | 0 of 5 | - | 0 | 0.0 | 2.2 | 0/3 / 0/1 / 1/1 |
| 20 | 5 | 5 (100%) | 2 (40%) | 3 | 0 of 5 | 42 | 0 | 0.0 | 0.0 | 3/3 / 1/1 / 1/1 |
| 22 | 5 | 3 (60%) | 3 (60%) | 2 | 3 of 10 | - | 0 | 0.0 | 15.0 | 3/3 / 0/1 / 0/1 |

### Sorceress, retreat on

| clvl | attempts (seed 11 x3 / 12 / 13) | kills | clean kills (no death) | deaths | safety cancel (tries) | median ttk s | lowest life % | trips/attempt | potions/attempt | per seed (11 / 12 / 13) |
|---|---|---|---|---|---|---|---|---|---|---|
| 16 | 5 | 0 (0%) | 0 (0%) | 5 | 0 of 11 | - | 0 | 0.0 | 0.0 | 0/3 / 0/1 / 0/1 |
| 18 | 5 | 1 (20%) | 0 (0%) | 5 | 0 of 8 | - | 0 | 0.8 | 3.2 | 0/3 / 0/1 / 1/1 |
| 20 | 5 | 4 (80%) | 1 (20%) | 3 | 0 of 5 | 44 | 0 | 0.0 | 0.2 | 3/3 / 0/1 / 1/1 |
| 22 | 5 | 2 (40%) | 0 (0%) | 5 | 0 of 12 | 45 | 0 | 0.2 | 6.0 | 1/3 / 1/1 / 0/1 |

### 4.2 Per seed (K clean kill, k kill after a death, D died without a kill, o other end: the bot's town trip or a give-up cancelled the run)
| sweep | clvl | seed 11 (3 replays) | seed 12 | seed 13 | clean kills of 3 seeds | any kill of 3 seeds |
|---|---|---|---|---|---|---|
| Paladin off | 15 | DDD | D | K | 1 | 1 |
| Paladin off | 17 | kkk | K | K | 2 | 3 |
| Paladin off | 19 | DDD | K | K | 2 | 2 |
| Paladin off | 21 | KKK | o | K | 2 | 2 |
| Paladin on | 15 | KKK | K | K | 3 | 3 |
| Paladin on | 17 | KKK | K | K | 3 | 3 |
| Paladin on | 19 | KKK | K | K | 3 | 3 |
| Paladin on | 21 | KoK | K | K | 3 | 3 |
| Sorceress off | 16 | DDD | D | D | 0 | 0 |
| Sorceress off | 18 | DDD | D | k | 0 | 1 |
| Sorceress off | 20 | kkk | K | K | 2 | 3 |
| Sorceress off | 22 | KKK | D | D | 1 | 1 |
| Sorceress on | 16 | DDD | D | D | 0 | 0 |
| Sorceress on | 18 | DDD | D | k | 0 | 1 |
| Sorceress on | 20 | kkk | o | K | 1 | 2 |
| Sorceress on | 22 | DDk | k | D | 0 | 1 |

## 5. Readings

- Paladin with the staged retreat on: a clean kill in 12 of 12 seed-cells (one of the three seed-11 replays at clvl 21 ended `o`: the bot's town-trip rule cancelled the run, then it gave up on the target). Retreat off: clean kills in 7 of 12 seed-cells; the hero died at clvl 15, 17 (then killed her after the revive) and 19 on seed 11 and at 15 on seed 12. The safety cancels of the 2026-12-02 probe (11 of 12 attempts) do not repeat here (1 of 46 tries off), because the arena is a duel on a cleared level, not a played approach.
- Sorceress: no clean kill at clvl 16 or 18 with retreat on or off (5 of 5 died each); clvl 20 gives a kill in 3 of 3 seeds with retreat off but clean in 2, with retreat on 2 kills and 1 clean; clvl 22 is worse (off: 1 clean, on: 0). Retreat on did not help the Sorceress here: her life is about 170 and the retreat line is 45 percent; one hit window takes her from the line to zero (U, not measured; the deaths happen with `trips` 0 in most cells).
- Safety cancels: 0 of 69 tries with retreat on (the criterion "no safety cancels while staged" holds, V `ends` and `safety_portal_tries` in the JSON); 4 of 70 with retreat off (Sorceress clvl 22: 3 of 10).
- Criterion of the dark row `boss.retreat` ("kill rate with retreat on >= off and no safety cancels while staged"): met for the Paladin (on 19 of 20 attempts, 12 of 12 clean seed-cells, versus off 12 of 20 attempts, 7 of 12 clean seed-cells), NOT met for the Sorceress (clean kills on 1 of 12 seed-cells versus off 3 of 12; any kill 4 versus 5). Proposal: keep `boss.retreat` dark; a per-class retreat line (`retreatPct` in `internal/boss/encounters.json` is one number for every class) is the lever to try for the caster, with the same sweep.

## 6. What readiness this supports (proposal only, `internal/plandata/actgates.json` is not edited)

Current Andariel Normal rows: melee 15 (merc 14), caster 16 (merc 15). All cells here have a living Rogue merc, T10 gear and minor potions.
- Melee (Paladin): with the staged retreat on, the data supports 15 (merc) in this kit, even the lowest cell tested; nothing below 15 was run, so it cannot support a lower level. With the retreat OFF (the bot's behaviour today, knob default 0) it does not support 15: deaths at 15, 17 and 19. So the melee gate is only as safe as the retreat; with the knob at 0 the row reads too low in this kit.
- Caster (Sorceress): the data does NOT support 16 (merc 15): 0 of 3 seeds at 16 and 18 in both retreat modes. In this kit the first level with kills is 20 (2 of 3 seeds clean at best), so a proposal for the caster rows is `levelMerc` 20 and `level` 21 until a better caster kit or a caster retreat line is shown (T18 gear needs clvl 18, the sweep above 21 with T18 was not run). U: the caster arena kit has no build skills beyond the played table of the tier, no merc gear and fixed potions: a Sorceress who plays well with a build and gear could be ready earlier; the data is a mechanics floor, not a recommendation to players (CHEATED rows).
- Without merc: not run (brief: merc on).

## 7. Not done

- Seeds beyond 13, T18 or higher gear tiers, the chicken axis, no-merc cells, Duriel, Mephisto and Diablo rows (their staging rows are stubs).
- The `o` ends (bot town-trip cancel, then "gave up on the target") are bot behaviour in the boss fight worth its own card: a town trip due in the middle of a boss fight cancels the run.
- Antidote use is not logged separately (the report column stays -1).
