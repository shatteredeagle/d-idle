# Monster damage units: percent of the monlvl DM row, not points (2026-12-08)

> status: current (card dmgunits). Offline only: tables, code reads, unit tests; no lab run, no game. Question from the dangerscore probe (docs/research/danger-score-fight-decisions-2026-12-08.md): do `MonsterDps`, `ShooterPeak` and the readiness `TopHit` read the monstats damage columns as points when the game reads them as percentages?

## 1. Answer

Real for `MonsterDps` (the portal cast guard) and `ShooterPeak` (`combat.shooterKillMin`, default off). NOT real for the readiness `TopHit`: `areaDiff` already multiplies by the monlvl DM row (V read, `internal/readiness/areatable.go`). One reader is wrong the other way: `internal/danger/generate.go` scales the physical term but adds the elemental term unscaled.

## 2. What the original game does (V)

- The columns `A1MinD A1MaxD A2MinD A2MaxD S1MinD S1MaxD` (and the `(N)` / `(H)` sets) are percentages. Points = `percent x monlvl.L-DM[difficulty] / 100`, integer truncation, at the unit's monster level; a NoRatio row (pets, summons) keeps the column as points. V run: game.exe `FUN_006538a0` equals this for every MonStats row x 3 difficulties x level 1..110, 242,220 of 242,220 cases (docs/research/monster-stats-trace.md Q2, Q6); the attack path reads the three ranges again at every swing. Normal uses the base columns and `L-DM`, Nightmare `(N)` and `L-DM(N)`, Hell `(H)` and `L-DM(H)`; there is no other difficulty bonus in this path.
- Check on the extracted tables (V, `~/.cache/d2lod-cheat-data/monstats.tsv`, `monlvl.tsv`): Andariel Normal `A1MinD 76 A1MaxD 238`, level 12, `L-DM` 8: 6 to 19 points. Hell: 220 x 85 / 100 = 187 at level 75.
- Elemental columns (`El1..3 MinD MaxD`, one set for all difficulties) use the same scaling: S (docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md, "fire 100 to 130 percent of MonLvl damage", V read upstream; no differential run). The poison term is a per-frame damage over a duration; its total is not modelled here (U). Andariel's poison slot (33) is 2 points of the level 12 row.
- The level: Normal rows use `Level`; Nightmare and Hell ratio rows take the area level, not `Level(N)` / `Level(H)` (monster-stats-trace D1, V run). The new function takes the level as an argument; the bot call sites use the row's own level (U for NM and Hell).

## 3. Readers of the columns

| reader | what it does with the number | status |
|---|---|---|
| `combat.MonsterDps` via `castGuard` (`internal/combat/castguard.go`) | peak column / `bot.portalHitMs` (x3 elite) is summed over adjacent hostiles x 6 s against `bot.portalLifePct` of current life: blocks a town portal cast | WRONG (points). Ratio flat/true = 100 / DM: 50 at monster level 1, 12.5 at 12, 4 at 40 (Normal); 1.2 at level 75 Hell |
| `combat.ShooterPeak` (`threat.go`, `target.go`) | `peak >= combat.shooterKillMin` and no physical column: kill first | WRONG (points); default 0 = off, so no shipped effect. The `unblockable` flag is unit-free and right |
| `readiness` `areaDiff` TopHit -> `life_vs_hit` | `pct(hit, scaleDM)` = percent x DM / 100 | CORRECT (V read). Only oddity: a missing monlvl row returns the raw percent, and NoRatio is not honoured |
| `danger.stats` (`internal/danger/generate.go`) | mean physical hit scaled by DM; elemental term `pct/100 x (min+max)/2` NOT scaled | physical correct; elemental too low by 100 / DM. Not changed: it moves the shipped danger table |
| `watch.bestiaryAttack` | names the element only | no number |
| arena models, `resource/sim.go` `MonsterDps` | scenario constants (1.6), not read from the columns | not affected |
| docs/contracts `## Numbers` | none cites these numbers (grep portalHit, portalLife, shooterKill, topHit, MonsterDps) | nothing to list |

## 4. Were knobs tuned on the inflated estimate?

No evidence of it. `bot.portalCastMs`, `portalWalkMs`, `portalHitMs` (700), `portalLifePct` (50) and the x3 elite factor were set as "generous upper bounds, U" (docs/fixportalmelee.md); drill R3 was never run and the guard graduated on the standard rule. The graduation windows saw no `refused` outcome at all (docs/probes/lab-night-results-2026-11-28c.md, graduations-2026-11-28.md), so nothing was tuned against a refusal. `combat.shooterKillMin` is off. Still, correcting the estimate alone makes the guard looser at the same values.

## 5. Knob values that keep today's behavior under the corrected estimate

Flat = true x 100 / DM. The guard blocks when `incoming x 6 s >= life x portalLifePct`, so the same decision needs `portalLifePct_new = 50 x DM / 100` (or `portalHitMs_new = 700 x DM / 100`). Both depend on the monster level and difficulty, so no single value exists: Normal level 12 needs `portalLifePct` 4 (knob minimum 10) or `portalHitMs` 56 (minimum 300); level 40 needs 12.5 or 175; Hell level 75 needs 42. Over the shipped rows (490 non-NoRatio rows with a damage term, own level per difficulty) the flat/true ratio has median 6.3 (p10 4.0, p90 16.8) in Normal, 2.2 in Nightmare, 1.1 in Hell. So: Normal early game the old guard blocked any cast beside a monster whose row says 100 percent or more (a Fallen at level 1 hits for 2); Nightmare and Hell are close to unchanged. To flip the default without changing Normal behavior the knob ranges would have to widen (`portalLifePct` min 1, `portalHitMs` min 50) and the values are level-dependent; cheaper is to flip and tune with the paired arms. `combat.shooterKillMin`: divide by the same ratio, only if someone turns it on.

## 6. What changed

- `data.(*DB).MonsterHit(m, d, mlvl)`: table driven (monlvl rows, no literals), errors name the monster, difficulty or missing table or row; level clamped to the last row like `ScaledHP`. Golden test `TestMonsterHitGolden` over Andariel and a Skeleton Mage row copied from the extracted tables at Normal and Hell, a NoRatio row, the clamp; `TestMonsterHitErrorsNameTheCause`.
- `bot.monDmgPct` (default 0, `[dark-launch]`, `data/darklaunch/bot.monDmgPct.json`): 1 makes `castGuard` and the shooter kill-first test use `MonsterDpsPct` / `ShooterPeakPct`; an error gives `DmgKnown` false (count rule), never a flat guess. Zero-diff at the default: `TestMonDmgPctSwitch` (two classes) pins the old reading with the switch off and the corrected one on.
- Earned arms `level.fresh-andariel-b-dmgfix` (Paladin, seeds 3000-3005) and `level.fresh-andariel-sorc-b-dmgfix` (Sorceress, 3006-3011), `expect_label Earned`, registered in `data/seeds/heldout.d/dmgunits.json`, tiers T4, setup golden rows. Metric: `portalGuard` refused lines, deaths, game minutes to Andariel against the paired -b arm.

## 7. Not done

No lab run. The danger-table elemental scale and the readiness fallback oddity are left for their owners. The Nightmare and Hell level (area level) is U.
