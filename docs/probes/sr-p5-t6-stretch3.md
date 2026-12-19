# sr-p5 T6 stretch 3: main plus all six bot fixes, 60,000 ticks, autoloot on

> status: current, 2026-12-19 (card t6stretch3, TASK-75169). Follows sr-p5-t6-stretch2.md (branch agent/t6stretch2, not merged yet) (three smaller red places). Headless d2d on the lab worker host, no game window, one d2d at a time, nice 19, nothing of anyone else touched, the fork not changed. Tags: V verified (journal, log or code read, said how), S secondary, U unverified.

## Verdict

**GREEN apart from the known run-end `save` race (V, `d2ddet compare` with no `-ignore` and no filter, every pair).** Every pair is identical for 381,962 to 383,184 records and 243 or 244 equal checkpoints, through all four game boundaries to the last game, and then differs only by the run-end race: one run issues `step 3` where the other already issues `save`, 3 ticks later (sr-p5-t6-rerun2 section 3). All three red places of stretch 2 (the wall-polled boundary `state`, the yield refusal hold, the skipped `dump quests`) and the first-stretch ones are gone in this sample.

| Pair (seed 23, 60,000 ticks, autoloot ON) | Wall | `d2ddet compare`, exit 1 for all but D vs F |
|---|---|---|
| A vs B (plain twin) | 65 s each | identical 383,184 records, 244 checkpoints (last tick 7502); then A `step 3` (tick 7622) vs B `save` (7619) |
| A vs C (`D2DCTL_DELAY_MS=8`) | 907 s = 15.1 min (over the 10 min bar) | identical 381,962 records, 243 checkpoints (last 7251); then A `step 3` (7310) vs C `save` (7307). No `WaitInGame` filter was needed |
| A vs D (one core, `taskset -c 3`, run alone) | 88 s | identical 382,445 records, 243 checkpoints; then A `step 3` (7433) vs D `save` (7430) |
| A vs E (one core) | 88 s | identical 382,514 records, 243 checkpoints; then A `step 3` (7451) vs E `save` (7448) |
| A vs F (one core) | 88 s | identical 382,445 records; then A `step 3` (7433) vs F `save` (7430) |
| D vs F (the one-core pair, same pinning, run one after the other) | | **IDENTICAL: 382,447 records, 243 checkpoints, the end included** (both `save` at tick 7430) |
| E vs F | | identical 382,445 records, then E `step 3` (7433) vs F `save` (7430): the same 3-tick end race |

First differing command in every red pair is at the run end, not in play: the `step 3` of the longer run is a step after the soak stop where the other run already saves (U that the stop is decided from a wall-timed read: the journal chain at that record does not name the line, so no file:line); the race is the known one and is after the last equal checkpoint. In every red pair the context shows the same state: only the command differs (d2ddet: BOT-SIDE).

All six runs (A to F) ended `exit 0`; D is the one-core run alone, E and F the one-core pair.

## The two pinned divergences of before (V)

- Game 2 tick 1826 `dump quests` (stretch 2, A vs E): gone. `dump quests` is issued at ticks 1801, 1807, 1813, 1819, 1826, 1832, 1838, 1844, 1850 in game 2 in all six runs (V, scan of the six journals), including the three pinned ones. One caveat: E and F are pinned and run alone, so the quest-cache race is not stressed more than in stretch 2 (the cause there was U); featsread's change moves the 30 s feats reading onto the stepping goroutine, which fits.
- Tick 5455 missing guard fire (featsread's pinned pair, tree without guardreg): gone. The place is exercised: game 5 tick 5455 has a full guard poll in A (`bot.(*Runner).guardOnce` ... `guardSnapshot:1415`, the `state`, `dump player...`, `monsters`... records at tick 5455, V from the chain), and A, D, E and F are identical through it (the compares above are identical past record 380,000). `internal/bot/loop.go:428` registers the guard before the action runs (guardreg, `bc715908b`). Three pinned runs agree, so the sample is three, not one.

## What ran (V)

- Bot: a throwaway scratch worktree (detached, never committed to a branch, removed at the end) of origin/main with `git merge` of `agent/journalfix`, `agent/keytick`, `agent/guardreg`, `agent/yieldclock`, `agent/featsread` (all clean, no conflict) and the staged, uncommitted code diff of the waitpoll worktree applied with `git apply --3way` (clean, no conflict; its card file left out). Merged tip before the patch `ef5d10d8a`. `go test -p 1 ./internal/d2dctl ./internal/d2denv` passed there. `go build ./cmd/d2bot ./cmd/d2ddet` from the same tree: d2bot sha256 `e74dd7299b572c67...`, d2ddet `cd2daf440eb3e217...` (refuse-short-journal exit 3 is in it; no pair was refused).
- d2d: the P5 build as before (sha256 `f9178f4806ec...`), `--lockstep`, `SDL_VIDEODRIVER=dummy`, fresh Sorceress `Dety`, `--goals campaign`, seed 23, `D2DSOAK_HOURS` = 60000/90000, checkpoint every 250 ticks, `--toggle autoloot=on`, `D2DCTL_JOURNAL_CHAIN=1`.
- Command (the stretch 2 `pair.sh` copy, run dir `det-st3` in the lab dir on the worker host, not committed): `D2D_AGENT=t6stretch3 D2D_BIN=<p5-build>/apps/d2d/d2d SDL_VIDEODRIVER=dummy PAR=1 AUTOLOOT=on DELAY_RUN=C DELAY_MS=8 PIN_RUN=D,E,F PIN_CPU=3 D2DCTL_JOURNAL_CHAIN=1 ADDR_BASE=8600 nice -n 19 ./pair.sh s3 d2bot.s3 23 60000 40m 6`, started through `tools/agentrun.sh t6stretch3`. PAR=1: one d2d at a time, so D, E, F ran alone. The 5-min load was 7.9 at the start (waited until under 8), then 2 to 6.
- Compares: `d2ddet compare s3-A.jnl s3-X.jnl` with no `-ignore` and no filter (pair.sh runs them itself), plus D vs F and E vs F by hand.

## Activities in the runs (V, journals and `bot-s3-*.log`, equal in all six)

- Five games in a row: four boundaries at records 81,454, 162,755, 226,690 and 331,002 (lengths 13,020, 12,527, 10,388, 16,803 ticks, then about 7,500). The game boundaries and their tick lengths are the same in all six runs.
- Guard polls in every game (records with a `guardOnce` chain: 1,349 / 1,046 / 1,286 / 2,341 / 1,822 per game, the same counts in all six runs).
- Bot behaviour (the same campaign as stretch 2: Blood Moor, Den of Evil, town trips, kills, loot): not recounted here, the logs are the size of stretch 2 (1.57 MB each) and the journals are equal.
- Deaths, link-wait stress and a delay other than 8 ms: not measured here (U).

## Still red

Only the run-end `save` race (3 ticks, after the last equal checkpoint), known and unchanged. If the gate wants "identical to the end", the card for it:

"Run-end determinism: the soak stop (`D2DSOAK_HOURS` reached) must fire at the same virtual tick in every run; today the bot issues `save` 3 ticks apart (7619 vs 7622, 7307 vs 7310). Find where the stop is read (a wall-timed goroutine or a wall deadline checked between steps) and test the stop on the env clock. Acceptance: `PAR=1 PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2` compares identical to the end with no filter, twice. Owns: the stop path in `cmd/d2bot` (the file is not named by the journal chain; a chain-depth raise at the `save` record names it)."

## Not done (U)

Other seeds, a second day, the delayed run with a delay other than 8 ms, a run that stresses the neighbour link wait, a deathful run. Headless d2d only, nothing in the live game.
