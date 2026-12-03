# Sorceress energy variant, second seed (13), 2026-12-02 (card sorcseed13)

> status: both runs finished, judged. Tags: V = read from the result JSON or the bot log of the run, S = reading of V numbers, U = not checked. Follows [sorceress-energy-trial-2026-12-01.md](sorceress-energy-trial-2026-12-01.md) and [sorceress-rerun3-2026-12-01.md](sorceress-rerun3-2026-12-01.md) (seed 12).

## 1. Launch (same as the seed 12 runs, only the seed differs)

One at a time on the lab d2d, headless Proving Ground slot, fresh EARNED clvl 1 Sorceress, no setup write, nice 19, load average below 12 at start:
`D2SCEN_KNOBS=route.manaKitFit=1 PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab data> nice -n 19 tools/provingground/run.sh -id <row> -class Sorceress -seed 13 -parallel 1 -out <dir>` for rows `loadout.sorceress-energy-fresh` (bot `4c7b93c49`, 00:49 to 03:06 EST) then `loadout.sorceress-example-fresh` (the default table; bot tree identical, HEAD `06bdd2cbe` only adds the card; 03:07 to 05:18 EST). The energy row lists only seed 12 in its matrix; `-seed 13` selects it anyway (V, the result row says seed 13). The seed 12 bot was `41a2118be`; this run uses current main, so the pair is like for like within seed 13 but the bot differs from seed 12 (U for the effect of that difference). The stall diagnosis doc named in the brief (branch agent/sorcstall) did not exist in this checkout and was not read.

## 2. Results (V)

Both runs: virtual 1800 of 1800 min, not cut by wall time (8213 s and 7904 s), writes after start 0 (`no_writes` assert, V), status RED only because no `Ice Bolt` kill line exists (clvl 20 and 19 never reach that row; same reason as seed 12).

| measure | energy s13 | baseline s13 | energy s12 | baseline s12 |
|---|---|---|---|---|
| first minute at clvl 12 / 14 / 15 | 189 / 265 / 322 | 247 / 333 / 451 | 203 / 275 / 471 | 247 / 436 / 544 |
| clvl 16 at minute | 422 | 565 | 700 | 985 |
| clvl 17 at minute | 623 | 783 | 1221 | 1595 |
| clvl 18 / 19 / 20 | 836 / 1141 / 1404 | 966 / 1327 / - | not reached | not reached |
| final clvl, xp | 20, 566201 | 19, 501589 | 17 | 17 |
| deaths | 1 (minute 1016, clvl 18) | 0 | 2 | 1 |
| max mana / max life at end | 121 / 197 | 71 / 234 | 109 at clvl 16 / 164 | 65 at clvl 16 / 212 |
| "mana potions < 2" blocks | 565 | 525 | 370 | 340 |
| Teleport lines | 389 | 46 | 0 | 0 |
| Catacombs (area 37) minutes | 12 | 23 | 0 | 0 |
| Barracks (area 28) minutes | 16 | 3 | 45 | 44 |

Mercenary: no `claiming the free rogue` or `claimed free rogue` line in either seed 13 run (V, 0 lines), so the mercenary was never hired and has no dead time to measure (the seed 12 rerun3 claimed one at clvl 14; reason for the missing claim here not investigated, U).

## 3. Verdicts

- Stall check (clvl 16 by minute 800, clvl 17 by 1300): energy passes (422, 623); the baseline passes too on this seed (565, 783). On seed 12 energy passed (700, 1221) and the baseline failed (985, 1595). So seed 13 does not show the stall for the default table (S, seed dependent).
- Did the energy gain repeat: yes in direction. Energy was earlier at every clvl from 12 to 19: clvl 16 at 422 vs 565 (25 percent), 17 at 623 vs 783 (20 percent), 19 at 1141 vs 1327 (14 percent); final clvl 20 vs 19, xp 566201 vs 501589 (S). Seed 12 gave 700 vs 985 and 1221 vs 1595.
- Costs: about 37 less max life (197 vs 234), one death (clvl 18) against none; mana-potion blocks not lower (565 vs 525), same as on seed 12 (S).
- Two seeds, one run each, bot differs from seed 12: a direction check, not a rate; deaths 0 vs 1 is within noise.

Raw: logs and results stay on the worker host in the lab dir `sorcseed13` (out-energy, out-example); not committed.
