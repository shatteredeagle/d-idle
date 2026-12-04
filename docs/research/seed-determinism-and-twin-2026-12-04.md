# Seed determinism and the real-time twin (2026-12-04)

> status: current (card seedtwin, TASK-1641). Owner question of 2026-12-04: is a seed a control, and does acceleration change the bot's decisions? Tags: V = measured in this run (the table or command is named), S = derived from V rows or read in code, U = not checked. Label of every run: SETUP-EQUIPPED, `writes after start: 0` (the last line of each of the 64 cheats files is `runstart`; V `tail` over all of them). Exploratory seeds only (600, 601, 610 to 612); no held-out seed was spent. Nothing here changes a gate, a pin or a rule. Hosts are roles: "Orion" is the loaded worker host (load 38 to 83 during the runs), "M4" the Apple M4 mini (load 4 to 21; the owner's soak runs beside it, untouched).

## 1. Answer

1. **A seed fixes the world, not the run.** With the same seed, the same bot binary and the same engine commit, no two runs were ever identical through the Andariel split on Orion (0 of 36 pairs) and almost none on the M4 (2 of 55 pairs, 3.6 percent; 0 of 15 with one Go thread). Every pair of runs sends the same commands for a while and then leaves the common path: after about 13 virtual minutes on the quiet M4 (median tick 20,033; V `pal-m4`), after about 53 virtual seconds on loaded Orion (median tick 1,327, minimum 100; V `pal-orion`). A seed is a control for the map, the monster layout and the first minutes, not for the trajectory.
2. **The outcome class mostly repeats; the number never does.** Row A (Paladin T18, Andariel, seed 600): the boss died in 11 of 11 M4 runs and 9 of 9 valid Orion runs; kill minute 18.1 (sd 2.5) on the M4, 17.9 (sd 3.2) on Orion, kills 163 to 269, potions 7 to 23, deaths 0. Row B (Sorceress, fixed 15 virtual minute window): the same 92 kills, 0 deaths, 16 potions and the same xp in 22 of 22 runs (11 on each host, x86_64 and arm64), 21 of 22 with the same decision signature.
3. **But a row near the middle flips under one seed.** Seeds 610 and 611 of row A (4 runs each on the M4): Andariel dead in 3 of 4 and 2 of 4 runs, with kill minutes 16, 34, 35 and 25, 39; seeds 600 and 612 gave 11 of 11 and 4 of 4. Same seed, same code: success, failure and a 2 times slower success. That is the nav-sweep flip the owner saw, reproduced with no host change.
4. **Acceleration changes decisions, not only speed.** Real time on the M4 (lab engine without lockstep): the Paladin reaches Andariel in 2 of 3 runs (minute 21 and 22, inside the accelerated range 15 to 23) and loops on the Countess tower in the third; the Sorceress hangs in the Act 2 town ("npc not found", 3 of 4 runs, 0 of 11 accelerated). Per game minute the real-time bot sends 25 to 30 percent fewer moves, casts and kills (67 against 90 moves, 8 against 12 casts, 8.5 against 12.2 kills a minute): in lockstep the bot's own thinking time costs no game time, in real time it does (S: a read cycle is about 100 ms). This is a latency effect, not a clock read, so a virtual clock does not remove it.
5. **What the rules should assume.** Treat one run as one draw from the seed's own outcome distribution. For the 8-of-10 rule on fresh seeds with one attempt each the binomial math is correct as it stands (seed heterogeneity and run noise are both inside the draw). Re-running a seed is not a replay and not an independent sample either: n_eff lies between 1 and n. A paired A/B on the same seeds pairs only the map: two runs of the same arm disagree on 0 to 67 percent of seeds (S, rows above; mean 0.29 over the four seeds), so 8 paired seeds need 7 discordant ones in one direction to mean anything, and an A/A run on the same seeds should be part of every A/B.
6. **Changes needed** (section 6): a first-divergence tool in the runner (the journal exists), `-parallel 1` and a load gate for any certifying batch, wall time only as a VOID cap (already decided), five wall-clock reads moved to the env clock, `heldout` replays marked as pseudo-replication, and the real-time twin kept as a per-release check with the confound below named.

## 2. What was run (V)

- Bot: d2lod-bot at `92a4445e1` (origin/main at 12:00 EST), `d2bot` built with `-trimpath -buildvcs=false` on each host (sha256 in each `results.json`: Orion `8db77c16...`, M4 `a1acb57b...`; different architecture, same source). Engine: the Proving Ground lab commit `d7e6d7769` ("rebase-20261130"), the Linux x86_64 build on Orion and the native arm64 build of the macfleet card on the M4. `d2scenario run -journal`, `D2SCEN_STOP_AFTER_SPLIT=andariel` for row A.
- Row A `loadout.seedtwin-pal` (scratch copy of `loadout.pallheld-t18`: clone `pal-canary-clvl20`, gear tier Paladin/T18, board taps den, burial, act1_done, budget 45 virtual minutes), seed 600; row B `loadout.seedtwin-sorc`: Sorceress, clone `sorc-earned-clvl20`, Sorceress/T18, seed 601. Row B is not a boss row: the only Sorceress clones that exist had already killed Andariel (the quest word is done in both; the first dry run split at game minute 1), so row B is a fixed 15 virtual minute window and its outcome is the `minute` line of age 15. Seeds 610 to 612 reuse row A.
- Orion: `nice -n 19`, lab slot pool shared with other agents (slots 0 to 3 all held by others for most of the afternoon), up to 3 of my runs at a time, load 38 to 83. 15 attempts for row A: 9 valid runs, 4 voided by the slot-wait TTL (a run that waited more than 35 minutes for a slot was cut at 2,100 s, `BLOCKED ... exit status 124`) and 2 BLOCKED by `seeding: context deadline exceeded (read unix ... d2d.sock: i/o timeout)` at load 69 (the setup itself fails under that load). Voided runs were rerun with a larger wall cap; they are listed in the raw table section.
- M4: `nice -n 19`, 2 slots at most, lab-engine and shims of card macfleet (`tools/macshims`), own working directory, own process registry; the soak under `~/didle-0.1.4` was not touched.
- Divergence finder: `tools/seedtwin_summ.py` (this card; wraps the journal `internal/d2dctl/journal.go`: every command with its lockstep tick plus a state checkpoint every 250 ticks). "Action stream" = every journal command that is not a read verb (`state`, `debug *`, `dump *`, `monsters`, `npcs`, `ground`, `items`, ...). A pair is "identical through the split" when its action streams and checkpoints agree up to one game minute before the earlier split (the tail after a split is the stop request of a wall-timed watcher, not the bot).
- Repeat commands: `~/d2d-lab/seedtwin/one.sh ROW CLASS SEED LABEL` (one run) and `batch.sh` (xargs, 2 or 3 at a time); summary `python3 tools/seedtwin_summ.py --ddet <d2ddet> [--age 15] OUTDIR...`.

## 3. A. Seed determinism

### 3.1 Row A, Paladin, seed 600 (V)

| host | valid runs | Andariel dead | kill minute (mean, sd, range) | kills | potions | deaths | pairs identical through split | median first action divergence | first checkpoint divergence (median) |
|---|---|---|---|---|---|---|---|---|---|
| M4, quiet, 2 slots, load 4 to 8 | 11 | 11 of 11 (`boss run killed=true` in 10; one quest done with no `killed` line) | 18.1, 2.5, 15 to 23 | 188 to 267 | 9 to 21 | 0 | 2 of 55 | tick 20,033 (13.4 min); 20,030 to 27,519 | 20,251 |
| Orion, loaded, 1 to 3 slots, load 38 to 61 | 9 | 9 of 9 | 17.9, 3.2, 13 to 26 | 163 to 269 | 7 to 23 | 0 | 0 of 36 | tick 1,327 (53 s); 100 to 3,244 | 1,751 |
| M4, one Go thread (`GOMAXPROCS=1`) | 6 | 6 of 6 | 16.8, 0.4, 16 to 17 | 187 to 222 | not tabled | 0 | 0 of 15 | tick 19,432; 19,426 to 20,112 | 19,476 |
| M4, journal checkpoint every 25 ticks (probe density x10) | 6 | 4 of 6 (2 RED: potions ran out, budget) | 22, 8.3, 15 to 36 | 190 to 464 | 10 to 38 | 0 | 0 of 15 | tick 20,170 | 31 |

Reading (S):
- The pairs share a long identical prefix and then each run leaves it at its own tick. On the M4 ten of eleven runs (all but the lone first run, which left at tick 19,488) agree until tick 20,030 and then depart one after the other at 20,030, 20,033, 20,036, 20,039, ... in steps of one 3-tick step: a command lands one step earlier or later, or a move target differs (V, journal at tick 20,030 of two runs: `cmd move 11.9 25.1` against `cmd move 9.9 23.5` with identical state checkpoints up to tick 20,000). The state then drifts (first differing checkpoint 20,251).
- The first run of a batch is not special by chance: the lone M4 run (nothing beside it) and the lone Orion run (first, 26 game minutes against 16 to 18) both sit apart from the rest, which ran 2 or 3 at a time. That points at timing (host speed seen by the bot), not at a random draw, as a trigger (S, n=1 each).
- Loaded Orion departs from the common path 15 times earlier than the quiet M4: at tick 100 (one run's arrival position differs from the others at tick 0: `cmd move 32.7` against `32.3`), 189, 1,327, 3,101. Load changes how soon the paths part, not the outcome class (both hosts: 20 of 20 valid runs reached the split).
- One Go thread did not make the runs identical. The goroutine race of docs/d2d-determinism.md (a second stepper) is therefore not the cause of what remains; the common prefix is shorter (19,430) with one thread, i.e. the timing regime shifts it (S).
- Denser journaling (a checkpoint dump every 25 ticks) is not neutral: 2 of 6 runs ran out of potions inside the budget, none of 11 did without it (U whether chance: p about 0.1). Keep the 250-tick default for evidence runs.

### 3.2 More seeds, Paladin, M4 (V): the same seed flips the verdict

| seed | runs | Andariel dead (split within 45 virtual minutes) | kill minutes | kills | note |
|---|---|---|---|---|---|
| 600 | 11 | 11 | 15 to 23 | 188 to 267 | stable |
| 610 | 4 | 3 | 16, 34, 35, none | 172, 404, 360 | one run budget RED (never reached the boss), two runs took twice as long |
| 611 | 4 | 2 | 25, 39, none, none | 211, 389 | one run RED: `quest auto-started` line never came; one RED budget |
| 612 | 4 | 4 | 25, 25, 16, 16 | 282, 282, 196, 216 | runs 1 and 2 are identical in minute, kills, potions and decision signature; runs 3 and 4 share minute and potions only |

Two of four seeds are mixed, so a seed does not decide the verdict. S: mean same-seed discordance (two runs of one seed disagree on success) is 0.29 over the four seeds (0, 0.5, 0.67, 0).

### 3.3 Row B, Sorceress, seed 601, 15 virtual minutes (V)

| host | runs | at age 15: kills / deaths / potions / xp | identical decision signature | first action divergence (median) |
|---|---|---|---|---|
| M4 | 11 | 92 / 0 / 16 / 596,804 in 11 of 11 | 10 of 11 (one run has one extra event) | tick 1,534 to 1,654, one 3-tick step |
| Orion (load 36 to 76) | 11 | 92 / 0 / 16 / 596,804 in 11 of 11 | 11 of 11 | tick 1,510 (1,380 to 22,540; one pair of Orion runs agrees to the end of the window) |

The macro result of this window is exactly reproducible (V: 22 of 22 runs, also across x86_64 Linux and arm64 macOS), while the command stream is not: pairs differ by one 3-tick step or one move at tick 1,380 to 1,654 (an Orion run against an M4 run: tick 1,318) and by nothing that reaches the minute totals. Only 1 of 55 Orion pairs and 0 of 55 M4 pairs agree through the whole window. A window whose outcome is dominated by the map reproduces; row A, whose result depends on a long fight sequence with retreats and potion draws, does not.

### 3.4 Where the divergence starts (S; U for the line)

The first differing journal records are bot-side commands on identical state (`d2ddet` classifies them BOT-SIDE): different move targets or a one-step offset after a cast hold ends (`d2dinput.(*Controller).waitHold` then `Move`). Candidate causes, not shown by a test:
1. the combat target pick draws `f.rng` (seed 1, `internal/combat/fight.go:405,421`); an evaluation that happens a different number of times (a poll that is cached for a wall interval) shifts every later draw;
2. a decision that reads a wall-aged cache: `cmd/d2bot/invwire.go:159` (Cain quest read cached for a 5 s wall interval), `internal/d2dsrc/tooltips.go:48` (30 s), `internal/d2denv/linkguard.go:49` (1 s check throttle);
3. d2d's own wall-time threads (level building; docs/d2d-determinism.md section 4.1, still the open fork request): the world differs first in 19 of 55 M4 pairs (two runs, 07 and 09, differ from the rest at the checkpoint of tick 1,500 while their commands stay identical until tick 20,030: an engine-side difference the bot did not see), in 0 of 36 Orion pairs (there the commands always part first, V `allpairs`).
A direct test is cheap and not done here: log the rng draw count and the wall-cache hits in the journal and compare the first diverging pair.

## 4. B. Accelerated against real time (V unless marked)

Real time was run with the lab engine and the shipping bot path of `d2scenario`: a row with `needs: ["vault.paygold"]` starts the bot-phase d2d WITHOUT `--lockstep` (cmd/d2scenario/run.go `botD2dArgs`; no payment is made). **Confound, stated up front:** that route also passes `--vault-verbs --vault-pay` and uses the HTTP tapper instead of the in-process tapper, so the twin differs from the accelerated run by more than the clock (S: nothing in the divergences below depends on a vault verb; U whether it matters). The shipping bundle's d2d (`~/didle-0.1.4`) belongs to the owner's soak and was not used.

| class | accelerated (M4, lockstep) | real time (M4) | verdict |
|---|---|---|---|
| Paladin, seed 600: Andariel | dead in 11 of 11, minute 15 to 23 | dead in 2 of 3 (minute 21, 22; 161 and 203 kills, 12 and 14 potions); third run never reaches the boss in 50 wall minutes (repeats the Black Marsh and Forgotten Tower trip three times, `town trip: no town portal scroll` twice) | outcome class differs in 1 of 3; kill minute is inside the accelerated range |
| Paladin: town trips before the boss | 0 of 11 runs have `heal below the resume line` | 3 of 3 runs have it (4 trips) | real-time heroes are hurt earlier and go home sooner |
| Paladin: action rate per game minute | 88 to 96 moves, 11.6 to 13.6 casts, 11.6 to 12.9 kills | 67 to 68 moves, 7.6 to 8.5 casts, 7.7 to 9.2 kills (2 runs) | 25 to 30 percent fewer actions: bot latency costs game time |
| Sorceress, seed 601, 15 min window | 11 of 11: 92 kills, 0 deaths, 16 potions | 1 of 4 plays on (105 kills, 0 deaths, 17 potions, same area family); 3 of 4 stand in Lut Gholein with thousands of `npc: walk failed` (classes 178 and 176, `town: npc not found or not reachable`, life 25 percent, `heal below the resume line` every 2.5 s, the watchdog restarts the game 4 times); 0 of 11 accelerated | decision class differs: town NPC walk |

Divergence classes, in order of importance:
1. **Reaction latency** (new, from this run). Lockstep gives the bot unlimited thinking time per tick; in real time one read cycle (about 8 verbs at 7 to 15 ms each, mean from the `d2dtrace` lines) costs about 2 to 4 ticks (S). Cause of the lower action rate, the extra early town trips and the slower kills. Not a clock read: no virtual clock fixes it. Consequence: an accelerated result is an upper bound on what the bot can do in real time (S, n=3).
2. **The town NPC walk in real time** (Sorceress 3 of 4). `d2dtown` walks to an NPC the `npcs` verb has not listed yet (`seen:false`); in lockstep the bot steps the world between reads, in real time the list is still empty when the walk starts and no retry spaces them (S; the loop count is 4,700 to 5,300 tries). U which code is at fault; this is a bot-side finding for the town owner, not a harness bug.
3. **Wall deadlines that bite only at 1x** (S, section 5): 20 to 90 s town contexts (`internal/d2dtown/adapter.go:271,277,341,355`), 5 minute hand-in (`internal/questboard/auto.go:439`, `desk.go:36`), `internal/bot/loop.go:157`. At 25x they are 8 to 40 virtual minutes; at 1x they are 20 to 90 seconds.
4. **Tap driver and engine flags** (confound above).

## 5. Wall-clock uses in the decision path (S, grep over the packages named in the brief and the packages they call)

`grep -rnE 'time\.Now|time\.Since|WithTimeout|WithDeadline|Sleep|time\.After|NewTimer|NewTicker'` over `internal/bot`, `questboard`, `d2dctl`, `d2denv`, `d2dworld`, `d2dinput`, `d2dsrc`, `d2dtown`, `d2dcombat`, `d2dloot`, `d2dmerc`, `task`, `boss`, `goals`, `leveler`, `cmd/d2bot` (non-test). `internal/combat`, `internal/nav` and `internal/town` have none (they use `env.Clock`). About 150 hits; by class:

| class | where | verdict |
|---|---|---|
| I/O deadlines of one devctl call or process step (3, 5, 8, 10, 15 s) | `d2dctl/client.go:177,237`, `d2denv/reader.go:66`, `env.go:147`, `beat.go:35`, `proc.go:78,276,478`, `d2dsrc/source.go:102`, `d2dloot`, `d2dmerc`, `cmd/d2bot/labelswire.go`, `update.go`, `d2dbackend.go:284` | **safe**: a missed deadline is an error, not a choice |
| Watchdog, heartbeat, health pings, dashboards, logs, stack dump | `bot/loop.go:28,45`, `runner.go:802`, `observe.go:403`, `d2denv/parentwatch.go`, `env.go:309,369`, `d2dwire.go:206-236`, `cmd/d2bot/serve.go`, `display.go`, `probe.go`, `senseshistory.go:100` (dashboard damage events), `safego.go`, `savesafewire.go`, `funwire.go` | **safe**: nothing a decision reads (S) |
| Wall sleeps after a failed step or a dead channel | `d2dinput/pacer.go:113`, `env.go:276,298`, `d2dtown/adapter.go:294` | **safe in a healthy run** (they fire when the game stopped answering) |
| Process restarts and recycle | `bot/loop.go:157` (5 min recycle), `:603` (`restartTimeout`, 3 x town timeout), `freeze.go:77-137` | **safe**, except that at 25x a stuck restart waits 8 virtual hours: a long wall deadline is invisible in the budget |
| Arrival wait for neighbour levels, wall polls | `d2dworld/world.go:259-301` (`LinkWait` 60 to 90 s, `LinkIdle`), `d2denv/env.go:279-295` (`Poll`: 2 ticks plus 10 ms wall), `linkguard.go:49` (1 s throttle on the abort check) | **decision-affecting**: how many polls fit, and whether `linked`, `idle` or `timeout` ends the wait, depends on host speed and on d2d's builder thread; the log shows `ended by linked` after 0 s in the runs here, so the effect is small with this fork (V: 79 of 79 `link wait over` lines in the row A runs say `ended by linked`), but the fork request (docs/d2d-determinism.md 4.1) is still the precondition |
| Wall-aged caches | `cmd/d2bot/invwire.go:159` (Cain quest read, 5 s), `d2dsrc/tooltips.go:48` (item tooltips, 30 s), `d2denv/seams.go:47` (log throttle only: safe) | **decision-affecting at the margin**: the same call returns a stale or fresh value depending on wall speed; at 25x a 5 s cache outlives about 2 virtual minutes |
| Action-level wall contexts | `d2dtown/adapter.go:271,277,341,355` (20, 30, 90 s), `questboard/auto.go:439` and `desk.go:36` (5 min hand-in), `task/executor.go:440` (`s.Budget`), `cmd/d2bot/objects.go:745` (4 min), `d2dbackend.go:510,612` | **decision-affecting only at 1x** (and under heavy load): the same step has a budget of 20 to 90 s that is 5 to 40 virtual minutes at 15 to 25x |
| Goal manager and farm timers | `goals/manager.go:190`, `bot/farm.go` | wired to the env clock since card pgclock (V docs/d2d-determinism.md 3.3) |
| Strike expiry | `task/executor.go:222` falls back to `time.Now` | wired: `internal/bot/task.go:170` sets `ex.Now = r.e.Clock.Now` (V read) |
| Hold wait | `d2dinput/casthold.go:76` (`waitHold`), `controller.go:81` | uses the controller clock, virtual under lockstep (V read) |
| Unseeded random | none in the decision path (`input/client.go:399` is the Game.exe window bind) | rngs are `rand.New(rand.NewSource(1))`: reproducible only if the number of draws is |

Not found in code and therefore the weakest part of the table: what makes two runs choose differently at tick 20,030 (section 3.4). The five decision-affecting items above are the places to look first; none was shown to be the trigger.

## 6. Verdict and changes

**Is a seed a control?** For the world, yes (map, monster layout, the early path: the first 53 s to 13 virtual minutes are bit-identical across runs, V). For the verdict, only partly: on a stable row (600, 612, the Sorceress window) the class repeats in 100 percent of runs, on a mixed row (610, 611) it repeats in 50 to 75 percent. A seed is therefore NOT a replay key: a failed seed cannot be re-run to look at the same failure, and "the same seed" is not "the same trial".

**What the 8-of-10 math should assume.** One run per fresh seed, success probability p = the mean of p_seed over seeds; the count is binomial and the numbers in section E of the review hold as written. Do not count `-repeat N` on one seed as N samples (n_eff between 1 and N: 1 for the stable rows here, close to N for the mixed rows), and never use a repeat of the failing seed as evidence that the failure is gone or still there. The run-to-run spread on a stable row (kill minute sd 2.5 to 3.2, kills +-25 percent, potions 7 to 23) is as large as the difference between two seeds seen so far, so a difference of one or two splits between two arms is noise.

**A/B rule.** Pairing on seeds removes the map term only. Every A/B states the A/A discordance rate measured with the same harness: here 0.29 per seed on mixed rows, 0 on stable ones; with 8 seeds expect about 2 discordant pairs from noise alone, so a sign test needs at least 7 discordant seeds in one direction (the review's floor) and a stable row is a poor discriminator in both directions.

**Changes** (none made here; each is a card for its owner):
1. `d2scenario`: a `first-divergence` report on `-repeat N` and `determinism-run` (the journal and `d2ddet` exist; they ignore the `state` verb only with `-ignore state`, and treat read-order differences as divergence: compare action verbs only, as `tools/seedtwin_summ.py` does). Print it in every ledger row of an official batch.
2. Certifying batches: `-parallel 1` (a lone run differed from the paired ones on both hosts), a load limit before start (Orion at load 69 failed 2 of 5 setups and cut 4 of 10 runs on slot-wait TTL; the wall cap must exclude the slot wait), the budget in virtual minutes, wall only as VOID (already the owner rule 5 of docs/process/variable-control.md section 2).
3. Move the decision-affecting wall reads of section 5 to the env clock or make them knobs in virtual time: `invwire.go:159`, `tooltips.go:48`, `linkguard.go:49`, `d2dworld waitLinked`; and give the town and hand-in contexts a virtual-time budget. This removes host speed from the decision, not the divergence of section 3.4.
4. Seed use: replays of one seed are labelled pseudo-replication in the seed register; the register's `spent` state is per attempt, not per seed.
5. Real-time twin: keep one per class and release, run on the shipping engine, and list the divergence classes of section 4; the Sorceress NPC walk is a bot finding to fix before any real-time claim; Paladin real-time kill minutes are 21 and 22 against an accelerated median of 18, so a gate level set from accelerated runs is optimistic by about 3 game minutes and about 25 percent in action rate.
6. Pin host load for evidence runs: the same row finished in 145 to 2,325 wall seconds on Orion; the M4 (load 4 to 21) and Orion (38 to 83) gave the same outcome class, so load costs time and early-path stability, not the verdict (S, 20 of 20).

## 7. Not done, dead ends

- Row B has no boss: no Sorceress clone before Andariel exists (both earned clones are past her). A real boss row for the Sorceress needs a new clone (card owner of the clones).
- No fully bit-identical pair was ever produced, so "same seed gives the same outcome" was never reproduced to the byte even on the quiet host; a replay mode of d2d that removes wall threads (docs/d2d-replay.md) is the only route to that and was not tried.
- The root cause of the first divergence was not isolated (section 3.4).
- Three real-time Sorceress runs were cut by me at 25 to 30 wall minutes (stuck loop already proven); real-time Paladin run 1 hit the 50 wall minute cap. The `virtual_min` budget is not enforced on a real-time run (a run with `age` 31 was still going): V from the Sorceress runs.
- Orion could take only 1 to 3 of its 7 slots for most of the afternoon (the other agents held slots 0 to 3), so the Orion batches ran 1 to 3 at a time with load 36 to 83; both classes still reached 9 (Paladin) and 11 (Sorceress) valid runs.
- The first M4 Sorceress batch (11 runs) started from the clone that had already killed Andariel and was discarded; it is not in the table.
- A twin on the shipping bundle engine was not run (it is the owner's soak binary).
- The hosts differ in architecture and engine build; the Sorceress result being equal across them (92 kills, 16 potions) is the one cross-host V; for row A only the outcome class is comparable.

## 8. Raw table (V; one row per run; `wall_s` is the run's own seconds, `load` the host load1 at its end)

**Row A, Paladin seed 600, M4 (accelerated, quiet)**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4-00 | dead (`boss run killed`) | 15 | 188 | 0 | 13 | 20 | 34 | 7.37 | 161 | ccdf96f418 |
| pal-m4-01 | dead (`boss run killed`) | 17 | 207 | 0 | 11 | 20 | 42 | 6.70 | 167 | 10aba0d65a |
| pal-m4-02 | dead (`boss run killed`) | 18 | 220 | 0 | 11 | 20 | 45 | 6.40 | 167 | b4bb8dd576 |
| pal-m4-03 | dead (`boss run killed`) | 16 | 206 | 0 | 12 | 20 | 40 | 6.14 | 152 | 823e4cde38 |
| pal-m4-04 | dead (`boss run killed`) | 18 | 211 | 0 | 9 | 20 | 43 | 6.37 | 163 | cba5196470 |
| pal-m4-05 | dead (`boss run killed`) | 18 | 215 | 0 | 13 | 20 | 43 | 5.99 | 175 | 65e275af0f |
| pal-m4-06 | dead (quest done, no `killed` line) | 16 | 199 | 0 | 13 | 20 | 45 | 6.71 | 150 | c4c13cb42f |
| pal-m4-07 | dead (`boss run killed`) | 23 | 267 | 0 | 21 | 20 | 58 | 5.70 | 235 | 5e55664cd5 |
| pal-m4-08 | dead (`boss run killed`) | 18 | 220 | 0 | 11 | 20 | 46 | 5.68 | 167 | b4bb8dd576 |
| pal-m4-09 | dead (`boss run killed`) | 23 | 266 | 0 | 21 | 20 | 57 | 4.04 | 236 | 4583350190 |
| pal-m4-10 | dead (`boss run killed`) | 17 | 207 | 0 | 11 | 20 | 42 | 4.50 | 167 | 10aba0d65a |

**Row A, Paladin seed 600, Orion (accelerated, loaded); valid runs**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-orion-00 | dead (`boss run killed`) | 26 | 269 | 0 | 23 | 20 | 431 | 54.83 | 250 | 4785277cff |
| pal-orion-01 | dead (`boss run killed`) | 17 | 184 | 0 | 7 | 20 | 226 | 53.80 | 142 | 576c3e3831 |
| pal-orion-02 | dead (`boss run killed`) | 18 | 203 | 0 | 19 | 20 | 322 | 57.31 | 168 | fdd7c0b69d |
| pal-orion-04 | dead (`boss run killed`) | 17 | 188 | 0 | 9 | 20 | 330 | 60.54 | 147 | 37dafb8d38 |
| pal-orion-05 | dead (`boss run killed`) | 18 | 202 | 0 | 11 | 20 | 310 | 58.66 | 160 | e957828e8b |
| pal-orion-07 | dead (`boss run killed`) | 18 | 178 | 0 | 9 | 20 | 144 | 38.48 | 152 | ed92d13a92 |
| pal-orion-08 | dead (`boss run killed`) | 18 | 163 | 0 | 7 | 20 | 134 | 38.60 | 156 | 16ef287244 |
| pal-orion-09 | dead (`boss run killed`) | 13 | 178 | 0 | 9 | 20 | 159 | 45.91 | 137 | 4a9539f3a4 |
| pal-orion-10 | dead (`boss run killed`) | 16 | 177 | 0 | 7 | 20 | 326 | 37.75 | 140 | 4476a335e2 |

**Orion voids (not counted)**

| run | status | reason |
|---|---|---|
| pal-orion-03 (first pass) | BLOCKED | no result written (slot or runner failed: exit status 124) |
| pal-orion-06 (first pass) | BLOCKED | no result written (slot or runner failed: exit status 124) |
| pal-orion-08 (first pass) | BLOCKED | no result written (slot or runner failed: exit status 124) |
| pal-orion-09 (first pass) | BLOCKED | no result written (slot or runner failed: exit status 124) |
| pal-orion-03 (rerun) | BLOCKED | seeding: context deadline exceeded (read unix @->/home/jesse/d2d-lab/slots/1/d2d.sock: i/o timeout) |
| pal-orion-06 (rerun) | BLOCKED | seeding: context deadline exceeded (read unix @->/home/jesse/d2d-lab/slots/1/d2d.sock: i/o timeout) |

**Row A, M4, one Go thread (`GOMAXPROCS=1`)**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4g-01 | dead (`boss run killed`) | 17 | 204 | 0 | 12 | 20 | 52 | 9.89 | 169 | 008caa5190 |
| pal-m4g-02 | dead (`boss run killed`) | 16 | 187 | 0 | 13 | 20 | 48 | 10.15 | 162 | 75a7cb2b66 |
| pal-m4g-03 | dead (`boss run killed`) | 17 | 220 | 0 | 10 | 20 | 52 | 10.65 | 165 | 15d2261193 |
| pal-m4g-04 | dead (`boss run killed`) | 17 | 202 | 0 | 11 | 20 | 53 | 11.48 | 169 | 53e16b0e42 |
| pal-m4g-05 | dead (`boss run killed`) | 17 | 204 | 0 | 9 | 20 | 59 | 14.91 | 165 | 4097b2e28d |
| pal-m4g-06 | dead (`boss run killed`) | 17 | 222 | 0 | 8 | 20 | 59 | 13.96 | 159 | ee70e23c25 |

**Row A, M4, journal checkpoint every 25 ticks**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4f-01 | dead (`boss run killed`) | 17 | 207 | 0 | 10 | 20 | 47 | 15.51 | 166 | 9e9839539c |
| pal-m4f-02 | no split (RED) | - | - | - | - | - | 129 | 10.61 | 440 | b31a5e38fc |
| pal-m4f-03 | dead (`boss run killed`) | 20 | 251 | 0 | 16 | 20 | 58 | 11.51 | 192 | 68760b9fab |
| pal-m4f-04 | dead (`boss run killed`) | 15 | 190 | 0 | 13 | 20 | 45 | 9.93 | 154 | 65fc6e6dbe |
| pal-m4f-05 | no split (RED) | - | - | - | - | - | 130 | 10.35 | 499 | b58caa4460 |
| pal-m4f-06 | dead (`boss run killed`) | 36 | 464 | 0 | 38 | 20 | 106 | 10.35 | 375 | b3228ea505 |

**Row A, M4, seed 610**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4s610-01 | dead (quest done, no `killed` line) | 16 | 172 | 0 | 12 | 20 | 45 | 12.03 | 151 | fe6c17465c |
| pal-m4s610-02 | dead (`boss run killed`) | 34 | 404 | 0 | 32 | 20 | 95 | 9.62 | 346 | 68dd40e117 |
| pal-m4s610-03 | dead (`boss run killed`) | 35 | 360 | 0 | 32 | 20 | 98 | 8.42 | 354 | 29a416f8e9 |
| pal-m4s610-04 | no split (RED) | - | - | - | - | - | 150 | 21.03 | 443 | dbe9083f73 |

**Row A, M4, seed 611**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4s611-01 | no split (RED) | - | - | - | - | - | 170 | 13.45 | 248 | 4768aa4d21 |
| pal-m4s611-02 | dead (`boss run killed`) | 25 | 211 | 0 | 12 | 20 | 161 | 13.45 | 163 | 7d1cad481a |
| pal-m4s611-03 | dead (quest done, no `killed` line) | 39 | 389 | 0 | 44 | 20 | 164 | 10.42 | 423 | 3236e6f205 |
| pal-m4s611-04 | no split (RED) | - | - | - | - | - | 182 | 10.54 | 224 | bf35401d88 |

**Row A, M4, seed 612**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4s612-01 | dead (`boss run killed`) | 25 | 282 | 0 | 16 | 20 | 70 | 9.33 | 243 | 4c345dca03 |
| pal-m4s612-02 | dead (`boss run killed`) | 25 | 282 | 0 | 16 | 20 | 70 | 9.33 | 243 | 4c345dca03 |
| pal-m4s612-03 | dead (`boss run killed`) | 16 | 196 | 0 | 5 | 20 | 48 | 8.86 | 160 | 0b63b123a1 |
| pal-m4s612-04 | dead (`boss run killed`) | 16 | 216 | 0 | 5 | 20 | 49 | 8.86 | 157 | c1daeab903 |

**Row A, M4, REAL TIME (no lockstep), seed 600**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| pal-m4rt-01 | no split (RED) | - | - | - | - | - | 3008 | 22.41 | 310 | 75f4c33284 |
| pal-m4rt-02 | dead (`boss run killed`) | 21 | 161 | 0 | 12 | 20 | 1293 | 5.02 | 199 | 5fb49a59be |
| pal-m4rt-03 | dead (`boss run killed`) | 22 | 203 | 0 | 14 | 20 | 1362 | 27.34 | 209 | b884b1305a |

**Row B, Sorceress seed 601, 15 virtual minute window, M4**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| sorc-m4-00 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 4.96 | 92 | 12c0585920 |
| sorc-m4-01 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 4.96 | 92 | 12c0585920 |
| sorc-m4-02 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 5.01 | 93 | d4d3b657be |
| sorc-m4-03 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 54 | 5.01 | 92 | 12c0585920 |
| sorc-m4-04 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 8.13 | 92 | 12c0585920 |
| sorc-m4-05 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 8.13 | 92 | 12c0585920 |
| sorc-m4-06 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 6.76 | 92 | 12c0585920 |
| sorc-m4-07 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 6.76 | 92 | 12c0585920 |
| sorc-m4-08 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 6.99 | 92 | 12c0585920 |
| sorc-m4-09 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 53 | 6.99 | 92 | 12c0585920 |
| sorc-m4-10 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 48 | 4.88 | 92 | 12c0585920 |

**Row B, Sorceress seed 601, 15 virtual minute window, Orion**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| sorc-orion-00 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 188 | 36.56 | 92 | 12c0585920 |
| sorc-orion-01 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 187 | 38.28 | 92 | 12c0585920 |
| sorc-orion-02 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 788 | 75.58 | 92 | 12c0585920 |
| sorc-orion-03 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 460 | 38.85 | 92 | 12c0585920 |
| sorc-orion-04 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 174 | 37.54 | 92 | 12c0585920 |
| sorc-orion-05 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 208 | 38.99 | 92 | 12c0585920 |
| sorc-orion-06 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 250 | 39.48 | 92 | 12c0585920 |
| sorc-orion-07 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 175 | 36.60 | 92 | 12c0585920 |
| sorc-orion-08 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 235 | 50.19 | 92 | 12c0585920 |
| sorc-orion-09 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 194 | 36.88 | 92 | 12c0585920 |
| sorc-orion-10 | age 15 xp 596804 area 42 | 15 | 92 | 0 | 16 | 20 | 184 | 39.71 | 92 | 12c0585920 |

**Row B, Sorceress seed 601, M4, REAL TIME (runs 1, 2, 4 stuck in the Act 2 town: no age-15 minute line; 1, 2, 4 cut by me at 25 to 30 wall minutes)**

| run | outcome | split min | kills | deaths | potions | clvl | wall s | load1 | decision events | decision signature |
|---|---|---|---|---|---|---|---|---|---|---|
| sorc-m4rt-01 | no split (BLOCKED) | - | - | - | - | - | 1502 | - | 591 | 5dafac44ce |
| sorc-m4rt-02 | no split (BLOCKED) | - | - | - | - | - | 1502 | - | 517 | 5201007546 |
| sorc-m4rt-03 | age 15 xp 596977 area 40 | 15 | 105 | 0 | 17 | 20 | - | - | 94 | 1d7bcfb9e4 |
| sorc-m4rt-04 | no split (BLOCKED) | - | - | - | - | - | 1601 | - | 593 | 6ac59d219d |

