# Sorceress with quest-board taps and the live mercenary, 2026-12-02 (card sorcproof4)

> status: seed 12 pair finished and judged; seed 13 pair NOT run (the first pair ended 15:17 EST, past the 14:00 cutoff in the brief). Tags: V = read from the result JSON or bot log of the run (or from the named probe doc), S = reading of V numbers, U = not checked. Compares with [sorceress-seed13-2026-12-02.md](sorceress-seed13-2026-12-02.md) and [sorceress-rerun3-2026-12-01.md](sorceress-rerun3-2026-12-01.md).

## 1. Launch (V)

One at a time, headless Proving Ground slot, fresh EARNED clvl 1 Sorceress, no setup write, nice 19, load average 13.6 at both starts, bot = main `51f92ec8c` (card sorcboard merged):
`D2SCEN_KNOBS=route.manaKitFit=1 PG_DIR=<lab dir>/w-<tag> PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=sorcproof4 nice -n 19 tools/provingground/run.sh -id <row> -class Sorceress -seed 12 -parallel 1 -out <dir>` for `loadout.sorceress-quests-fresh` (default table, 08:42 to 12:30 EST, wall 13708 s) then `loadout.sorceress-quests-energy-fresh` (12:30 to 15:17 EST, wall 9981 s), started through `tools/agentrun.sh sorcproof4 --ttl 40000`. Budget is the rows' own: 1800 virtual minutes (not the 1200 of the brief); both ended at about minute 1787 (1785 and 1788 minute lines), not cut by wall time (wall cap 600 min). Writes after start: 0 in both (`no_writes` assert ok, V).

## 2. Results (V), seed 12

Reference columns come from the two probe docs: rerun3 = default table, bot `41a2118be`, no tap driver; energy s12 = energy trial numbers as quoted in the seed13 doc. The seed13 columns are a different seed and bot (U for the effect).

| measure | default + quests | energy + quests | rerun3 default s12 | energy s12 (no taps) | default s13 | energy s13 |
|---|---|---|---|---|---|---|
| clvl at minute 422 / 565 / 700 / 985 / 1200 | 14 / 14 / 15 / 15 / 16 | 15 / 15 / 16 / 16 / 17 | not in doc | not in doc | S: 14 / 16 / 16 / 18 / 18 | S: 16 / 16 / 17 / 18 / 19 |
| first minute at clvl 10 / 15 | 147 / 573 | 150 / 420 | - / 544 | - / 471 | - / 451 | - / 322 |
| first minute at clvl 16 / 17 | 1118 / 1702 | 662 / 1061 | 985 / 1595 | 700 / 1221 | 565 / 783 | 422 / 623 |
| first minute at clvl 18 / 19 | not reached | 1357 / not reached | not reached | not reached | 966 / 1327 | 836 / 1141 |
| final clvl, xp | 17, 280062 | 18, 383315 | 17, 297545 | 17 | 19, 501589 | 20, 566201 |
| deaths (minute, clvl) | 1 (139, 9) | 2 (414, 14; 709, 16) | 1 | 2 | 0 | 1 |
| merc claim (minute, clvl) | 341, 13 | 498, 15 | 14 (clvl) | 0 lines | 0 lines | 0 lines |
| zone entries with merc alive | 311 of 1257 (25 %) | 484 of 1455 (33 %) | - | - | - | - |
| merc deaths / revives / revive gold | 14 / 13 / 13680 | 15 / 15 / 22260 | - | - | - | - |
| max life at end | 212 | 175 | 212 | 164 | 234 | 197 |
| max mana at end | 67 | 117 | 65 | 109 | 71 | 121 |
| "mana potions < 2" blocks | 388 | 386 | 340 | 370 | 525 | 565 |
| Teleport lines | 0 | 92 | 0 | 0 | 46 | 389 |
| Catacombs (37) minutes | 0 | 12 | 0 | 0 | 23 | 12 |

The seed13 clvl-at-minute cells are derived by me from that doc's first-minute rows (S, not read from a log). The merc "alive share" counts `zone entry` lines whose `merc` field is `alive` (the rest are `none`, before the claim, or dead). Final area spread: default reached areas up to 28 only; energy reached 29 to 37 (areas V from the minute lines).

Row status: both RED. Failing asserts in both: no Ice Bolt, Ice Blast, Glacial Spike kill and no Energy Shield buff line (clvl 17 and 18 never reach them; same as before). Also in both: the new assert `quest claimed ... sisters_burial_grounds` FAILED although `merc: claimed free rogue` and `claim verified` appear once in each log, so the free Rogue was claimed but the quest-claimed log line the row expects is absent (cause not investigated, U). Default run also hit the Teleport assert (no teleport at clvl 17) and the invariants `life-zero-alive` and `potion-not-drunk` (not looked into, U).

## 3. Verdict (S)

- Did the quest flow and the live merc change the stall? Not for the default table. clvl 16 came at minute 1118 and 17 at 1702, later than rerun3 (985, 1595) and far from seed 13 (565, 783); the claim happened late (minute 341 at clvl 13) and the merc was alive on only a quarter of zone entries, dying 14 times with 13 paid revives (13680 gold, plus 181 `revive skipped (gold)` lines). Nothing here shows the free Rogue lifting the default table over the clvl 15 to 16 wall; the default stall on seed 12 stays (clvl 16 by 800 fails, 17 by 1300 fails).
- Energy with quests: clvl 16 at 662 and 17 at 1061 pass both stall checks (16 by 800, 17 by 1300), 18 reached at 1357; better than energy without taps on the same seed for clvl 17 (1061 vs 1221), about the same for clvl 16 (662 vs 700). It also teleported (92 lines) and entered Catacombs, which the default run never did. Whether the merc contributed is not separable from this pair (no energy run without taps on this bot; U).
- Did it change the energy-vs-default comparison? No, it kept the direction and widened the gap on seed 12: energy was earlier at every clvl, clvl 16 at 662 vs 1118 (41 percent earlier), 17 at 1061 vs 1702 (38 percent), final clvl 18 vs 17, xp 383315 vs 280062. Without taps on seed 12 the gap was 700 vs 985 and 1221 vs 1595. Costs repeat: about 37 less max life (175 vs 212), one more death (2 vs 1), mana-potion blocks equal (386 vs 388), more merc revive gold (22260 vs 13680).
- For the decision on making energy the default: the second seed shows energy ahead too (seed13 doc), and this pair shows it ahead with the quest flow and merc active; the unchanged costs are life and one extra death. One seed per arm here, bot differs from earlier probes: a direction check, not a rate. The seed 13 quests pair was not run.

Raw logs and results stay on the worker host in the lab dir `sq4` (out-def-12, out-en-12); not committed.
