# The wall-dependent tokens of the d2d `state` reply

> status: current, 2026-12-19 (card statemask, TASK-75110, with journalloud TASK-75111 on the same branch). Answers finding F2 of [fable-review-scenariorunner-2026-12-19.md](fable-review-scenariorunner-2026-12-19.md): the `state` digest differed on 6,976 of 6,986 reads in det-p7 and `-ignore state` hid the whole verb. Headless d2d on the worker host, nothing else touched.

## Result

Besides the two tokens that were already masked (`cam=`, `clock=`), exactly two tokens of the `state` reply differ between same-seed runs, and both are audio state (V):

| Token | What it is | Differs | Read by the bot |
|---|---|---|---|
| `sfx=` | the sound-effect queue, `id:pan:vol/vol,...` | 1,932 of 1,955 compared reads, first pair (ids 2721 vs 2722 in the same slot at the same tick) | no (V, grep of `internal/` and `cmd/`: no read) |
| `music_old=` | previous music track during a cross-fade (4673 in one run, 0 in its twin, same tick) | 73 and 53 reads, second set | no (same grep) |

Cause (S, `docs/d2d-fork.md` line "Audio and music run on real time"): d2d audio runs on wall time even headless, so which sound is queued at a tick depends on wall time. Neither token is game state. No finding in the sense of AC 4: nothing the bot reads differs. `music=`, `save=`, `hotkeys=` and every other token were equal at every tick in the compared files (V, token-wise diff); `music=` is not masked because it never differed.

## How (V)

- Build of this branch, d2d = the P5 build (sha256 `f9178f48...`, fork `5051ddd36`), `--lockstep`, seed 23, fresh Sorceress, `D2DCTL_JOURNAL_RAW=state` (the switch writes `<journal>.raw`), two runs at once, nice 19, started through `pair.sh` (private copy with a `PORTBASE` variable; the shipped copy fixes the port by run letter). Run `s1` (3,000 ticks): the only token that differed (outside `cam=`, `clock=`) was `sfx=`. Run `s3` (6,500 ticks, four runs): after masking `sfx=` the compare diverged at tick 2320 to 2464 in `state`; the raw files of A against B and A against C differed only in `music_old=`.
- Mask: `ReplyHash` replaces `sfx=<value>` and `music_old=<value>` by the bare key, on lines that start with `screen=` only; `internal/d2dctl/journal.go`, tests `TestReplyHashMasksStateSfx` (two recorded lines of tick 64, plus a `music=` change and a non-state verb that must still count).

## Five-run compare without `-ignore` (V)

Run `s5`: `pair.sh s5 d2bot.sj3 23 12000 12m 5` with `PAR=2`, `PORTBASE=8590` (a first attempt, `s4`, lost runs C and D to a bind clash on an API port held by another process; discarded, harness fault, not a game result). Bot sha256 `ce7413d6...`. `d2ddet compare` without `-ignore`, all four pairs (A vs B, C, D, E): identical for 73,676 records and 48 equal checkpoints, last equal checkpoint tick 12002, every `state` record equal. They diverge only at the run-end `save` (A `save` at 12138, the others `step 3` at 12141), the known run-end effect of [sr-p5-t6-rerun2.md](sr-p5-t6-rerun2.md) section 3 (card runendsave), after the 12,000-tick gate.

So `-ignore state` can be dropped from the gate commands. Not done: other seeds, a longer run (a third token could appear only in a longer game; if so the same method applies: two raw files, token-wise diff), the engine side of the audio queue.

## journalloud (same branch)

`internal/d2dctl/journal.go` no longer drops silently (log line on stderr plus a record in the file): an `err` reply to `hash` writes a `# hash absent at tick N` comment and a fixed `hash=absent` token into the checkpoint hash; a checkpoint with no connection writes `C <tick> skipped:no connection` (V by code read only; the fake cannot reach that state); a failed checkpoint read logs; a `step` reply without a tick writes a `# tick unparsed` comment; the first journal write error is logged once and returned by `CloseJournal` (V: test against `/dev/full`). `internal/d2denv/env.go` is untouched, so its `_ = CloseJournal()` still discards the return value; the loud line is the log. Effect to know: a journal taken on a stock d2d (no `hash` verb) now hashes differently from an older journal of the same run, so compare journals of one build only.
