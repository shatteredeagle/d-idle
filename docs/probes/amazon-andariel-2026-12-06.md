# Amazon Andariel from town: audit, kit tiers and levels (card amazonfull, 2026-12-06)

Author: Claude (agent amazon, TASK-2473). Status: measured on 8 seeds per cell (no void runs); read the "Not done" list. Everything below is CHEATED setup (level, fixed kit SETUP-EQUIPPED, potions, Rogue merc): mechanics and direction only, not evidence of what a played Amazon survives (docs/process/labels-and-claims.md).

## 1. Audit: what the Amazon had against the Paladin, Sorceress and Necromancer treatment (V repo reads)
| piece | Amazon before | Paladin / Sorceress / Necromancer | now |
|---|---|---|---|
| plan tables | `amazon_bow_normal30` (default, Fire then Exploding Arrow), `amazon_javelin_normal30`, `amazon_multishot_endgame90` | same | unchanged |
| combat profiles | default (Exploding Arrow band from 12, Multiple Shot from 18), `multishot`, `javelin`, `lightningfury` scaffold | same | unchanged: the default band already names what the bow table buys (`TestDefaultTableBuysWhatItsProfileNames`) |
| gear tiers (`data/gearTiers/<class>.json`) | none (the arena refused: "no gear tier table for class") | present | NEW `amazon.json`, T14, T18, T22 |
| Andariel encounter row (`internal/boss/encounters.json`) | none: takes the unscoped row | Paladin, Sorceress, Necromancer, Barbarian rows | not added (no measurement says the generic row is wrong) |
| `actgates.json` Andariel row | none, and the board maps the Amazon to the `melee` family (15/14, `data/questboard/families.json`), which is wrong for a bow hero | class rows | NOT written; proposal below |
| seeds | none | registered per class | `data/seeds/heldout.d/amazon.json` (registered before any run) |
| fixed-kit seeding of a bow | impossible: a two-hander is refused while the start Javelin and Buckler hold both hands (V arena smoke: BLOCKED `twohand a second item would have to come off`) | n/a (one-handers) | NEW: `applySeeds` takes the other hand off and wears the bow again (test `TestApplySeedsBowTakesTheOtherHandOff`, Amazon and Barbarian) |
| Valkyrie, Decoy, Inner Sight, Slow Missiles | Valkyrie buff row in every profile; Decoy, Inner Sight, Slow Missiles only in the unselected `lightningfury` scaffold | n/a | not changed: the default table buys none of them before clvl 30 (Valkyrie is clvl 30, Decoy 24, V skills.txt per `docs/research/builds-amazon-assassin-barbarian-2026-11-30.md`), so a row would be inert (`TestScaffoldRowsLeaveEveryExistingTableUnchanged`) |

## 2. Build decision (default for Normal): bow, Fire Arrow then Exploding Arrow, NOT changed
`amazon_bow_normal30` stays the default. Reasons (S, ideas only, no code copied): Maxroll leveling and the Arreat Amazon text both level on Fire then Exploding Arrow (`docs/research/guides-amazon-assassin-2026-11-30.md`, `docs/research/builds-amazon-assassin-barbarian-2026-11-30.md` A5, bot suitability 4 of 5, the best fit of the class); Kolbot and SoloPlay play the same bow skills from a timed and untimed pair (`docs/research/kolbot-skill-matrix-2026-12-05.md` section 4.4). The javelin table is the non-default variant and was not run. The bow table spends every point after clvl 13 on vitality (str 27, dex 28 from clvl 14, V table rows), so the kit stays inside those attributes: Hunter's Bow (dex 28, V docs/gear.md) and a quiver, Studded Leather (str 27, U), Helm (26, U), Gauntlets and Belt (25, U), Leather Boots.

## 3. Method (V)
`d2scenario bossarena plan -class Amazon -axis level -values L -build amazon_bow_normal30 -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -seeds S` through `tools/labmac.sh run --host m4 bossarena ...` (one fresh game per seed, 8 seeds per cell, 4-digit seeds, registered in `data/seeds/heldout.d/amazon.json` before any run), runner-judged (`boss_killed`), `writes after start: 0` on every run (assertion `no_writes`, all green). Results fetched to `~/.cache/amazonfull/` (c18, c22, aa18). The first smoke runs (seed 8190, 2 runs) found the two-hander blocker and are not counted. The A/A control is the same code and host at clvl 18 on seeds 8120 to 8127. Tree: commit f84a9feec (this branch); jobs 20261206-081051-13b161-a38ddc (clvl 18), 20261206-085005-1a38a5-028029 (clvl 22), 20261206-083203-18c7e8-3e1579 (A/A), all on the M4 lab; `writes after start: 0` on all 24 runs (ledger column `writes_after_start`); start gear verified on all 24 (`worn_start_ok`), at the end 6, 6 and 4 of 8 runs still wore the full kit (the rest lost the quiver).

## 4. Results (kills of 8, Clopper-Pearson 95 percent)
| cell | seeds | kills | 95% CI | deaths | quiver gone at end | notes |
|---|---|---|---|---|---|---|
| default bow, clvl 18, T18 | 8100 to 8107 | 2 | 3-65% | 0 | 2 | median ttk 240 s |
| default bow, clvl 22, T22 | 8110 to 8117 | 3 | 9-76% | 0 | 1 | median ttk 192 s |
| A/A control, clvl 18, T18 | 8120 to 8127 | 0 | 0-37% | 0 | 3 | same code, same host |

Reading (V counts, I reading): 2 of 8 at clvl 18, 0 of 8 in the A/A control (same code, same host, other seeds) and 3 of 8 at clvl 22. The A/A already differs from the baseline by 2 kills, so the 18 and 22 cells cannot be told apart (pooled clvl 18: 2 of 16, 95 percent 2-38). The only direction with some support is that every kill (5 of 5) is a run that kept its quiver. No cell comes near the 7 of 8 a gate row needs; the clvl 22 upper bound is 76 percent.

## 5. Findings with the logs behind them (V bot logs of the clvl 18 cells)
- The quiver is lost in 6 of the 24 runs (2 and 3 at clvl 18, 1 at clvl 22) (V `results.json` items at the end: no `aqv`). In the clvl 18 cells those runs then log `combat no bound attack skill, swinging the basic attack` 4000 to 5000 times (0 times in the runs that kept the quiver): with no arrows no bow skill is usable, the hero attacks with the bare bow. The bot never re-buys: the hero is poor by then (gold 9 to 157 at the end, `goldFloor 300` in the trip budget) and the ammo trip needs the gold. All 5 kills (8101, 8102 at clvl 18; 8111, 8114, 8115 at clvl 22) are runs that kept their quiver, but so are 13 of the 19 runs that did not kill, so the quiver is a necessary condition for a kill, not the cause of the misses. U for the cause of the quiver's size: `debug give aqv pack` makes a quiver of the generator's own quantity, which the bot's own ammo chore reads as "not needed" at the start.
- Potions: 30 to 34 per run, 22 to 27 trips per cell; lowest life 13 to 28 percent. The failure is the same shape as the Barbarian's (supply and surround), not the boss's damage.
- No death in 16 runs; the other runs end by the 45 virtual minute budget with the hero alive.

## 6. Gate row PROPOSAL (not written; the coordinator decides)
No clvl 18 or 22 cell reaches 7 of 8. Provisional placeholder that keeps the board from auto-starting the Amazon at the melee 15/14: `"amazon": {"level": 26, "levelMerc": 26, "potions": 6, "torso": true, "minResist": 0, "provisional": true}`; 26 is not a measurement (above the tested levels), U. The board family map (`data/questboard/families.json`: amazon -> melee) should become a ranged family or the class row must exist first.

## 7. Not done
- clvl 26 and 30 cells, the javelin and multishot tables, a second A/A, merc choice, belt arms.
- Levers suggested, not tried (town code is another agent's area): re-buy a quiver when none is worn (a "no matching quiver" trip is in `gear.Restock` but never fired in these runs because of the gold floor), a quiver of full size in the kit (the give verb has no quantity argument: a fork verb), a mana column in the belt (the cells ran hp1,hp1,mp1,mp1).
