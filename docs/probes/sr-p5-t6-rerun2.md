# sr-p5 T6 re-run 2 after lockstepalloc and lockstepclocks

> status: current, 2026-12-19 (card srt6rerun2, TASK-75108). Follows [sr-p5-t6-rerun.md](sr-p5-t6-rerun.md) (re-run 1, red) and [sr-p5-t6-divergence.md](sr-p5-t6-divergence.md). Headless d2d runs on the lab worker host, no game window, nothing of anyone else touched. The fork was not changed; the only fork build cited is the P5 build `5051ddd36` (fork's private remote, branch `scenario-runner`).

## Verdict

**GREEN for the gate: five same-seed full-bot runs on main are identical to 12,000 virtual ticks.** All four pairs (A vs B, C, D, E) with `d2ddet compare -ignore state` are identical for 67,343 to 67,406 records and **49 equal checkpoints, last equal checkpoint tick 12252** (V, `p7.out` and a re-run of the compare by hand). The checkpoints include the engine's own state hash (journal header `verbs=...;hash`, V), so the engine was in the same state wherever the bot's commands were equal. Re-run 1's two bot-side wall reads (`presets` age, `Desk.fresh` poll) are gone on main: the first point spend (`skillpt 2` tick 4200) and the stat spends (4351, 4427, ...) are at the same ticks in all five runs (V, `grep -P 'cmd (skillpt|stat)'` md5 equal in all five), and the `items` tooltip reads are at the same eleven ticks in all five (V: 0, 5, 1839, 4244, 4288, 4338, 7431, 8297, 8389, 9889, 12035).

What is still not identical (V): the run end. After the soak stop fires, each run issues `save` at a different tick (12300 to 12363: C 12300, B 12312, A 12318, E 12342, D 12363; V, grep of `save` in the five journals, corrected 2026-12-19 after the Opus review), see section 3. It is after the 12,000 ticks of the gate and after the last equal checkpoint, so it does not change the verdict, but "identical to the end of the journal" is not true yet.

Limits (V that it is one build, one seed, one host, one day): `-ignore state` as in the first T6 (the tick-15 `state` reply differs in every pair for non-bot-read fields, sr-p5-t6-divergence.md section c; without it all pairs differ at record 73); the engine hash being really present in each checkpoint is S (the header lists the verb, and the verb is optional: an `err` reply would silently drop it, `internal/d2dctl/journal.go:81`; the journal keeps only the digest, not the reply).

## 1. What ran (V)

- Bot: `go build ./cmd/d2bot` at the tip of `agent/srt6rerun2`, which is origin/main `afed18e40` plus the card commit; `lockstepalloc` and `lockstepclocks` are ancestors (`git merge-base --is-ancestor`). sha256 `7c16c3a55bd220bcc4df701c923574a73c1a83e9485d1317cc239615ee91dc6a`. No local edits (re-run 1 needed throwaway edits; this one is the shipped code).
- d2d: the same P5 build as re-run 1 (fork `5051ddd36`), sha256 `f9178f4806ec689f3a613ffc1f31466590623690d3938fb65254a2b0ca3f4162`, `--lockstep`, `SDL_VIDEODRIVER=dummy`. Comparer: the P5 `d2ddet`, sha256 `79a721fbfcae222f546f594a712ee132c9388e1c429f3b9123812df052ab8af2`.
- Run dir `det-p7` in the lab dir on the worker host: the private `pair.sh` copy of re-run 1 (each run its own `--addr` port, 8480 plus its letter) and:

```
D2D_AGENT=srt6rerun2 D2D_BIN=<p5-build>/apps/d2d/d2d PAR=3 SDL_VIDEODRIVER=dummy nice -n 19 ./pair.sh p7 d2bot.p7 23 12000 12m 5
for x in B C D E; do ./d2ddet compare p7-A.jnl p7-$x.jnl -ignore state; done
```

  `pair.sh` itself compares without `-ignore state`, so its own output shows the tick-15 `state` difference; the table below is the `-ignore state` compare. Seed 23, fresh Sorceress `Dety`, `--goals campaign`, journal checkpoint every 250 ticks, 12,000 virtual ticks (`D2DSOAK_HOURS`). Three runs at once (A, B, C then D, E), at most 3 d2d. The host was lightly loaded (load about 3.5 on 16 cores) and each run took well under a minute of wall time. No harness fault, no run discarded.
- Journals (sha256, first 16 hex; records): A `08e48010c6714927` 74,397; B `29ba52b746f0649f` 74,374; C `b593c407d7b6eb50` 74,328; D `ddeb6e7a0b146314` 74,571; E `2ed712634783f4db` 74,489.

| Pair | Result with `-ignore state` |
|---|---|
| A vs B | identical 67,385 records, 49 equal checkpoints (to tick 12252); then A `step 3` (tick 12315) vs B `save` (tick 12312) |
| A vs C | identical 67,343 records, 49 equal checkpoints; A `step 3` (12303) vs C `save` (12300) |
| A vs D | identical 67,406 records, 49 equal checkpoints; A `save` (12318) vs D `step 3` (12321) |
| A vs E | identical 49 equal checkpoints; ends at the run-end `save` too (E `save` is at 12342; D and E are NOT identical to each other there) |

d2ddet calls all four "COMMAND differs with identical state so far: BOT-SIDE". All of it is the end of the run.

## 2. If red: card text for the bot lane

Not needed for the gate (green). Optional follow-up card, only if the owner wants the journals identical to the very end (not needed for the T6 gate as written): see the end of section 3.

## 3. The run-end `save` divergence (ticks 12151 to 12172 in re-run 1, 12300 to 12363 here) (classified)

Classification: a race between two goroutines after the stop, bot-side, wall-timed, and it changes no command before the stop. It is not one of the earlier sources and not the engine.

- Mechanism (V, read in the code at this tip): `cmd/d2bot/d2dbackend.go:560` registers `be.Clock.StopAfter(h, ...)`; the stop fires on the stepping goroutine after the first lockstep sleep that passes t0+12,000 ticks (`internal/d2denv/env.go:387` to 397, so a function of ticks, B3 fix). Its function only logs `virtual run length reached` and calls `cancel()`. The bot's other goroutines keep running and keep stepping (`step 3` every 3 ticks) until the run's shutdown path, which on wall time reaches `sd.leave` (`d2dbackend.go:655` to 662) and sends `save` through `cy.LeaveGame`. So the tick at which `save` lands is how many 3-tick steps the main loop completes between the cancel and the leave, which depends on wall-time scheduling. In the five runs `save` is at tick 12318 (A), 12312 (B), 12300 (C), 12342 (E) and 12363 (D) (V, journals). D and E differ from each other there too (the earlier text that D and E were identical to each other to the end was wrong); the A-vs-D compare shows A `save` 12318 against D `step 3` 12321.
- Same tick in the journal for everything before: the commands up to tick 12300 and all 49 checkpoints are equal (V), so the difference is only the count of trailing steps; `save` ends the run, nothing after it affects play.
- Changes a command? Only the trailing `step`/read groups and the `save` position; no gameplay command (V by the equal checkpoints and equal spend/`items` ticks).
- Re-run 1's 12151 to 12172 is the same effect (S: same code path; t0 of the stop rule was earlier there).
- Fix, if wanted (text for a bot-lane card, not code): make the leave deterministic: call the `save` from the stop function itself on the stepping goroutine (before the next `step`), or have the stepper stop stepping once the stop rule fired so the trailing step count is fixed. Owns `internal/d2denv/env.go`, `cmd/d2bot/d2dbackend.go`. Acceptance: the five-run compare is `IDENTICAL` to the last record, not only to the last checkpoint.

## 4. The two unhit wall reads (classified, S: code read plus the journals)

- `tipMaxAge` (`internal/d2dsrc/tooltips.go:18`, test at `:48` with `time.Since`, stored `:63` with `time.Now`). Live: the d2d env turns tooltips on (`internal/d2denv/env.go:94`, `Tooltips: true`). **It can change a command**: when the carried-item set is unchanged but 30 wall seconds passed since the last fetch, `attachTips` sends one more `items` command (and takes the fresh tooltip lines). Under lockstep a loaded host reaches 30 wall seconds at a different tick, so one run would send that extra `items` at a different tick (V that the same eleven `items` commands, ticks above, were sent in all five runs; S that none was age-triggered: each run lasted about 30 s wall or less in total, U which of the eleven were key changes, not read per item). A slower host (or a run that holds the same item set for more than 30 wall seconds, which a normal-speed campaign run will) is exposed. This is a real remaining wall read. Fix text: take the age from `d2dsrc.Options.Now` (the env clock, `source.go`, already injected as `clk.Now`) instead of `time.Now`/`time.Since`; owns `internal/d2dsrc/tooltips.go`.
- `LinkIdle` (`internal/d2dworld/world.go:75` and `:292`, `time.Since(lastChange)`). **It cannot change a command in the shipped config**: the flag `--d2d-linkidle` defaults to 0 (`cmd/d2bot/d2dbackend.go:74`, "[dark-launch]"), and the check is `LinkIdle > 0`. A run that sets it would end the arrival link wait by wall time, so it would be nondeterministic; the T6 command does not set it (V: the pair command above). Keep it off in determinism runs, or add the virtual-clock variant when the dark launch is enabled. The same function uses `time.Now`/`time.Before(end)` for `LinkWait` (`world.go:283` to 285), also wall; it did not decide anything here (V: no divergence), but a link that takes near the wait limit would.

## Not done, limits (U)

- Not run: a second day, other seeds, other hosts, the `tipMaxAge` path forced (a run holding one item set over 30 wall seconds, for example at free-running speed or a throttled host), the tick-15 `state` field. Not verified in the live game (headless d2d only).
- Nothing was changed on the fork or any character; the P5 d2d build is unchanged.
