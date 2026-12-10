# Danger score for fight decisions: arena result (card dangerscore, TASK-2023)

> status: current result, 2026-12-08. Design: docs/research/danger-score-2026-12-05.md. Method and per-cell numbers: docs/probes/dangerscore-2026-12.md. Tags: V verified (how), S source-read, U unverified.

## Verdict
The expected-damage score does NOT help in these rows, and the rows could not show it: no run of any arm died (0 deaths in 80 runs), the kills are within the A/A noise, and the time pinned is equal or slightly higher with the score on. Recommendation: leave `combat.dangerScore` at 0 (dark). Do not enable on this evidence; a row that really kills the hero (a 35 percent hero with no escape) is needed first.

## Numbers (V: the runner, 8 seeds 2100-2107 per cell, all 80 runs GREEN, `writes after start: 0` in all 80; bot logs summed per cell)
| Cell | Arm | kills | deaths | retreats | town portals | potions | pinned s (no attack for over 5 s) | score decisions logged |
|---|---|---|---|---|---|---|---|---|
| Paladin clvl 14 | off | 779 | 0 | 6 | 4 | 53 | 100 | 0 |
| Paladin clvl 14 | off, A/A | 848 | 0 | 6 | 4 | 55 | 97 | 0 |
| Paladin clvl 14 | on | 793 | 0 | 6 | 4 | 55 | 116 | 54 |
| Paladin clvl 18 | off | 816 | 0 | 7 | 6 | 61 | 66 | 0 |
| Paladin clvl 18 | on | 846 | 0 | 7 | 6 | 60 | 91 | 49 |
| Sorceress clvl 14 | off | 708 | 0 | 0 | 0 | 37 | 35 | 0 |
| Sorceress clvl 14 | off, A/A | 715 | 0 | 0 | 0 | 37 | 35 | 0 |
| Sorceress clvl 14 | on | 715 | 0 | 0 | 0 | 37 | 35 | 15 |
| Sorceress clvl 18 | off | 741 | 0 | 0 | 0 | 33 | 0 | 0 |
| Sorceress clvl 18 | on | 739 | 0 | 0 | 0 | 33 | 0 | 14 |

A/A noise (Paladin clvl 14 off against off): kills 779 vs 848 (9 percent), pinned 100 vs 97 s. The Paladin kill differences of the on arm lie inside that band; its pinned time (+16 s at clvl 14, +25 s at clvl 18, about 15 to 40 percent) is above the A/A pinned noise but is a handful of 5 to 10 s episodes in one cell each (U: not repeated). The Sorceress is bit for bit the same in both arms apart from the log lines: the score fired (15 and 14 times) but the actions it chose were the ones the old rules chose anyway.

## What the rows were (CHEATED/IMPOSSIBLE setup, mechanics and direction only)
Blood Moor, 20 Fallen and 8 Zombies spawned beside the hero, life 35 percent (set last, read back), 2 healing and 6 mana potions, T10 kit, no merc, 8 virtual minutes (docs/probes/dangerscore-2026-12.rows.json). The Paladin met the pack with 4 to 6 town portals per cell in both arms; the hero never died because the town portal and potions of the existing rules were enough. The Sorceress never needed a retreat at all.

## Other results of the card
- Setup defect found and fixed (V, live on the lab, Paladin clvl 14): `life_pct` was applied before the points, the gear and the second full-life fill, so the hero started at 73 to 100 percent; it is now the last setup write with a read back (a frame is stepped first, because the game's hurt path lands on the next frame), start read 35 percent. Test: `TestLifePctSurvivesTheLaterFills` (two classes, fails on the old order).
- First step of the card (V, extracted monstats and monlvl tables): the damage columns are percentages of the monlvl DM row. Andariel Normal: 76 to 238 percent of row 12 (8) is 6 to 19 physical, 12.6 mean; the measured 17 to 23 per hit is 37 percent above that mean, so the physical term alone does NOT fit; with her poison slot (100 percent, 33 percent of the row, 2.6) the model gives 15.2, 24 percent under the measured mean 20 and inside 30 percent. `TestDangerAndarielHitMatchesTheMeasuredHit`.
- Finding for other owners (V, same tables): `MonsterDps`, `ShooterPeak` and the readiness `TopHit` read those columns as points, about 12 times too high at level 12 (the cast guard is therefore far stricter than its knob text says). Not changed here.

## Not shown, still open
Whether the score would prevent a death: needs a row where the old rules die (no portal, no potions, a pack that kills a clvl 14 hero in 10 s). Attack frames per monster and the hero's defence are not modelled (knobs). Nightmare and Hell elemental columns are not read.
