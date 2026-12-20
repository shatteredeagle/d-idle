# sr-p5 T6 stretch 5: clean origin/main (all six fixes), 60,000 ticks, autoloot on, six runs

> status: current, 2026-12-20 (card t6stretch5, TASK-75177). Follows sr-p5-t6-stretch3.md. Headless d2d on the lab worker host, one d2d at a time, nice 19, no window, nothing of anyone else touched, the fork not changed. Tags: V verified (journal, log or code read, said how), S secondary, U unverified.

## Verdict

**Not identical to the end: RED at the run end only (V, `d2ddet compare` with no `-ignore`, every pair).** Every pair is identical for 383,131 to 383,716 records and 243 equal checkpoints (last equal checkpoint tick 7251), through all four game boundaries into the last game. The first diverging place is in the run-end shutdown, at the final virtual tick 7263, one record sequence before `quit`. This differs from stretch 3: the run end is no longer a tick race (V: all six runs end with `quit` at tick 7263, same tick, no `step 3` vs `save` 3 ticks apart; runendfreeze works for the tick). What remains is the number of town-adapter polling records issued at the frozen tick 7263 before `quit` (A 383,776 / B 383,182 / C 383,668 / D 383,758 / E and F 383,767 records in total).

E vs F (the one-core pair, pinned to CPU 3, run one after the other) are IDENTICAL to the end: 383,767 records. Run-end save behaviour (runendfreeze AC4 pair): E and F agree on `quit` as the last record and exit 0; the other pairs differ only in how many polls precede it.

## Tree and commands (V)

- Clean checkout of origin/main, worktree `the run worktree`, commit `cfa3fa89d011b8f88c99d2dce93006dec332991f`, `git status` clean (no merge, no uncommitted diff). The six fixes (yieldclock, featsread, runendfreeze, waitpoll, keytick, journalfix) are on that main (runendfreeze merge visible in `git log`).
- Build: `go build -o d2bot.s5 ./cmd/d2bot` and `./cmd/d2ddet` from that tree at nice 19. sha256 d2bot `d469c2481233a54b...`, d2ddet `1ae8d001f5dcb72391ff...`.
- `tools/d2ddet/pair.sh` in the repo has no `AUTOLOOT`, `DELAY_RUN` or `PIN_RUN` switches (U whether a card exists for that); the run used the private copy of stretch 3 (`pair.sh`, copied to `pair.sh`, not committed).
- d2d: the P5 build as in stretch 3 (`<p5-build>/apps/d2d/d2d`), `--lockstep`, `SDL_VIDEODRIVER=dummy`, fresh Sorceress `Dety`, `--goals campaign`, seed 23 (one seed only), 60,000 ticks (`D2DSOAK_HOURS` 60000/90000), checkpoint every 250, autoloot on, `D2DCTL_JOURNAL_CHAIN=1`.
- Command (`det-st5/run.sh`): `D2D_AGENT=t6stretch5 D2D_BIN=<p5-build>/apps/d2d/d2d SDL_VIDEODRIVER=dummy PAR=1 AUTOLOOT=on DELAY_RUN=C DELAY_MS=8 PIN_RUN=D,E,F PIN_CPU=3 D2DCTL_JOURNAL_CHAIN=1 ADDR_BASE=8700 nice -n 19 ./pair.sh s5 d2bot.s5 23 60000 40m 6`. Through agentrun (pair.sh registers itself). Six runs: A, B plain; C 8 ms wall delay; D, E, F pinned to one core (`taskset -c 3`). Run dir `` (journals `s5-?.jnl`, logs `bot-s5-?.log`, `run.out`).
- Load: the 5-min load was 14 to 17 at the start (under 20), then rose to 35-44 (the lab arms plus my run; C took 18 min wall under that load), back to 16 at the end. All six exit 0 (`bot-s5-?.log` ends `exit 0`).

## Compare output (V, `d2ddet compare`, no `-ignore`, exit 1 except E vs F)

| Pair | Result |
|---|---|
| A vs B | DIVERGE at record 383131, 243 equal checkpoints, last equal tick 7251; tick 7263: A `state`, B `cmd use 7` |
| A vs C | DIVERGE at record 383617, same checkpoints and tick; A `state`, C `cmd use 7` |
| A vs D | DIVERGE at record 383707; A `state`, D `cmd use 7` |
| A vs E | DIVERGE at record 383716; A `state`, E `cmd use 7` |
| A vs F | DIVERGE at record 383716; A `state`, F `cmd use 7` |
| D vs F | DIVERGE at record 383707 (D `cmd use 7`, F `state`) |
| B vs C | DIVERGE at record 383131 |
| **E vs F** | **IDENTICAL: 383,766 records, 243 checkpoints, last checkpoint tick 7251** |

d2ddet classification in every red pair: COMMAND differs, identical state so far (BOT-SIDE).

## First diverging tick and cause

- Tick 7263 (final tick of the run, 12 ticks after the last equal checkpoint at 7251). The context is the same in all pairs: `debug portals`, `debug states`, then one run reads `state` where the other issues `cmd use 7` (use item 7, the town portal scroll). Chain of `cmd use 7`: `d2dinput.(*Controller).UseItem:8 < town.(*Town).portalByVerb:31 < town.(*Town).openPortal:246 < town.(*Town).ToTown:87 < main.townAdapter.ToTown:186` (V, journal chain). The polls around it: `hand.(*Hand).Wait:77 < hand.(*Hand).Fresh:63 < town.(*Town).portalByVerb:35`, `d2dtown.(*Adapter).snapshot:128`.
- All six runs end with the same last record, `quit` from `d2denv.(*Proc).SaveExit:323 < Cycler.ExitGame:527 < main.shutdownSeq.run:408` (V). So the shutdown starts at the same tick, but while it runs the town-walk is still polling at the frozen tick 7263: the count of records at tick 7263 in the last game differs per run (A/E/F hold 2,033 / 2,024 / 2,024 records at tick 7263 in all games' sum; B only 1,439; counts include earlier games, so only the total differences are exact: 383,776 / 383,182 / 383,668 / 383,758 / 383,767 / 383,767).
- Cause, S (code read, not traced): `Hand.Wait` (`internal/town/hand/hand.go`) loops `Fresh()`, then `Clock.Sleep(settle)`; with the clock frozen at the run end the sleep does not advance time, so how many polls and which command come before `quit` arrives depends on wall time. U that this is the only wall-dependent read: the chain does not show who calls `SaveExit` or when (the shutdown signal is outside the stepping goroutine). The place is after the last equal checkpoint and after all play; not in play (V: 243 checkpoints equal, 380,000+ identical records, through game 5).
- Not seen in this sample (V, identical prefixes through all five games in all six runs): the stretch 2 boundary `state` poll, the yield hold, the `dump quests` skip, the tick 5455 guard place, the run-end `step 3` vs `save` race.

## Still red / ready card text

"Run-end shutdown determinism: when the soak stop freezes the clock (runendfreeze) the town walk (`town.ToTown` > `portalByVerb` > `Hand.Wait`) keeps polling on a frozen clock until the wall-timed `quit` lands, so the journal ends with a different number of records and a different command (`cmd use 7` vs `state`). Make the stop abort the pending `Hand.Wait` / `ToTown` at the freeze (context cancel at the freeze tick) or journal no records after the freeze. Acceptance: `PAR=1 AUTOLOOT=on PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2` compares identical to the end with no filter, twice. Owns: the stop path (`cmd/d2bot` shutdownSeq, `internal/town/hand`)."

## Not done (U)

Other seeds (one seed, again), deaths, a delay other than 8 ms, a second day. Whether the tick-7263 polling would also differ with `-min-checkpoints` raised: not relevant, the compare floor was passed (243 checkpoints). Headless d2d only, nothing in a live game; no writes to game state.
