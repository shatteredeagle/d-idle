# drvspike: who touches the game off the stepping goroutine (T6 stretch pairs)

> status: current, 2026-12-19 (card drvspike, TASK-75154; sizing spike behind docs/research/driver-protocol-2026-12-19.md section 3.3). Headless d2d on the lab worker host, no game window, one d2d at a time at nice 19, the fork not changed. Tags: V verified (run, journal or code read, said how), S secondary or inferred, U unverified.

## Verdict

1. **The owner check found almost nothing off the owner in a T6 (V).** In 8 runs of 60,000 ticks (about 383,000 journaled exchanges each, four games) the only game exchanges from a goroutine other than the stepping one are `save` and `quit` at the run end, 2 per run (the known run-end race of sr-p5-t6-rerun2 section 3). The 5 to 7 off-loop actors of drvproto (quest hand-in, auto hand-in, item choice, invdesk read, cheat gate, feat watcher, pact) did not exchange once: this T6 does not exercise them (V: no `go` of theirs ran an exchange; U why for each, see "What the T6 does not reach").
2. **Record 169580 / game 2 tick 13785 is NOT an off-owner exchange (V), but its twin reproduced and has a different cause (V that it recurs, S for the cause).** In the one-core runs of the first batch BOTH pinned runs diverged at the same shape as record 169580: `key i`, `step 1`, `step 18`, then run A reads `state` (site `bot.(*Runner).guardOnce:1219`, the guard's look) and the pinned run goes straight to `debug itemat` from `main.d2dPortal.func1:271`. Records 212477 to 212479 (game 1, tick 7799, run C) and 375022 to 375024 (game 1, tick 6301, run D). Zero off-owner exchanges were logged in those runs before or after. The guard's `state` read is missing in the pinned run: the guard is registered by a goroutine, see 3.1.
3. **The estimate moves: T6-green needs about 8 to 14 h, not 25 to 40, but the 25 to 40 stays for the unexercised actors (U).** Sections 4 and 5.

## 1. The switch (V, tests)

`D2DCTL_OWNER_LOG` (off when unset; `1` or `stderr`: stderr; anything else: a file appended to). Code: `OwnerCheck` in `internal/d2dctl/client.go`, `Pacer.Sleep` claims in `internal/d2dinput/pacer.go`.
- The first goroutine to call `Pacer.Sleep` owns the tick (`owner: goroutine N owns the tick`). Before that nothing is logged (setup, character select).
- Every `Client.Do` from another goroutine writes `owner: OFF verb=<verb> tick=<n> g=<goroutine> owner=<goroutine> site=<up to six frames outside d2dctl>`; the full stack is written once per site (`owner: STACK`). A `Pacer.Sleep`, `Pacer.Watch` or `Pacer.AfterGame` call from another goroutine is logged with verb `sleep`, `watch`, `aftergame` (the latter two are not exchanges: they are the registrations whose callbacks run on the owner, added in the second commit because of finding 2).
- `tick` is the journal's tick when `D2DCTL_JOURNAL` is open (it restarts at each game, like the record numbers of `d2ddet`), else the ticks stepped through this client.
- Log-only: no behaviour change. Tests: `TestOwnerCheckLogsOffOwnerOnly`, `TestOwnerCheckOffByDefault` (`internal/d2dctl/client_test.go`), `TestPacerClaimsOwnerOnFirstSleep` (`internal/d2dinput/pacer_test.go`).

## 2. What ran (V)

- Bot: a throwaway scratch worktree of this branch with `git merge agent/journalfix agent/keytick` (clean), `go build ./cmd/d2bot ./cmd/d2ddet`, removed after the runs. `D2DCTL_JOURNAL_CHAIN=1` in every run (six-frame caller chain in each journal record). Same d2d (P5 build), seed 23, 60,000 ticks, `--goals campaign`, autoloot on, fresh Sorceress, checkpoint every 250 ticks, as sr-p5-t6-stretch2.
- Private copy of `pair.sh` (run dir `det-drvspike` in the lab dir on the worker host, not committed) with `AUTOLOOT`, `PIN_RUN`/`PIN_CPU` and one added env, `D2DCTL_OWNER_LOG=<run>.own`. `PAR=1` (one d2d at a time), `nice -n 19`, 5-minute load 6 to 8 at the starts.
- Batch 1 (first commit only: no `watch` lines): `ds` A and B plain, C and D `taskset -c 3`. Batch 2 (second commit): `dt` A plain, B (failed at start: the API port 8481 was taken, not a bot finding), C one core; `du` A plain, B and C one core, `ADDR_BASE=8590`. 8 valid runs, each `exit 0`. Plain runs take 80 to 100 s; the two batches took 4 to 5 min each.

## 3. Table: off-owner call sites with counts (V, `.own` logs, per run)

| Site (outside d2dctl, first frames) | Verb | Per run | Runs with it | Does it change what the game sees |
|---|---|---|---|---|
| `d2denv.(*Proc).SaveExit:310` < `Cycler.ExitGame:518` < `main.runD2D.func35:666` < `main.shutdownSeq.run:408` < `main.runD2D:672` | `save` | 1 | all 8 | yes, at the run end: the shutdown sequence runs on the main goroutine while the loop still steps; this is the known 3-tick trailing difference (`save` against `step 3`), not a T6 mid-game bug |
| `d2denv.(*Proc).SaveExit:318` (same chain) | `quit` | 1 | all 8 | same |
| `bot.(*Runner).guard:1177` < `runAction.func1:434` (through `LateClock.Watch:243`, `Pacer.Watch:180`) | `watch` registration (no exchange) | 263 | 5 of 5 runs of batch 2 (not logged in batch 1) | its callback runs on the owner, so no exchange is off-owner; the REGISTRATION is: see 3.1 |
| every other `go` in `cmd/d2bot` and `internal/` | none | 0 | | not exercised, see below |

Total off-owner exchanges per run: 2 (of about 383,000). Counts are identical across the runs of each batch (V).

### 3.1 The guard registration race (S, strong)

`runAction` (`internal/bot/loop.go:426` to `:436`) starts the guard with `go func() { r.guard(...) }()` and calls the action `f(tctx)` straight after. Under lockstep the guard's only job is `Pacer.Watch(every, fn)` (`loop.go:1177`), which records `last = p.cur` at the moment of registration; `fn` then runs on the stepping goroutine after the chunk that crosses a multiple of `every`. Which tick the guard first looks at therefore depends on how soon the new goroutine got to run, i.e. on the scheduler. On one core the goroutine can start after the action's first `Sleep` (the town portal: `key i`, `step 1`, `step 18`): the pinned runs C and D of batch 1 have no guard `state` after `step 18` at tick 7799 / 6301, run A has one (`guardOnce:1219`); the pinned run's guard `state` comes one tick later (record 212482, tick 7800, same site). That is the whole difference at records 212479 and 375024, and it is the same shape as record 169580 of the first stretch (V for the journal facts; S that the registration timing is the cause: no log names the moment of registration, and `fired`/`busy` were not read from a run). It is a race that changes WHEN the guard looks, hence which commands the bot issues, with no off-owner exchange.
- Not every pinned run hits it (V): 2 of 2 in batch 1, 0 of 3 in batch 2 (dt-C, du-B, du-C passed that point; each diverged later for other known reasons: dt-C and du-C at the game boundary poll of sr-p5-t6-stretch2 section 1, du-B at game 4 tick 16803, not analysed).
- Fix shape (U, not tried): register the watcher synchronously before `f` starts (call `Watch` on the action goroutine, then `go` only the non-lockstep loop), plus the existing `stop` on return. Test with a fake `Pacer` that counts the order.

## 4. What the T6 does not reach (U for the counts)

Static inventory (S, grep of `go` statements and `time.NewTicker` in `cmd/d2bot` and `internal/`, non-test): about 110 `go` sites in 60 files, most of them servers, viewers, the API, capture and the fleet (no game). Those that can send a game verb:
- `internal/questboard/desk.go:1200` (`runHandIn`), `choice.go:397` (`runChoice`), `auto.go:511` (`autoHandIn`): quest hand-in, item choice. Not reached: no quest turn-in in an Act 1 T6 of 60,000 ticks.
- `internal/invdesk/instant.go:287`: capability read. Not seen in the runs.
- `internal/cheat/gate.go:47`: setup only. `gate` was nil in these runs (managed headless: `if gate != nil` at `cmd/d2bot/d2dbackend.go:337`), so `watchFeats` (`:339`, 30 s wall ticker) did not run either.
- `cmd/d2bot/pactwire.go:67` (2 s wall ticker): `pact.Off` or no pact configured; not running.
- `cmd/d2bot/savesafewire.go:83` (save guard, wall ticker `saveGuardPoll`), `cmd/d2bot/questwire.go:101`, `cmd/d2bot/senseshistory.go:136`, `cmd/d2bot/probe.go:20` and `live.go:245` (`probeStates`), `internal/d2denv/env.go:120` (`traceLoop`) and `:310` (ticker), `internal/d2denv/proc.go:267`: wall tickers or goroutines that may read the game; none logged an exchange in these runs, so either they do not run in a managed headless T6 or they do not send. U which; I did not read them.
- On the owner by design (no change needed): the guard callback, `autoallocwire.go:273` (`Pacer.Watch`), `AfterGame` timers.

So: **5 to 7 off-loop actors (drvproto) = 6 found by grep, 0 exercised.** Measured in the T6: 2 exchange sites (`save`, `quit` at shutdown) and 1 registration site (the guard).

## 5. Updated estimate (U, from the counts above)

| Piece | drvproto | Now |
|---|---|---|
| Owner check and its test | 3 h | done here (this card), refusal mode 1 to 2 h on top |
| Guard registered before the action starts, with a test, then the pinned T6 reruns | not in the list | 3 to 5 h |
| Shutdown `save`/`quit` on the loop (the run-end race) | not in the list | 2 to 3 h |
| Questboard (3 goroutines) on the loop | 8 to 14 h | unchanged, U: not exercised, not read again |
| invdesk, feats, pact on the loop | 4 to 8 h | unchanged, U |
| lockstepclocks2 and bot-side input tick | 7 h | unchanged |
| Reruns and records | 4 to 6 h | unchanged |

- To get the **stretched T6 green on what it exercises**: the guard registration, the shutdown, then the two known sites of sr-p5-t6-stretch2 (game boundary poll, yield hold clock) and the unexplained `dump quests` skip: about 8 to 14 h (U).
- To make the **bot tick-synchronous in general**: the drvproto 25 to 40 h stays (U). This spike lowers the T6-relevant part and does not shrink the questboard, invdesk, feats and pact moves, because no run touched them. A T6 that does exercise them (a quest turn-in, the cheat gate on) is needed before their cost can be called measured.

## 6. Not done (U)

- Was the guard registration the cause of every pinned-run divergence? Only that of records 212479 and 375024 (same shape as 169580) is named; the other late divergences (du-B tick 16803, the game-boundary poll) are not this.
- A run with delay (`D2DCTL_DELAY_MS=8`, 15 min) was not repeated; the owner check was not run in a scenario with quests or the gate.
- Whether a stepping goroutine change at a game boundary (new Runner) could move the owner: it did not in these runs (one `owns the tick` line per run).
- Not run in the live game (headless d2d only).
