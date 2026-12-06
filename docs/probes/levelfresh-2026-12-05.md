# Fresh to clvl 18 leveling, farmSchedule off against on (card levelfresh)

> status: PARTIAL (2026-12-06). Row `level.fresh-clvl18`, runner `tools/provingground/levelfresh.sh`. Tags: V = run live, U = not run. Numbers are game minutes (the `minute` log lines); `levelfresh.sh report DIR` prints them.

## Verified live (V)
- The row stops itself at clvl 18 and writes the `leveling` record: Sorceress 1902, schedule off (M1): reached at game minute 1788, 2,728,648 ticks, 2 deaths; first minute of clvl 10/14/18 = 205/382/1788 (clvl 17 at 1154). The result json carries `leveling` {target, reached, min_to_target, pace_min, ticks_to_target, deaths, clvl_at_min}. The run status is RED only because of the assert `potion-not-drunk` (wanted 0 hits, got 1), not the stopper.
- clvl 17 to 18 is the slow part: 634 minutes of the 1788.

## Results (Sorceress, budget 28800 s wall; numbers at the last fetch)
| seed | arm | host | state | game min | clvl | deaths |
|---|---|---|---|---|---|---|
| 1902 | off | M1 | REACHED 18 | 1788 | 18 | 2 |
| 1900 | on | M4 | cut by 7200 s default ttl (old run) | 1296 | 17 | 6 |
| 1900 | off | M4 | censored, still running at fetch | 2110 | 17 | 8 |
| 1904 | off | worker host | censored (hand-off) | 1028 | 17 | 4 |
| 1904 | on | worker host | censored | 755 | 16 | 8 |
| 1905 | off | worker host | censored | 1153 | 17 | 0 |
| 1905 | on | worker host | censored | 970 | 16 | 1 |
| 1902 | on | M4 | censored, started 05:19 | 514 | 15 | 0 |
| 1903 | off | M1 | censored, started 05:31 | 382 | 14 | 0 |
| 1901 off/on, 1903 on | | | not run (labs full) | | | |
| 1900 on (new ttl) | | Win | stopped: owner using the PC at 53 min | 53 | 5 | 0 |
| Paladin 1905 on | | Win | stopped (rc 137) at 249 min | 249 | 12 | 0 |

## Reading (U: censored runs, one complete cell, no off/on pair finished)
- Time to clvl 14 (same seed, off vs on): 1904 310 vs 271, 1905 268 vs 429, 1900 341 (off) vs 416 (on, old run). No consistent sign; early leveling is mostly seed noise.
- Reaching clvl 18 takes 1800 to 2100+ game minutes; the earlier runs were cut by the 7200 s default. A run needs about 2.5 to 4 hours wall on a loaded host.
- Hosts: the Windows PC lab stops whenever the owner uses the PC (two runs voided); M4 admission was full of other jobs most of the night.

## Open
- The pair-wise off/on comparison needs the remaining runs to finish; the censored rows above are lower bounds. Rerun: `levelfresh.sh HOST off|on Sorceress SEED` (ttl 28800). Paladin was not run (default Paladin has an active v3 plan, an A/A pair).
- `tools/labwin.sh run` leaves `/tmp/labvenus-tree-JOB.tgz` (about 268 MB) when the lab is busy (exit 4 after `put` fails, line 71-72); needs a trap to remove it. Not in this card's owns.
