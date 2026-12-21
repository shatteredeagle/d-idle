# E5: PERFORMANCE evidence (architecture review, 2026-12-20)

Reader E5. Read-only. Repo: ~/code/d2lod-wt/coordinator at origin/main dd520187b5. Measured on the worker host (16 cores), load average 22 to 39 during the measurements (a clang NDK build, a Gradle daemon and 6 arms share the box; all arm processes run nice 19).
Tags: V = checked (command or file named), S = read in a doc, U = not checked / cannot be concluded.
Units: bot.log timestamps wall; `vtMs`, `virtual`, `cpu_s_per_game_hour` virtual.

## 0. Short answer

- CPU per arm has fallen a lot. d2bot alone: 1.14 to 1.65 cores (profile pin 0ecc4857b, 12-18 03:24) -> 0.20 to 0.28 cores (profile pin 644274844, late 12-18) -> measured now 0.19 to 0.25 cores per arm (6 arms, V section 3). The old "2.7 per arm" figure is not in any repo file I found (U); documented: d2bot 1.0 to 1.6 plus d2d about 0.45 to 0.58 = 1.5 to 2.2 per slot (S, fblab review).
- What made it fall is almost all allocation and GC work (S+V: GC was 39 to 46 percent of samples, plus a memory-profile bucket walk), fixed by about 12 cards (section 2). None of the fixes changed a decision.
- What is still structural: every consumer reads the whole game state through its own full snapshot read (about 15 read verbs per step, 1.4 full reads per step, V section 4) and the bot allocates about 1.5 MB per step (V, 1.35 TB in 2.3 h on one arm). `Source.Read` is still 18 to 22 percent of d2bot CPU in the newest profiles (V). The d2d process costs about twice what d2bot costs (V ratio 1.9 to 2.1 per cores, section 3), so even a free bot would leave about 0.4 core per arm.
- The suspicion "the bot's structure caused part of the problem" is supported for one mechanism: the full-snapshot-per-reader design plus a guard that looks at the world after every step (S+V, section 4). It is NOT supported for knobs/levers/invariants/watchdogs: those tickers are under 1.5 percent of a core (V, fbloops profile). Logging+journal is 3 percent (d2d-side journal 10 to 11 percent in the newest profiles, lab only, V).
- Test/preflight: whole `internal/... + cmd/d2bot` test run is 5m45 wall at -p 4 under load 35 (V); the single `internal/bot` package takes 290 s of that. Hygiene alone is 190 s here (V), 100 s of it in two checks.

## 1. Evidence list (cards, docs, files)

| Item | Status / result (V from card files unless noted) |
|---|---|
| botcpu TASK-579 (11-16) | Done. Offline: town walk under 0.4 percent of a core; senses map 4.1x faster; burst cause not found. docs/probes/bot-cpu-2026-11-16.md |
| botcpulive 11-16 | Calm window only: Ledger.load 29.8 percent, DB.IsA 14.5 percent, HTTP handlers 47 percent of a 2.48 s sample (8 percent of a core). docs/probes/bot-cpu-live-2026-11-16.md |
| botcpu2 TASK-587 | Done. Ledger incremental (Entries 9.9 ms -> 0.02 ms), IsA 117 -> 27 ns, ItemMeta memo 448 -> 6.7 ns, on-demand pprof `D2BOT_PPROF_HTTP=1`. docs/probes/bot-cpu-fix-2026-11-16.md |
| d2botcpu TASK-75023 | In Progress, "merged, not verified live". display.frame 131 -> 25 us, unitSource.Units 505 -> 18 us. Said 110 percent per slot is not explained by cmd/d2bot. AC 1 (live profile) open on the card although d2botprof did it. docs/probes/d2bot-cpu-profile-2026-12-18.md |
| d2botprof TASK-75030 | Done. Live 60 s pprof, pin 0ecc4857b: d2bot 1.14 core (w1, clvl 1) and 1.65 core (w2, clvl 15, fighting). GC mark workers 39 to 46 percent; combat.Friendlies 16 to 19 percent cum; sweepPass 24 to 25 percent; `(*bucket).mp` 16.7 percent flat in w2. docs/probes/d2bot-cpu-live-profile-2026-12-18.md |
| d2botgc TASK-75035 | Verify. d2dsrc decode off map[string]any: BenchmarkReadLate 1027 -> 289 allocs, 70171 -> 45280 B, 277 -> 166 us. |
| d2botgc2 TASK-75037 | Verify. Per-snapshot IsFriendlyIn + friendCat memo. Bench 53 monsters: per-call 196 allocs / 60761 B / 99.8 us -> 4 allocs / 1240 B / 3.1 us. |
| d2botgc3 TASK-75044 | Verify. Remaining per-unit friendly callers: 160133 ns / 930 allocs -> 3211 ns / 19 allocs per 60 monsters. |
| d2botreprof TASK-75045 | Proposed, never run as such; the lab lane did the re-profile as PERF A to D (below). |
| gcfacts TASK-75058 | Verify. Minute line `gcfacts` (gcCycles, allocMB, heapAllocMB, buckHashSysKB, gcPauseMs). Also found: runD2D never applied bot.gcPercent before. |
| memprofrate TASK-75059 | Done, verified live A/B: memory-profile rate 16 MiB: BuckHashSys 0.17 vs 1.6 MB/min; mProf_Flush 4.10 s (11.3 percent of window) gone; cpu_s/game-hour 72.8 vs 90.2. |
| gcdefault TASK-75079 | Verify. bot.gcPercent 100 -> 200. Pair MC/MD: 69.1 vs 86.4 cpu_s/game-hour; GC cycles/min 257 vs 546. |
| readlean TASK-75060 | In Progress. Fight-sized read 435743 B / 1350 allocs -> 293429 B / 973 allocs. Target 750 allocs missed. |
| readlean2 TASK-75071 | Verify. d2dctl line reader/parsers: fight reads 113631 B / 609 allocs -> 107314 B / 118 allocs (main alone); with readlean 969 -> 530 allocs. |
| lockstepalloc TASK-75074, lockstepclocks 75093, srt6rerun 75083 | Determinism fixes (allocator off wall ticker, presets age, Desk.fresh) not CPU, but same family: two wall-clock reads in the bot broke same-seed replay. srt6rerun result RED then fixed by the two follow-ups (S/V from the card result lines). |
| pacecpu TASK-75053 | Pace line carries `cpu_s` and `cpu_s_per_game_hour` (V in the live logs below). |
| sellonce 75054 | merged (fb6ed2d95e) per handoff; shown in the build of the current arms (V is-ancestor, section 3). |
| fbpipe, fbloops, fblab (Fable reviews 12-18) | docs/probes/fable-review-fb{pipe,loops,lab}-2026-12-18.md, read in full by me for the numbers quoted. Cards TASK-75047/48/51. |
| friendCat.Monster / FriendlyWhyOf / Friendlies / scanSaves | friendCat memo and per-snapshot friendly lookup: done (gc2/gc3). scanSaves: fbloops says under 1.5 percent of a core, "drop" (S); never fixed, not needed. |
| Profile files | ~/.cache/andyrecert/night-2026-12-18/GQP3/profile (w1,w2); night-2026-12-18-L/{MA,MB,MC,MD,P1,P2}/profile (cpu-minN.pprof, top-cum/top-flat). All read by me. |

## 2. What each profile showed and what each fix saved

d2bot CPU in 60 s windows (cores = pprof total samples / 60 s; V from `Duration:` header of each top file). Windows come from different game states, so only the order of magnitude is comparable.

| Profile (pin, game state) | d2bot cores | Largest shares |
|---|---|---|
| GQP3 w1 (0ecc4857b, clvl 1, quest-board re-plan storm) | 1.14 | run goroutine 53 %, GC mark 39 %, Friendlies 19 %, sweepPass 24 % |
| GQP3 w2 (same, proc age 25 min, clvl 15 fighting) | 1.65 | GC mark 46 % (of which mProf_Flush 20 %), bgsweep 20 %, Friendlies 16 %, LateClock.Sleep (= guard) 21 % |
| MA min4 / min25 (3fa190797, defaults, gc100) | 0.33 / 0.60 | (not dissected here) |
| MC min25 (3fa190797, gc100) | 0.61 | GC 33 % |
| MD min25 (same, gcPercent 200) | 0.45 | Source.Read 21.7 %, GC 21 %, bucket.mp 7 % flat, boardStep 49 % |
| MB min4 / min25 (14c34982d: memprofrate 16 MiB) | 0.38 / 0.36 | (bucket walk gone, S from card) |
| P1 min4 / min25 (644274844, Paladin, defaults) | 0.27 / 0.20 | Source.Read 18 %, choresDue 11 to 13 %, journal 11 % (min4), sweepPass 50 % |
| P2 min4 / min25 (same, Sorceress) | 0.28 / 0.24 | Source.Read 22 %/19 %, journal 10 %, tripDueNow 10 to 17 % (sellable 6 %), combat.Friendlies 8 % (friendlyKind -> strings.ToLower 5 %), d2dworld.Update 9.5 % (Grid.SetBlock/grow 8 %), GC 14 %, floodHops 5.6 % flat |

Fix-by-fix (V = card result lines, benchmark numbers, not live):
- Friendlies/friendCat/per-unit friendly: 99.8 us -> 3.1 us per snapshot (gc2), 160 us -> 3 us per 60 monsters (gc3). Live share before: 16 to 19 percent; after (P2): 8 percent. Remaining part is `friendlyKind` ToLower per unit per build (V, P2 flat strings.ToLower 5 %).
- Decode: ReadLate 1027 -> 289 allocs (gc), fight read 1350 -> 973 -> (readlean2) about 530 allocs (S, measured on a branch pair).
- GC settings: gcPercent 200 saves about 20 percent d2bot CPU (86.4 -> 69.1 cpu_s/game-hour, V card, one pair); memprofrate 16 MiB: a further 90.2 -> 72.8 (-19 %, V card). Combined from the MA/MB/MC/MD numbers: 0.60 -> about 0.36 core.
- Net effect measured live now: cpu_s_per_game_hour 66.6 to 89.4 on six arms (V section 3) against the earlier reference 90.2 (MA/MC minute 26) and 86.4. So the live gain of everything after 12-18 13:00 on the CPU-per-game-hour metric is 0 to 25 percent, NOT 5x. The 5x lies between the GQP3 profile (1.14 to 1.65 cores at pace ratio 8.7 to 18.7) and MA-MD, mostly gc2/gc3/gcfacts/memprofrate. (Caveat: cpu_s_per_game_hour exists only from pacecpu on; I have no value before it, U. The only before-numbers are cores in a window and ps %.)

What remains (V from newest profiles P1/P2 and the current arms):
1. `d2dsrc.Source.Read`: 18 to 22 percent of d2bot CPU, 1.5 MB allocated per step at arm level.
2. `d2dctl.Client.journal`: 10 to 11 percent of d2bot CPU in P1/P2 (ReplyHash 5 %, `d2dctl.site` runtime.Callers 4.4 %). Lab/scenario runs only (journal is forced on, S fblab; the arms' environment has D2DCTL_JOURNAL, V).
3. tripDueNow/choresDue/sellable: 10 to 17 percent in P1/P2. U whether pin 644274844 already has sellonce; the current arms do (is-ancestor check) but no profile of them exists.
4. d2dworld.Update + Grid.SetBlock/grow: 9.5 percent in P2 (new in the profile vs GQP3, U whether it existed before).
5. GC: 14 percent in P2 (was 39 to 46 percent).

## 3. Measured now (read-only; six arms: RG3-6196/97/98 and RT6186/87/88)

Method V: /proc/<pid>/stat utime+stime deltas over six 10 s windows (script in my scratchpad), grouped by slot via `--d2d-sock`. Host load 22 to 39, so absolute numbers are low-biased by contention.

| Slot | d2bot cores | d2d cores |
|---|---|---|
| 0 | 0.23 | 0.41 |
| 1 | 0.19 | 0.45 |
| 2 | 0.25 | 0.46 |
| 3 | 0.22 | 0.35 |
| 4 | 0.19 | 0.41 |
| 5 | 0.25 | 0.41 |
| sum | 1.33 | 2.48 (d2d:d2bot = 1.9:1) |

- `top` samples 4 x 5 s gave d2bot 10 to 56 percent and d2d 30 to 117 percent per process (same story: d2d is roughly twice d2bot). Lifetime average d2bot: 2557 cpu_s over 7800 wall s = 0.33 core (V pace line, arm 6198).
- Per arm (d2bot + d2d) now about 0.6 to 0.7 core measured, 1.0 core by lifetime averages (d2bot 0.33 + d2d 0.6, U for d2d lifetime). Against the documented 1.5 to 2.2 per slot this is a 2x to 3x reduction (S+V).
- pace lines (V, last line per arm, 2.0 to 2.2 wall hours in): ratio 12.6 to 16.0 (median 15.9 on 6198), cpu_s_per_game_hour: 6196 84.1, 6197 83.4, 6198 77.2, 6186 85.6, 6187 89.4, 6188 66.6.
- Run binary check (V): tip 169d67da8d contains d2botcpu, gc, gc2, gc3, readlean, readlean2, gcfacts, memprofrate, gcdefault, sellonce, lockstepalloc, pacecpu (git merge-base --is-ancestor all true). So these numbers are post-fix.
- Alloc/GC now (V, arm 6198 gcfacts minute lines, 130 lines, gcPercent 200): median 160 GC cycles/min (peak 333 in the first minutes, low 50), median 11.1 GB allocated per minute (about 185 MB/s), total 1.35 TB in 2.3 h, 20946 GC cycles, GC pause total 13.5 s (so pauses are not the cost, mark work is), live heap 40 to 115 MB, buckHashSysKB grew 1.7 -> 14.1 MB in 130 min (about 0.1 MB/min, memprofrate fix working but not flat).
- Allocation per unit of game: 1.49 MB per step, 456 KB per tick (V, total alloc / pace steps/ticks). The wire carries about 22 KB per step (V: sum of n x bytes/call / steps from d2dtrace), so the bot allocates about 68 bytes per byte received (U where; the read is 255 to 413 KB per fight-sized read, S+V, so reads alone are about 0.4 to 0.6 MB of the 1.5 MB per step at 1.4 reads/step; the rest is not attributable without an alloc profile, U).
- d2d process churn (V ps): d2d pids are 3 to 150 s old under d2bots that are 2.2 h old; 213 `quit` verbs in 130 min on arm 6198 (V d2dtrace) is one per about 37 wall s. I did not identify the mechanism (a fresh d2d process per game, U). If real, each game restart costs process start + data load on the d2d side (U cost).

## 4. Per-tick work in the bot loop (reads per step)

V from arm 6198 `d2dtrace` line (902576 steps, 3029793 ticks; mean step 3.35 ticks = 134 virtual ms):

| Verb group | n per step | share of control round trips |
|---|---|---|
| state | 1.56 | |
| dump | 3.02 | |
| debug missiles | 1.28 | |
| monsters / npcs / ground / debug states / debug portals / debug players / debug level | 1.0 to 1.5 each | |
| ALL verbs | 17.1 per step (15.3 are snapshot-read verbs) | |
| time in verbs | 5812 s of the arm's 7800+ wall s: step 3523 s (61 % of verb time, game running), snapshot-read verbs 1884 s (32 %) |

- So the loop does about 1.4 full snapshot reads per game step (about 120 verbs per virtual second) and the step itself is 45 % of wall time (d2d does the game). 77 percent of steps are `step 3`, 20 percent `step 2` (S+V fbloops journal counts).
- Why: in lockstep the guard (`Runner.guardOnce`, registered with `Pacer.Watch(bot.watchMs 50 ms)`) fires after EVERY step because a step (80 to 120 ms) is longer than the 50 ms watch interval (V fbloops, pacer.go:166-181; I read Pacer.Watch/dueWatch). The guard reuses the walker's last read only when it is younger than 350 game ms (`guardPollReuse`, internal/bot/observe.go:1407; V code). Walker (`nav.observe`, every 500 game ms), fighter (`combat.Fighter.read`), looter, merc and town each hold their own reader (S/V: 88 `.Snapshot(` call sites in internal/bot, nav, combat, d2denv, d2dloot, d2dtown, d2dmerc, cmd/d2bot, non-test, V grep).
- Profile shares in P2 (V): guardOnce 22 %, nav.observe 23 %, Source.Read 22 % cum. These overlap; reads are paid per consumer.
- Other once-per-step work inside the guard (V fbloops, pre-sellonce): tripDueNow 3.7 s of 98.9 s, Fighter.Safety 0.78 s, fightStallCheck 0.21 s, pointsDue 0.19 s; one 60 s window of GQP3 w1 was a re-plan cancel storm (4466 `action cancelled: re-plan why="character level changed"` lines in the run, 1407 in the window) i.e. a logic bug that doubled the work in that window (S/V fbloops). Whether it was fixed: `replanboard` is in the handoff as sent (S, not verified by me).
- Snapshot path itself (V code): `Reader.Snapshot` = `Source.Read` (verbs, decode into `d2.Snapshot`) + `FillMissiles` + `addrFromID` per read; the Reader keeps the last `Result` alive; `d2dsrc` has ~2.8k LOC non-test; per-read costs by site are in fbpipe section 3 (S, V benchmark): 413 KB / 1030 allocs fight-sized before readlean; allocation shares: Present duplicates 14 %, parseList 19 %, tape 12.5 %, monsters 8.6 %, readLine 7.5 %.
- mem.Read call sites: this backend reads over the d2d control socket, not process memory; there is no `mem.Read` in the d2d hot loop (V: reads are `d2dctl` verbs). The older Wine memory path is not used by the arms (U beyond grep).

## 5. Invariants, watchdogs, journals, logs (cost of observability)

V arm 6198 (2h10 wall, 33.6 virtual h, i.e. 15x time compression):
- bot.log: 747k lines, 179 MB. Per virtual hour: 22.2k lines (370 per virtual minute), 5.3 MB. Per wall second: 5.7 lines, 23 KB/s. Top messages: nav.trace move 153k + click 151k + plan 55k + leg 25k + stall 11k + resume 9k = 404k lines = 54 percent of lines; decision `journal` 121k lines (16 %); `input path` 18k; `killtime` 14k; `combat kill` 13.5k.
- command journal (.jnl): 917 MB, i.e. 27 MB per virtual hour, 118 KB/s wall; 88 % of its bytes are snapshot-read replies (S, fblab; consistent with 15.3 read verbs of 17.1 per step, V).
- Disk (S fblab, 12-18): `*.jnl` 60.5 of 68 GB under ~/.cache/andyrecert; journals compress 11.7x with zstd -3 (V by fblab).
- CPU of logging: slog 0.17 to 0.45 percent, journal 1.35 to 3 percent (GQP3), but 10 to 11 percent (V, P1/P2 top-cum, `d2dctl.(*Client).journal`/`Journal.note`: ReplyHash 5 %, site/runtime.Callers 4.4 %) as soon as everything else got cheaper. The cost is lab-only (journal is only on with D2DCTL_JOURNAL; scenario runs force it, S fblab).
- Watchdogs and tickers: 43 `NewTicker/time.Tick` call sites and 44 `go func`/goSafe sites in cmd/d2bot + internal (V grep, includes all of internal/); 5 `Pacer.Watch` registrations (V). All cmd/d2bot tickers and HTTP handlers together under 1.5 percent of a core (V fbloops, pprof full resolution). `scanSaves` below the sampling floor. The invariant monitor is scenario/lab-side (cmd/d2scenario/invariants.json, 5 top-level keys); it is not in any d2bot profile I read (U for its cost in a run).
- Knobs: docs/knobs.md has 683 lines starting with `|` (V grep -c); I have no evidence that knob reads are costly (not seen in any profile; U).

## 6. Test suite and preflight cost

V, measured here, the worker host, nice 19, load 22 to 39:
- `go test -count=1 -p 4 ./internal/... ./cmd/d2bot/...` (155 packages): 5m45 wall (user 14m35), all `ok`, no failures. Sum of per-package test times 1009 s. Top 15 (seconds): internal/bot 290.4, internal/nav 165.1, cmd/d2bot 83.5, internal/questboard 66.6, internal/didleupdate 61.4, internal/watch 47.2, internal/task 45.5, internal/ether 31.2, internal/combat 24.6, internal/vaultkeep 24.3, internal/vaultplace 17.7, internal/goals 13.2, internal/viewport 11.0, internal/decide 9.9, internal/gear 7.4. internal/bot + nav alone are 45 percent of the summed test time. (Package times include waiting on contended CPU; ranking is reliable, absolute values are not.)
- Repo size V: 410,518 non-test Go LOC, 2151 test files with 304,215 LOC; internal/bot 30.5k, combat 17.9k, questboard 9.5k, nav 9.9k, d2dctl 7.8k, task 5.1k, d2dsrc 2.8k, d2denv 1.9k, d2dinput 2.0k; git ls-files 18,998 files.
- `tools/ci/check.sh --hygiene-only`: 3m10 wall, user 3m23, sys 1m08 here (V, bash -x timing). Biggest steps: `tools/ci/test_generators_env.py` 57.9 s (clones the repo and runs 4 generators over a 2x2x2x2 environment matrix, V file header), `tools/ci/gamecode_guard.sh` 41.8 s (scans `git ls-files -co` content per file, 18,998 files, V), windows-check 11.8 s, docs_hygiene 9.4 s, backlog hygiene 6.3 s. These two steps are 52 percent of the hygiene time.
- Earlier numbers (S): speed-review 2026-11-27: preflight 86 s + 191 s whole-repo test + 188 s race of internal/bot, serially; merge-queue preflight has a 300 s phase budget (tools/mergeq.py:128, S docs/research/merge-queue-review-2026-12-13.md); a cold GOOS=windows compile can exceed it. Today's 100 to 290 s preflight is consistent with: card checks (<10 s) + leakcheck + hygiene 190 s under load (V) + backlog/contracts checks; I did not run the full preflight-local.sh (it needs a committed diff), U for the exact split.

## 7. Structural cost vs local hot spots

STRUCTURAL (tied to the design; not fixed by the cards):
- S1. Every consumer pays for the whole world. One read = 15 verbs + decode of monsters, ground, items, missiles, npcs, portals, states into a fresh `d2.Snapshot` (V). Six read sites (walker, fighter, poll/guard, looter, merc, town) each do it (S fbpipe group 3, V call-site count). 1.4 reads per step, 17 verbs per step (V). A cheaper decode lowers the multiplier's unit price, not the multiplier.
- S2. A guard that runs after every game step (50 ms watch < 80-120 ms step; V) and does a world evaluation (observe, trip due, safety, stall check, points due) on the stepping goroutine. Per look about 2.2 ms (w2, pre-fix), i.e. a decision procedure per step, not per decision point.
- S3. Immutable-snapshot design: each read allocates a fresh `d2.Snapshot` and the Reader/observer keep the last one alive (V reader.go:80, observe.go:256, S fbpipe "constraint: do not pool d2.Snapshot"). That fixes the GC pressure floor: 1.5 MB/step, 160 GC cycles per minute at gcPercent 200 on a 40 to 115 MB live heap (V).
- S4. Derived views recomputed per consumer from the same snapshot: friendly sets (was per unit, now per call; still several callers per snapshot, S fbpipe group 5), sell count (4 judgements per choresDue before sellonce), trip verdicts, shadow pass. Memoisation by snapshot pointer is the pattern each fix used (V cards), i.e. the architecture has no shared per-snapshot derived state; each fix adds a local memo.
- S5. Two processes, text protocol, per-line replies parsed in the bot (17 verbs per step; line reader + parsers allocate, readlean2 cut it from 609 to 118 allocs/fight read); d2d is 1.9 to 2.1x the bot's CPU per arm even though the bot's work is the "thin" part (V section 3). Mechanism for d2d cost is not examined (U).
- S6. Time-compressed lockstep runs have no idle state (S+V fbloops): the loop runs as fast as the two processes can go, so CPU percent of a slot is a throughput statement, and the host knee (S fblab: 8 slots give the throughput of 4 at the time) is a capacity effect of the harness, not of any one function.

LOCAL (hot spots with a local fix, many already fixed):
- L1 friendCat.Monster 1.3 KB per call; FriendlyWhyOf quadratic; Friendlies per unit (fixed, gc2/gc3; residual `friendlyKind` ToLower 5 % flat, V P2).
- L2 map[string]any decode in d2dsrc (fixed, gc: 1027 -> 289 allocs).
- L3 memory-profile bucket walk (mProf_Flush 20 % in w2; fixed by memprofrate, not flat: 0.1 MB/min growth remains, V).
- L4 gcPercent never applied in the d2d path (gcfacts found; fixed; default now 200).
- L5 Ledger full reload per read, DB.IsA (fixed 11-16).
- L6 per-step `choresDue`/`sellable` x4 (sellonce merged, effect not profiled, U).
- L7 re-plan cancel storm after level-up on the board path (play bug; 1407 cancels in one minute; fix state unverified by me, U).
- L8 journal ReplyHash + runtime.Callers per reply line (lab-only, 10 to 11 percent now, V).
- L9 d2dworld.Update/Grid.grow 9.5 %, floodHops 5.6 % flat (new local candidates, V P2).
- L10 nav.trace logging 54 percent of log lines (V), 0.2 to 0.5 percent CPU (S).

## 8. What cannot be concluded without a live profile (U)

- Where the other 1 MB per step of allocation (1.5 MB total minus about 0.4 to 0.6 MB for reads) comes from: needs an alloc profile (alloc_space) of a current arm. `D2BOT_PPROF_HTTP=1` is not set on the current arms (V environ), so no profile exists for the current binary; the newest profiles are P1/P2 on pin 644274844 (before sellonce/readlean2 merge order U).
- The d2d side: no d2d profile has ever been taken (S: "No d2d profile" in the d2botprof doc); the 1.9:1 d2d:d2bot ratio is unexplained. Whether d2d's cost is the game simulation, the headless renderer path, the verbs the bot asks (17 per step) or the per-game process restarts (213 quits/130 min) is U.
- Whether the process-level d2d respawns (3 to 150 s old pids) are a restart per game or a crash loop.
- The true before-number for "2.7 cores per arm": not found in the repo; the pre-fix profile gives d2bot 1.14 to 1.65 plus d2d 0.45 to 0.58.
- How much each already merged fix saved live in isolation: only gcdefault and memprofrate have live A/B pairs; the allocation fixes are benchmark-only (cards say "merged, not verified live").
- Whether lowering reads per step (shared snapshot for guard/walker/looter) changes decisions: S fbpipe/fbloops: it can; needs its own proof. Not measured.
- CPU cost of the scenario invariant monitor, the board, and the planner inside a run: not isolated in any profile I read.

## 9. Observations (max 10)

1. d2bot CPU fell from 1.14 to 1.65 cores (12-18 03:24 profile) to 0.20 to 0.28 (late 12-18 profiles) and 0.19 to 0.25 now (V), by allocation/GC fixes only, with no decision changed (S card evidence).
2. The remaining d2bot cost is still allocation-shaped: 1.49 MB allocated per game step, 160 GC cycles/min at gcPercent 200, 1.35 TB in 2.3 h on one arm (V gcfacts); GC pauses are tiny (13.5 s in total), mark work is the cost.
3. The bot does 1.4 full snapshot reads (15.3 read verbs of 17.1) per game step because the guard looks after every step and each consumer owns a reader (V d2dtrace; code S/V); `Source.Read` is still 18 to 22 percent of d2bot CPU (V P1/P2).
4. d2d costs about twice d2bot per arm (1.9:1 measured, V) and has never been profiled; even a zero-cost bot leaves about 0.4 core per arm.
5. Timers, tickers, knobs and watchdogs in cmd/d2bot are under 1.5 percent of a core (S/V fbloops); there is no evidence that "too many levers" costs CPU. Their cost is review/maintenance, not runtime.
6. Journal/logging is 10 to 11 percent of d2bot CPU in the newest profiles but only in lab runs; the bot.log is 22k lines and 5.3 MB per virtual hour, 54 percent nav.trace; the .jnl is 27 MB per virtual hour (V).
7. Every merged speedup has the same shape: a per-snapshot memo added locally (friendly set, item meta, sell count, ledger, IsA). No shared per-snapshot derived-state layer exists (V in the card results); new consumers can reintroduce the cost (friendly callers needed three cards).
8. cpu_s_per_game_hour on six current arms is 66.6 to 89.4 against 72.8 to 90.2 in the 12-18 A/B pairs (V); the pacecpu metric started late, so a clean before/after of the whole campaign on that metric does not exist.
9. The test suite is 5m45 wall at -p 4 (V); internal/bot (290 s) and internal/nav (165 s) are 45 percent of summed test time; hygiene is 190 s of which two checks are 100 s (V). Preflight 100 to 290 s is explained by these on a loaded host.
10. Open performance items on the board: d2botcpu AC 1 still open, d2botreprof Proposed, readlean In Progress (alloc target missed), several cards at Verify "not verified live" (S/V card status).
