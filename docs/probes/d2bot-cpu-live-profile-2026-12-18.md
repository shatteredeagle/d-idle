# d2bot live CPU profile, 2026-12-18 (card d2botprof)

> status: PROFILE RUN, not a gate run. Follow-up of the code read in `docs/probes/d2bot-cpu-profile-2026-12-18.md` (section 5 checklist). Not a measured run; no weight for any gate.

Tags: V = read from the profile files in the lab run dir `GQP3/profile` (`top-cum-w1.txt`, `top-cum-w2.txt`, `top-flat-w1.txt`, `top-flat-w2.txt`, `ps-w1.txt`, `ps-w2.txt`, `cpu-w1.pprof`, `cpu-w2.pprof`). R = reported by lane-lab, not re-read. U = unverified.

## Setup (R)
- Slot Pal 6165, arm GQP3, pin `0ecc4857b`, `D2BOT_PPROF_HTTP=1`, a 60 s CPU profile per window through the pprof listener. No extra slot, no restart of running slots.
- Quiet host: load 6 to 10 (R); the end-of-window load of w2 is 8.35 8.29 8.62 (V, `ps-w2.txt`).

## Windows
| | Window 1 | Window 2 |
|---|---|---|
| Start (V) | 2026-12-18 03:23:59 | 2026-12-18 03:48:12 |
| Game state (R, w2 also V) | game start area 1, clvl 1, bot not idle | "Fighting in Tower Cellar Level 3", area 23, clvl 15 |
| pprof total samples (V) | 68.68 s over 60 s = 114.46% of a core | 98.92 s over 60 s = 164.86% of a core |
| `ps` d2bot (V) | 99.6, 107, 106, 110% | 161, 160, 160, 160% |
| `ps` d2d (V) | 58.1, 50.7, 44.7, 44.9% | about 45% (R) |

Before (last night, loaded host, one snapshot at 00:22, load 26 to 28; R): d2bot 110 to 125%, d2d 30 to 45%. After (this run, quiet host): d2bot 100 to 110% idle-ish, about 160% fighting; d2d 45 to 58%. So a quiet host did not make d2bot cheaper.

## Top 10 by cumulative time (V, copied from `top-cum-w1.txt` and `top-cum-w2.txt`)
The first rows are call-chain roots (goroutine entry points), so they overlap.

Window 1 (total 68.68 s):
| cum | cum% | function |
|---|---|---|
| 36.33s | 52.90% | internal/bot.(*Runner).safeStep |
| 36.32s | 52.88% | internal/bot.(*Runner).Run |
| 36.30s | 52.85% | main.runD2D.func22.1 |
| 36.30s | 52.85% | main.runRecovered |
| 36.29s | 52.84% | main.goSafe |
| 36.27s | 52.81% | main.runD2D.func22 |
| 34.54s | 50.29% | internal/bot.(*Runner).step |
| 29.40s | 42.81% | internal/bot.(*Runner).runGoalShadowed |
| 29.39s | 42.79% | internal/bot.(*Runner).runGoalArb |
| 29.36s | 42.75% | runtime.systemstack |

Window 2 (total 98.92 s):
| cum | cum% | function |
|---|---|---|
| 45.14s | 45.63% | runtime.gcBgMarkWorker |
| 30.85s | 31.19% | main.goSafe |
| 30.85s | 31.19% | main.runRecovered |
| 30.81s | 31.15% | internal/bot.(*Runner).Run |
| 30.81s | 31.15% | internal/bot.(*Runner).safeStep |
| 30.80s | 31.14% | main.runD2D.func22.1 |
| 30.79s | 31.13% | main.runD2D.func22 |
| 30.75s | 31.09% | runtime.systemstack |
| 30.73s | 31.07% | internal/bot.(*Runner).step |
| 30.57s | 30.90% | internal/bot.(*Runner).runGoalArb |

Further rows of the same files (V), below the top 10:
- GC background mark workers: runtime.gcBgMarkWorker 26.79 s (39.01%) in w1 and 45.14 s (45.63%) in w2, i.e. 39 to 46% of samples; runner step 31 to 50% (`Runner.step`: 50.29% w1, 31.07% w2).
- internal/combat.Friendlies 13.26 s (19.31%) cum in w1, 16.22 s (16.40%) in w2; its callee friendlyKind 18.48% w1, 15.44% w2; in w2 Friendlies runs under observeKills (15.02%).
- Runner.sweepPass 16.19 s (23.57%) w1, 25.21 s (25.49%) w2.
- d2denv.(*LateClock).Sleep 8.85 s (12.89%) w1, 21.19 s (21.42%) w2 (a pacing sleep that shows up as CPU, see below).
- runtime.mallocgc 17.40% cum in w1.
- Flat top (V, `top-flat-*.txt`): w1 tryDeferToSpanScan 7.83%, scanObject 5.71%, scanObjectsSmall 5.27%; w2 `runtime.(*bucket).mp` 16.67% flat (17.97% cum), tryDeferToSpanScan 5.76%.
- w2 also shows runtime.mProf_Flush / mProf_FlushLocked 20.36% cum and (*bucket).mp 16.67% flat.

## Reading
- The CPU is allocation and garbage-collection work, not scheduling or a hot loop: GC mark workers are 39 to 46% of samples, and the top flat entries are GC scan functions (V). Application code above that is the per-step observe and friend-or-foe classification (combat.Friendlies, friendlyKind) and the sweep pass, all of which allocate.
- `runtime.(*bucket).mp` at 16.7% flat in w2 plus mProf_Flush at 20% cum is the memory-profile bucket code. U: whether this is a profiler artifact of `MemProfileRate` with the pprof listener on (it would inflate w2 and not exist in a normal run). The `ps` figures are taken from the same process, so the 160% in w2 may be partly this; the w1 `ps` (about 100 to 110%) has only 3.4% cum in (*bucket).mp and is the cleaner number.
- Conclusion: d2bot is not cheaper on a quiet host; the CPU is allocation and GC work, not scheduling. The fix direction is fewer allocations per step (the follow-up card d2botgc, TASK-75035), not a poll-interval change.

## Not covered
- No d2d profile (only d2bot was profiled); no idle-in-town window (w1 was a bot not idle at clvl 1, so there is no true idle baseline); no profile without the pprof listener, so the artifact question stays open. The slot was left running as it was.
- Earlier code-read doc: `docs/probes/d2bot-cpu-profile-2026-12-18.md`.
