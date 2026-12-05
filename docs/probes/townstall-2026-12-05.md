# The Neo 10 hour "Returning to town": cause (card stalls, TASK-2242)

> status: current. Tags: V verified (the log lines named), S source-read, U unverified. Log: the Neo bot log of 2026-12-04/05 copied to the lab (read-only).

## Cause (V): no stall; a process that ended

`d2why -detect` reported one `resupplying` stay of 36240 s with the activity `Returning to town`. The log says otherwise:

| Time (EST) | Line |
|---|---|
| 12-04 23:25:47.97 | `shutting down: finishing in town`, `Bot stopped` (the owner stopped the bot; Stop finishes in town: `loop.go` "stop: go to town") |
| 23:25:48.14 | `state idle -> resupplying "Returning to town"` (the stop path, `StopTimeoutSec`) |
| 23:25:50 to 23:25:53 | `final status stopped`, `stopping d2d (save and quit)`, `supervise: child ended, not restarting` |
| 12-05 09:29:43 | `d2bot start` (a new process: the owner started it again) |
| 09:32:53 | the next `state` line (`Returning to town` again, the next stop) |

The old detector closed a stay only at the next `state` line, so the stay ran from the stop at 23:25:48 across 10 hours of no process to the first state line of the next run. The same artifact made the other 'Returning to town' entries long. The bot did not sit in town; it was not running. The hypothesis "sleeping laptop" is not needed (V: the supervisor line says the child ended with code 0).

Fix (V, `go test -p 1 ./internal/tracedetect`): `final status`, `supervise: child ended` and `d2bot start` now end the open stay (fixture `internal/tracedetect/testdata/neo-stop.txt`, test `TestStayEndsWithTheProcess`, failed before the fix). Neo run after: resupplying 616 s (28 visits, longest 52 s) instead of 44314 s; the longest phase stay is 822 s of `clearing`.

## Watchdog anyway (S, ships ON)

A real town wedge exists in the history (NOWALL: 60 and 167 minutes in town printing one line) and the campaign ladder acts only after `bot.stallWarnMin` (30 min). `internal/bot/townstall.go` adds an earlier, cheaper rung per `bot.townStallMin` (10 virtual min, 0 = off): in town with an active goal and no campaign progress, rung 1 logs one `town stall:` line (state, step, trip stage, gold, area, last progress), drops the trip and the trip cooldown so the chores are planned again; rung 2 one window later forgets the per-game memory. Any progress, leaving town, a stop or a pause resets it. Test: `TestTownStallRungs` and `TestTownStallResets` (fake clock, Paladin and Sorceress). Not exercised live (U): no lab row reproduces a town wedge.
