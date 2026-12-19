# sr-p5 T6 stretch: 60,000 ticks, autoloot on, a wall-time delay, one core

> status: current, 2026-12-19 (card t6stretch, TASK-75117; Fable review F1). Follows [sr-p5-t6-rerun2.md](sr-p5-t6-rerun2.md) (green at 12,000 ticks, autoloot off, 13 to 15 s wall). Headless d2d on the lab worker host, no game window, nothing of anyone else touched. The fork was not changed.

## Verdict

**RED, in two places, both wall-time dependent (V, journals and raw `state` text below).** The stretched T6 is identical for about 400,000 records and 240 equal checkpoints (four games) when the runs only differ by load; it diverges as soon as a run is slowed by a wall delay or pinned to one core:

| Run (seed 23, 60,000 virtual ticks, autoloot ON, `-ignore` NOT used) | Wall | Result against run A (plain) |
|---|---|---|
| st-B, st-C (plain, twins of A) | 75 s | identical to the end of the run (see "end of run" below) |
| st-D, `D2DCTL_DELAY_MS=3` | 5.5 min | identical to the end of the run; NOT over 10 minutes |
| st2-B and st4-B, `D2DCTL_DELAY_MS=8` | 15.3 min (12:22:25 to 12:37:43; 12:43:07 to 12:58:22) | **DIVERGES at record 62692 (game 1, tick 9757), same place in both runs (V, reproduced)** |
| st-E and st3-B, `taskset -c 3` (one core) | 2 min | **DIVERGES at record 169580 (game 2, tick 13785), same place in both runs (V, reproduced)** |
| st2-C, st2-D, both pinned to the same core at once | 3 min | diverge at record 79250 (game boundary, tick 13094), identical to each other; cause U (no raw `state` kept for these) |

Record numbers are `d2ddet compare` lines in the journal files `st-*.jnl`, `st2-*`, `st3-*`, `st4-*` in the run dir `det-st` on the worker host (not committed; sizes 24 MB).

## 1. What ran (V)

- Bot: `go build ./cmd/d2bot` at the tip of `agent/sctail` after `git merge origin/main` (scjournal and sclockstep2 present, `docs/probes/sr-state-tokens.md` present: the journal masks only `sfx=` and `music_old=`). Comparer built from the same tree. d2d: the P5 build (sha256 `f9178f48...`), `--lockstep`, `SDL_VIDEODRIVER=dummy`. Fresh Sorceress `Dety`, seed 23, `--goals campaign`, `D2DSOAK_HOURS` = 60000/90000 (2400 virtual seconds), journal checkpoint every 250 ticks. At most 2 d2d at once, nice 19, host load 5 to 9 on 16 cores.
- A private copy of `tools/d2ddet/pair.sh` in `det-st` with three env switches (the repo script is unchanged): `AUTOLOOT` (default off) replaces `--toggle autoloot=off` by `autoloot=${AUTOLOOT}`; `DELAY_RUN=<letter> DELAY_MS=<n>` sets `D2DCTL_DELAY_MS` for that run only; `PIN_RUN=<letters> PIN_CPU=3` puts `taskset -c 3` in front of that run's bot (the child d2d inherits it). Command of the first set: `D2D_AGENT=sctail D2D_BIN=<p5-build>/apps/d2d/d2d SDL_VIDEODRIVER=dummy PAR=2 AUTOLOOT=on DELAY_RUN=D DELAY_MS=3 PIN_RUN=E ./pair.sh st d2bot.st 23 60000 40m 5`; then `st2` (N=4, B delayed 8 ms, C and D pinned), `st3` and `st4` (N=2, one pinned or one delayed, with `D2DCTL_JOURNAL_RAW=state`).
- `D2DCTL_DELAY_MS` (this card, `internal/d2dctl/client.go`): after every exchange the client sleeps that many wall milliseconds; off by default. `Client.SetDelay(d, sleep)` is the test seam (fake sleeper, `TestDelayAfterEveryExchange`, `TestDelayOffByDefault`).
- Compare: `d2ddet compare A B` WITHOUT `-ignore`. One normalisation, see "per-run socket path" below.

## 2. What the runs contained (V, bot logs of st-A and st-E, equal in both)

The 60,000 virtual ticks are four games in a row (`new game requested` 3 times, `re-entered the game` 5, journal ticks restart at 3 in each game; game lengths 13094, 13972, 16491 and about 4400 ticks).
- Areas: Rogue Encampment (town), Blood Moor, Cold Plains, Den of Evil (levels 1, 2, 3, 8); tick lines 17 town, 168 Blood Moor, 6 Cold Plains, 39 Den of Evil. Character level 1 to 4, 309 kills, 1 boss kill, 30 drops, 13 potions used.
- Deaths: 0. Town trips: 6 (`town trip`), one by walking after `no portal source (empty)`, one portal cast refused, one crowd retreat with a portal, resupply and restock visits, 3 `back to field` returns.
- Autoloot on: 100+ `loot:` lines (picked, filtered, no room, `pack full`), `loot_memory` trips 3.
- Link waits: 21 arrivals (11 level 1, 7 level 2, 1 level 3, 2 level 8), every one `0 levels not linked`: the neighbour link wait never had to wait (`d2dworld.waitLinked` path not stressed).
- Wall time was stretched (15 min with the delay), activity was not: no death, one boss kill, no act change.

## 3. Divergence 1: the delayed run (V)

First difference: record 62692, game 1, tick 9757, the `state` read right after `key i` (the bot opens the inventory). Both delayed runs (st2-B, st4-B) diverge there; their plain twins agree with A. This is a REPLY difference under identical commands. Raw `state` text of that record (`D2DCTL_JOURNAL_RAW=state`, st4): run A `inventory=0 pad_field=1 panel_tab=-1`, delayed run `inventory=1 pad_field=0 panel_tab=3`, every other token equal after masking `sfx=` and `music_old=`.

Reading: the panel flag is already set in the slow run and not yet in the fast one at the same virtual tick: `key i` is queued to d2d's input and consumed by the game thread on wall time, not at a step (S: inferred from the two states and the fact that the delay only changes wall time between the exchanges; the fork's key path was not read, U). This is a d2d/lockstep issue (a key press is not applied at a defined tick) that the bot code path `cmd/d2bot/d2dwire.go:409` (portal: `key i`, then reads) and any other `key` followed by a read is exposed to. It also explains why the earlier 13 to 15 s runs could not see it: no wall time passes between a key and the next read.

Ready card text for the bot lane (or the fork lane; owner picks): "Lockstep: make `key`, `click` and `move` take effect at a defined tick. Either the fork applies the input before it answers (reply after the game thread consumed it), or the bot always `step 1` before it reads a state that depends on the key. Acceptance: st-style pair (seed 23, 60,000 ticks, autoloot on) with `D2DCTL_DELAY_MS=8` on one run compares identical to a plain run; check `inventory=` in the `state` text right after `key i`. Owns: `internal/d2dinput` or the fork card; evidence: this document."

## 4. Divergence 2: one core (V, twice)

First difference: record 169580 (the 169,580th record, game 2, tick 13785), a COMMAND difference with equal checkpoints (108 equal, last at tick 13752). After `key i` (tick 13767) and `step 18` run A does a full snapshot read (`state ...` from `d2dsrc.(*Source).Read:251`), the pinned run goes straight to `debug itemat 127` from `main.d2dPortal.func1:271` (`cmd/d2bot/d2dwire.go`, the town-portal verb) and reads later. The same record and tick in st-E and st3-B. A reader goroutine that is not on the stepping goroutine, or a read served by a cache in one run only, is the candidate; which one is U (the journal site names only the top frame). The guard runs on the stepping goroutine (`Pacer.Watch`) and `Reader.Recent` measures on the virtual clock (`internal/d2denv/reader.go`, `env.go:96`), so neither is the obvious wall reader.

Ready card text for the bot lane: "Find the wall-timed reader at the town-portal verb. Add the caller chain (not only the top frame) to the journal site, rerun `AUTOLOOT=on PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2`, and name the goroutine that issues the `state` read in the plain run at record 169580 (game 2, tick 13785, right after `key i`, `step 18`). Owns: `internal/d2dctl/journal.go`, `cmd/d2bot/d2dwire.go`. Acceptance: the pinned and the plain run agree through that record."

## 5. Other findings

- End of run (known, section 3 of sr-p5-t6-rerun2): A against B, C and D agree for 397,489 to 398,673 records (241 to 242 equal checkpoints, to tick 4250) and then differ in the trailing `step 3` against `save` of the last game, 3 ticks. Still the run-end race; unchanged by this card.
- Per-run socket path (V): at the end of each game the bot sends `save`, `quit` and then one `state`, which fails; the journal digest text of that failure contains the per-run socket path (`fail:write unix @->.../d2d-st-A.sock: broken pipe`), so every pair differs at record 79247 for a harness reason. `d2ddet compare` on the raw journals therefore reports a false divergence at the first game end. I compared on copies with the socket name replaced (`sed s#d2d-st-X.sock#...#`). Card text: "journal: replace a failed exchange's text by `fail` plus the error class (no path); owns `internal/d2dctl/journal.go`".
- The delay run of 3 ms lasted 5.5 minutes, not over 10; 8 ms gave 15 minutes.

## Not done (U)

- Another seed, another day, a second host. The cause of the st2-C and st2-D divergence (two pinned runs on one core). Whether `key` is the only input that is applied on wall time.
- Not run in the live game (headless d2d only).
