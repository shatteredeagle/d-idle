# E12 round 3 probes P3 to P7 (architecture review)

Reader: Sonnet agent E12. Read-only; nothing committed, no game run, no sudo, no ptrace. Repo checked out detached at origin/main `5e10a3626a` (fetched 2026-12-20). Tags: V = checked by me (command or file:line), S = read in a doc, U = not checked. Units: purse is `gold` (carried gold) on the `"msg":"minute"` lines of the bot.log; each minute line is one VIRTUAL game minute, so "n" below is virtual minutes spent at that clvl. Potion gaps are VIRTUAL seconds (wall time of each `combat potion` line mapped to the `vtMs` of the surrounding `tick` lines, linear interpolation). Scripts and raw outputs: `scratch/p3.py`, `p5.py`, `p5b.py`, `p6.py`, `p7/main.go`. The decompressed RN6180 log and the d2arbiter binary were deleted from scratch after use.

## P3. Purse time series, clvl 8 to 20 (V)

Median `gold` per clvl, one cell = median (n virtual minutes at that clvl). K = arm killed Andariel, N = did not. Arm dirs: Sorceress under `night-2026-12-18-L/`, Paladin arm F under `night-2026-12-18/F/`. RG3-6196 is the live (uncompressed) log, read as of now.

| arm | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 | 16 | 17 | 18 | 19 | 20 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Sorc RN6180 K | 252 (19) | 324 (50) | 306 (56) | 231 (69) | 190 (43) | 321 (54) | 74 (58) | 103 (143) | 46 (318) | 40 (543) | 42 (453) | 36 (309) | - |
| Sorc RN6181 K | 330 (27) | 330 (33) | 510 (32) | 580 (65) | 154 (58) | 284 (79) | 47 (140) | 114 (121) | 60 (195) | 53 (341) | 34 (543) | 46 (208) | - |
| Sorc RG3-6198 K | 520 (45) | 328 (28) | 489 (39) | 862 (72) | 312 (48) | 257 (40) | 484 (87) | 51 (192) | 48 (263) | 38 (415) | 67 (584) | 712 (14) | - |
| Sorc RN6178 N | 402 (28) | 470 (40) | 332 (41) | 482 (43) | 247 (50) | 320 (48) | 137 (77) | 48 (142) | 54 (189) | 57 (158) | 56 (409) | 67 (592) | 28 (1351) |
| Sorc RN6179 N | 367 (37) | 501 (35) | 371 (56) | 470 (64) | 310 (58) | 61 (75) | 121 (104) | 101 (109) | 129 (193) | 94 (258) | 49 (767) | 50 (680) | 29 (474) |
| Sorc RG3-6196 N (live) | 596 (38) | 540 (28) | 530 (43) | 444 (79) | 227 (56) | 344 (57) | 63 (117) | 114 (197) | 42 (355) | 46 (457) | 76 (406) | 50 (476) | - |
| Pal 6120 K | 961 (26) | 75 (19) | 870 (16) | 923 (15) | 701 (32) | 749 (65) | 1176 (34) | 937 (44) | 2678 (50) | 4417 (107) | 2281 (9) | - | - |
| Pal 6140 K | 647 (25) | 390 (13) | 584 (15) | 654 (22) | 370 (22) | 950 (60) | 1096 (36) | 2020 (38) | 3164 (81) | 1284 (10) | - | - | - |
| Pal 6141 K | 688 (23) | 426 (22) | 925 (18) | 580 (27) | 911 (37) | 617 (20) | 801 (48) | 791 (40) | 3062 (77) | 3000 (91) | 1209 (6) | - | - |
| Pal 6142 K | 744 (18) | 717 (20) | 717 (14) | 661 (23) | 433 (23) | 311 (30) | 734 (50) | 3216 (41) | 3685 (48) | 3592 (95) | 2906 (8) | - | - |

Pooled medians of the per-arm medians (V, from the table): Sorceress clvl 8 to 12: about 330 to 520 (range of cells 154 to 862); clvl 13: 61 to 344; clvl 14: 47 to 484 (five of six under 140); clvl 15 to 19: 34 to 129 in 28 of 30 cells. Paladin clvl 8 to 14: 311 to 1176 (one 75 cell with n=19); clvl 15: 791 to 3216; clvl 16 to 17: 1284 to 4417.

Reading (V for the numbers, U for causes):
1. The Sorceress purse falls into the poor regime (under about 140) at clvl 14 or 15 in all six arms, killers and non-killers alike (first cell under 140: RN6180 14, RN6181 14, RG3-6198 15, RN6178 14, RN6179 13, RG3-6196 14). The regime is therefore visible from clvl 14, about 2 clvl before the Andariel gate at 16. Killers and non-killers are not separable by purse at any clvl 8 to 19 (RG3-6198 has 484 at clvl 14 and 712 at clvl 19 with n=14; the other killers sit at 34 to 60 like the non-killers).
2. At clvl 8 to 12 Sorceress and Paladin are close in order of magnitude (hundreds), the Paladin higher by about 1.5 to 2x in most cells (Pal 580 to 960 against Sorc 190 to 580). The divergence is not visible at 8 to 12 on a single cell; it is the sign of the step at 13 to 15.
3. The Paladin does not drop at 14; it stays 300 to 1200 until clvl 14 and steps up to 2,000 to 4,400 at clvl 15 or 16. Why it steps up (sells, drops, area) is U.
4. Sample sizes: Paladin clvl cells have n of 6 to 107 minutes (the Paladin levels in about 5.3 game hours, so the whole 8 to 14 stretch is under 3 virtual hours); Sorceress cells at 8 to 13 have n 19 to 79. One cell per arm per level; no cell is a trend by itself.

## P4. arbiter.Replay on RN6180 (V)

Command (V): `go build -o scratch/d2arbiter ./cmd/d2arbiter` (nice 19, one package), then `./d2arbiter scratch/rn6180.log` on the zstd-decompressed bot.log of `night-2026-12-18-L/RN6180` (224 MB; it has 7,730 `tick` lines, so the replay uses those and skips the minute lines, `internal/arbiter/replay.go:19-22`). No `-follow`: the arbiter sees the logged hero and only the divergence lines and counters are meaningful (`replay.go` header comment). Run time 2.3 s.

Header (V): `ticks 7730, logged area changes 1938, arbiter area changes (follow) 0, travel refusals 184`.
Per family diverged/ticks (V): `chores=214/1373 level=403/1380 player=2/2 quest=2912/2912 recovery=516/1000 panics=0`.

The tool prints rate-limited divergence lines (`LogGapSec` 60): 1,500 lines over about 150,000 virtual seconds (41.7 virtual hours). I grouped them by (chain family, arbiter family, reason with numbers stripped). Top 10, count = printed lines (so one line is at least 60 virtual seconds of that divergence):

| # | lines | chain chose | arbiter would choose (its stated reason) | first to last virtual second |
|---|---|---|---|---|
| 1 | 756 | quest | level/sweep ("nothing else wanted: level the hero") | 674 to 150167 |
| 2 | 212 | quest | resupply/refill ("belt N under N") | 10277 to 148138 |
| 3 | 153 | chores | level/sweep ("nothing else wanted: level the hero") | 1027 to 149521 |
| 4 | 119 | level | recovery/farm_gold ("broke: recovery farm") | 16 to 148919 |
| 5 | 106 | recovery | resupply/sell ("broke, belt N under N: sell N items first") | 34069 to 144150 |
| 6 | 36 | chores | recovery/farm_gold ("broke: recovery farm") | 570 to 148732 |
| 7 | 27 | quest | recovery/farm_gold ("broke: recovery farm") | 15968 to 148939 |
| 8 | 25 | level | resupply/sell ("broke, belt N under N: sell N items first") | 34258 to 143754 |
| 9 | 18 | level | resupply/refill ("belt N under N") | 2575 to 130042 |
| 10 | 17 | recovery | resupply/refill ("belt N under N") | 68672 to 143258 |

Remaining: 11 lines quest to resupply/sell, 10 recovery to level/sweep, 2 level to trip/chores, 1 player to level/sweep, 1 lease line.

What the arbiter wanted, in words:
- Rows 1, 3, 10 (recovery to level): the arbiter's quest source is quiet on all 2,912 ticks and its default is the leveling filler. This matches `docs/arbiter.md:69`, which says `ObjectiveArea` is empty in the adapter (S, stale text possible). The log's `objectiveArea` field is "" in the sample tick line (V, first tick line). So the 756-line divergence "the chain quests, the arbiter would level" is mostly the arbiter not seeing a quest objective, not a rival decision.
- Rows 2, 5, 8, 9, 10 (any family to resupply, 360 lines): the arbiter wants a belt refill or a sell-first when "belt under N" and broke. This is the supply regime P3 shows: from clvl 14 the purse is under about 140.
- Rows 4, 6, 7 (to recovery/farm_gold, 182 lines): "broke: recovery farm". The first one is at virtual second 16 (the very first minute), so on a fresh hero with 3 gold it already asks for a gold farm; last at 148,919 s. Whether farming gold would help a hero at clvl 14 or above is U (the replay never follows).
- Row 5: the chain is in recovery and the arbiter would sell first (106 lines, from virtual second 34,069): the arbiter and the chain disagree on the order inside the poverty branch.
- Limit (S, replay.go): without `-follow` this lists disagreement, not benefit; the log never says if the arbiter's choice would have helped.

## P5. Double drinks on the 27 current-code Paladin logs (V)

Set (V): the 27 EARNED, current-code Paladin arms of E7 (DMG 3000 to 3005 plain and dmgfix = 12, F 6120/6140/6141/6142 = 4, GD2 6144, GH1 to GH6 = 6, GP 6143, GQP1 to GQP3 = 27; selected from `e7_rows2.json` by arm name and run_label Earned). Method (V, `scratch/p5.py`, `p5b.py`): every `"msg":"combat potion"` line (kind, life, wall time) gets a virtual time by interpolating wall time to `vtMs` of the `tick` lines; a double = two consecutive potion lines of the same kind less than 1.0 virtual s apart. Rate = doubles per 100 `combat potion` lines of the arm (all kinds, mana included).

| set | arms | combat potion lines | same-kind pairs under 1 vs | per 100 potion lines |
|---|---|---|---|---|
| Paladin current code, pooled | 27 | 5,544 | 782 | 14.1 |
| per arm, min / median / max | 27 | 153 to 253 per arm | | 8.4 / 14.7 / 18.3 |
| Sorceress RN6180 (same method) | 1 | 2,148 | 146 | 6.8 |
| Sorceress RT6187 (same method, log now final) | 1 | 2,159 | 97 | 4.5 |

The task's comparison figures (RN6180 8.8 percent, RT6187 3.0 percent) do not reproduce with this method (6.8 and 4.5); the difference may be the denominator or the interpolation (U which; `tick` lines are at most 1 per virtual second, so a gap under 1 vs is at the edge of the time resolution; DMG pins have 1,100 to 2,500 tick lines per arm, which is the coarsest case). E9's own cut (V, E9 section 3.1) counted life potions only: 156 of 1,200 (13.0 percent) for RN6180. With the same life-potion cut (healing plus rejuvenation, any pair under 1 vs, per life potion) my method gives RN6180 171 of 1,200 = 14.2 percent, close to E9's 13.0, and RT6187 138 of 1,296 = 10.6 percent, and the 27 Paladins 976 of 4,556 = 21.4 percent.

Reading: on every definition the current-code Paladin double-drinks more often than either Sorceress arm: 14.1 per 100 potion lines against 6.8 and 4.5, and 21.4 percent of life potions against 14.2 and 10.6. Every one of the 27 arms (8.4 to 18.3) is above RT6187 (4.5) and 26 of 27 are above RN6180 (6.8). The Paladin drinks more potions per game hour in total (153 to 253 lines per arm in about 5 to 8 virtual hours), so the share is high on top of a higher drink rate.

Heal plus rejuvenation pairs (consecutive potions of the two life kinds, V): Paladin pooled 356 pairs (6.4 per 100 potion lines), of which 195 (54.8 percent) are under 1 vs apart and 241 (67.7 percent) fall between the same two `tick` lines (same tick); same-tick pairs are 4.3 percent of all Paladin potion lines. Sorceress: RN6180 63 pairs, 42 under 1 vs, 51 same tick (2.4 percent of its lines); RT6187 91 pairs, 54 under 1 vs, 74 same tick (3.4 percent).

Limit: the same-tick test uses tick lines at most 1 vs apart, so "same tick" means within the same tick line interval (up to 1 vs), not the same bot tick. U whether the pairs are two emitters (guard reflex plus fight loop) or one emitter; the logs' `combat potion` line has no source field (V, sample line: `kind, col, life, mana`).

## P6. d2d CPU against process lifetime (V, live, the worker host)

Method (V): `scratch/p6.py`, run at nice 19 for 239 s on the lab host (the worker host; load average 17), sampling `/proc/<pid>/stat` (utime plus stime) of every `d2d.line*` process once a second; no sudo, no ptrace. Seeds 6186 to 6197 were live (seven arms). 61 distinct d2d processes appeared in 239 s.

Finding 1, the lifetimes (V): this is not the usual "one d2d per arm for hours". On seed 6186 there were 16 consecutive d2d processes in 239 s with lifetimes of 34, 12, 11, 23, 5, 9, 12, 32, 20, 13, 13, 17, 11, 6, 8 s and one alive at the end; on seed 6196, 10 processes (25, 91, 16, 15, 13, 14, 27, 18, 6 s, one alive). Of the 47 fully observed processes the median lifetime was 15 s (max 112 s) and the median total CPU 12.4 CPU-seconds. So in this window the d2d startup happens about every 4 s per arm. Why they restart (a failsafe ladder, a crash loop, or the arm launcher) is U; the RT6186 bot.log tail shows a normal start (level 1 map load) and I did not read further. This is a live observation of the lab at 20:15 to 20:19, not of an earlier night.

Finding 2, CPU by process age, all processes pooled (V), CPU cores = CPU seconds per wall second:

| process age | CPU-seconds | process-seconds | cores |
|---|---|---|---|
| 0 to 5 s | 287.2 | 253 | 1.14 |
| 5 to 15 s | 277.6 | 367 | 0.76 |
| 15 to 30 s | 214.8 | 277 | 0.78 |
| 30 to 60 s | 218.1 | 307 | 0.71 |
| over 60 s | 277.8 | 412 | 0.67 |

Per process (V, examples): of the 61 processes the first 5 s runs at 1.2 to 1.8 cores for most young processes, then 0.6 to 0.9. Three consecutive processes of seed 6186 (pids 24483, 27481, 29991): age 0 to 5 s 1.40, 0.89, 1.06 cores; 5 to 15 s 1.11, 0.66, 0.99. The processes older than 60 s (pids 13217, 25824, 26551, 30667, 45697, 58922, 77823, 3429 and others) run 0.53 to 0.83 cores at 60 to 120 s and 0.69 to 0.70 at 120 to 300 s (13217, 30667).

Reading: startup costs about 0.4 to 0.5 core above steady state for the first 5 s (about 1.14 against 0.67 steady), so about 2 to 3 CPU-seconds per start over steady. Steady CPU of an old d2d is about 0.65 to 0.7 core. With a 15 s median lifetime a restarting arm spends about a third of the total d2d CPU in the first 5 s (287 of 1,276 CPU-s, 22.5 percent, in this sample, and the restarting slots burn about 1.0 cores each against 0.67 for a steady one). d2d startup does not dominate a steady arm (the 5 s excess is a few CPU-seconds in hours) but does dominate CPU in an arm that restarts every few seconds. E11 (S) measured 52 percent CPU for RT6187 d2d (14 s of 34 s): consistent with a young d2d.

## P7. Blocking waits without a context (V by AST pass plus reading)

Method (V): a small Go AST program (`scratch/p7/main.go`, stdlib only, run with `go run`) listed every `.Sleep(` and `.sleep(` call in non-test files of `internal/bot`, `internal/combat`, `internal/town`, `cmd/d2bot` (129 sites; internal/bot 16, internal/combat 50, internal/town 23, cmd/d2bot 40 by plain grep) with the enclosing function, whether it takes a `context.Context`, and the enclosing loop conditions. Then I read the loops. Only 7 raw `time.Sleep(` call sites exist in these dirs (cmd/d2bot only); every other wait goes through `e.Clock.Sleep(d)` (gclock Scaler.Sleep / `LateClock.Sleep` stepping the Pacer, `internal/gclock/gclock.go:86-90`, `internal/d2dinput/pacer.go:108-130`). `Clock.Sleep(d)` itself takes no context: V that no Sleep is cancellable; a cancelled action returns at the next ctx check after the Sleep ends.

Result for the stall hypothesis (V): I found no wait in these four directories that is unbounded or that holds the acting goroutine for minutes on its own. Of the 65 sleeps inside loops, only 7 sit in functions with no ctx parameter, and all 7 are bounded retries of at most about 4 s total. Every other loop either tests `ctx.Err()` or sleeps through a context-aware helper, and every deadline loop is bounded by a game-time deadline of 2 s to 30 s. `docs/probes/waits-audit.md` (S) reaches the same classification (16 OK, 2 BROKEN fixed). What can hold the acting goroutine for minutes is an action bounded by its step timeout, not a single wait: `runAction` runs `f(tctx)` synchronously on the acting goroutine (`internal/bot/loop.go:439`), with the timeout from `TravelTimeoutSec` 300 s, `SweepTimeoutSec` 240 s, `TownTimeoutSec` 180 s (S, comments at `internal/bot/config.go:33-35`), and `RecoverTimeoutSec` 60 s; those apply in game time (`gclock.WithTimeoutCause`, `loop.go:422`). The guard goroutine runs beside it (`loop.go:429-438`); a cancel only helps when f next checks ctx, and for hard safety actions `forceIfLate` carries the action out from the guard after `ReflexDeadlineMs` (default 1000, V `internal/env/tuning_bot.go:218`; `internal/bot/safetylat.go:158-173`).

The 15 most likely to hold the acting goroutine for tens of seconds to minutes (all bounded; ordered by how long they can run in game time between ctx checks, my estimate, U for the real durations in a run):

| # | file:line | what | why it can run long | how it ends |
|---|---|---|---|---|
| 1 | `internal/bot/loop.go:439` (`runAction` `f(tctx)`) | the whole action: travel, sweep, town chores | 300 s travel, 240 s sweep, 180 s town | step timeout cancel; f exits at its next ctx check |
| 2 | `internal/bot/goal.go:1431-1520` `travelTo` (`hops < 40`) with `waitArea` 30 s at `goal.go:1493,1515,1583,1629` | multi-hop walk, each hop waits up to 30 s | up to 40 hops times 30 s on paper | ctx checked each hop and in `waitArea` (`goal.go:1423`) |
| 3 | `internal/bot/stepexec.go:209-222` `Approach` `Mover.Explore` retries (6 x 600 ms pause, `stepexec.go:243-246`) | walks the level for an NPC | each `Explore` is a nav walk with its own length | `ctx.Err()` after Explore; 6 retries |
| 4 | `internal/combat/fight.go:265,307,409,439,449,484,499` `fight` | fight loop until the pack is dead | no wall bound inside; bounded by the sweep timeout and a stall detector (`errFightStall`, `loop.go:477`) | ctx-aware sleeps (`arg=ctx`) |
| 5 | `internal/combat/fighter.go:802` `portalAttempt` (6 polls) inside `openPortalTries` `portalAttempts = 3` (`fighter.go:619,648`) | opening a town portal in the field | 3 attempts x 6 polls plus casts while monsters hit | ctx passed to the sleep helper |
| 6 | `cmd/d2bot/d2dwire.go:352` `idle` (2 s, `portalIdleWait`), `d2dwire.go:375` `afterCut` (3 s, `portalCutWait`), `d2dwire.go:413,424,432,477` retries `try < 3` | the d2d portal path | about 2 + 3 s idle and cut waits plus 3 tries of 150 to 700 ms, inside 3 outer tries | ctx.Err() tested in each loop |
| 7 | `internal/town/hand/hand.go:74-92` `Hand.Wait` | every town panel poll (`WaitFlag`, `OpenInventory`, `CloseAll`) | uiTimeout deadline per call; a chore with many calls adds up | ctx.Err() and deadline |
| 8 | `internal/town/hand/hand.go:233,266` `Transfer` (`try < MoveTries`) | item moves | MoveTries times settle per item, many items | ctx |
| 9 | `internal/town/trip.go:46` `waitAreaFrom` | waits for the area change after a portal or waypoint | caller's `timeout` | ctx.Err() plus deadline |
| 10 | `internal/bot/task.go:1681` `awaitStage` | quest stage poll | caller's `wait` parameter | ctx.Err() plus deadline |
| 11 | `internal/combat/deathfacts.go:125-146` `Respawn` | dead hero waits for respawn | `RecoverTimeoutSec` 60 s | deadline and ctx |
| 12 | `cmd/d2bot/mercwire.go:721-754` `WaitForMerc` | town or field wait for the mercenary | up to `mercWaitMax` 6 s | bounded by `waited`, ctx tested after the sleep |
| 13 | `cmd/d2bot/respecd2d.go:150-165` `Confirm` | respec menu poll | `respecMenuWait` (value not read) | deadline |
| 14 | `cmd/d2bot/objects.go:515-527` `waitOperable`; `objects.go:219-221` `Interact` (1.5 s and 1.2 s) | object interaction | `objOperableWait` 12 s (`objects.go:132`) | deadline plus ctx |
| 15 | `internal/d2dctl/client.go:39,209-213,271-275` socket commands | every d2dctl call | `DefaultTimeout` 5 s wall per command; a lockstep Step inside `Pacer.Sleep` (`pacer.go:118-124`) holds the single command stream (`d2denv/proc.go:78`, S) | context deadline |

No-ctx candidates (V, the 7 sleeps in functions without a context parameter, each short): `internal/bot/leveling.go:674` `verifyDifficulty` (deadline loop, 300 ms), `internal/combat/mercfield.go:206,284` (4 x 200 ms each), `cmd/d2bot/live.go:400` (200 ms inside a `time.Now()` deadline: wall clock, Game.exe path), `cmd/d2bot/objects.go:742` `findHover` (2 nested loops dy to 30, dx to 60 with 90 ms sleeps: the largest, up to many 90 ms sleeps; the number of iterations depends on the step size, not read), `cmd/d2bot/vaultequip.go:86,362` (12 x 100 ms, 6 x 300 ms).

Result against lane-bot's hypothesis (V for structure, U for runtime): the code does not contain an unbounded blocking wait without a context in these four directories; the limit on cancellation is that `Clock.Sleep` has no context, so a cancel is seen up to one Sleep (at most about 3 s: the longest in the list are `merc.go:260` 3 s, `objects.go:219` 1.5 s) later, and that a function that never checks ctx between hops (rows 2 and 3) is cancelled only at the next hop. Whether a real run holds the acting goroutine for minutes is not shown by this read; it needs the journal (action start to action return against the cancel time). The `cancelaudit` card name does not exist in the repo (`rg cancelaudit` finds nothing, V); P7's scope as the plan wrote it (count of blocking waits without a context) is 7 sleeps in no-ctx functions, plus the `Clock.Sleep` interface itself.

## Observations (max 10)

1. The Sorceress purse crosses into the poor regime at clvl 13 to 15 in all six arms, killers and non-killers the same; the Paladin steps up at 15 to 16. The purse is a usable early flag from clvl 14, about two clvl before the gate, but it does not predict a kill (V).
2. Before clvl 13 the two classes are close in purse (hundreds), the Paladin 1.5 to 2x higher; no single early cell separates the regimes (V).
3. The arbiter replay on RN6180 shows the arbiter's quest source is quiet for all 2,912 quest ticks; the 756-line top divergence is "quest vs level/sweep", most likely caused by the unwired `ObjectiveArea` (empty in the tick line), not a rival policy (V for the log field, S for the doc).
4. The arbiter wants resupply (belt refill or sell first) on 360 divergence lines and a gold farm on 182 lines from the first minute of RN6180: the same poverty the purse series shows (V).
5. The current-code Paladin double-drinks at 14.1 per 100 potion lines (arms 8.4 to 18.3) against 6.8 and 4.5 for the two Sorceress arms by the same method; so the doubles are not a Sorceress-only or an arm-F-only effect (V). My figures for RN6180 and RT6187 differ from the quoted 8.8 and 3.0; method difference is U.
6. 54.8 percent of Paladin heal-plus-rejuv pairs are under 1 virtual s apart and 67.7 percent share a tick line: the two life kinds are often drunk together (V; one or two emitters is U).
7. At the moment of probing, the seven live Sorceress arms were restarting d2d every 5 to 35 s (47 processes, median lifetime 15 s, 16 on seed 6186 alone in 4 minutes). Cause U; it may be a lab fault rather than normal; it should be checked by lane-lab before any CPU number from this window is quoted (V).
8. A steady d2d runs at about 0.67 core; the first 5 s of a process cost about 1.14 cores. Start cost is about 2 to 3 CPU-seconds over steady; it matters only for an arm that restarts constantly (V).
9. No unbounded wait without a context exists in internal/bot, internal/combat, internal/town and cmd/d2bot (7 short no-ctx sleeps of 129). Long holds come from actions bounded by 180 to 300 s step timeouts, not from one wait (V).
10. `Clock.Sleep` takes no context, so every one of the 129 sleep sites is uncancellable for one sleep (at most about 3 s). A hard safety action is forced by the guard after `ReflexDeadlineMs` 1000 (V).
