# sr-p5 T6 re-run after lockstepalloc

> status: current, 2026-12-18 (card srt6rerun, TASK-75083). Parent records: [sr-p5-proof.md](sr-p5-proof.md) (T6 section, red), [sr-p5-t6-divergence.md](sr-p5-t6-divergence.md) (cause 1: the wall-clock allocator ticker). Headless d2d runs only, no game window, no character of anyone else touched. The fork was not changed: nothing here cites a fork commit beyond the P5 build `5051ddd36` (on the fork's private remote, branch `scenario-runner`).

## Verdict

**T6 on the bot as it is on main is still RED, but the first cause is fixed and the next two are named.** Cause 1 (allocator ticker) is gone: V, the first point spend and every stat spend are at the same tick in all five runs. The first divergence moved from tick 4486 to 4516 (before) to **tick 4200** (and tick 5 in one pair), and it is again bot-side: two more wall-clock reads in the bot. With those two removed in a throwaway local build (not committed, not on main), the five runs are equal at all 48 checkpoints to tick 12000, engine state hash included (V). That throwaway result is evidence for the card that fixes them, not a pass of the gate on main.

## What ran (V)

- Bot: `go build ./cmd/d2bot` at the tip of this branch, which contains origin/main at `2d33a4ecd` and `lockstepalloc` (`c8140112f`). sha256 `d1e60bef8b27e93e0a963ed0c48a6c183aa2723054f10e1116d63b8920a24af1`.
- d2d: the P5 build (fork `5051ddd36`), sha256 `f9178f4806ec689f3a613ffc1f31466590623690d3938fb65254a2b0ca3f4162`, headless, `--lockstep`, `SDL_VIDEODRIVER=dummy`. The comparer is the P5 `d2ddet` (sha256 `79a721fbfcae222f546f594a712ee132c9388e1c429f3b9123812df052ab8af2`), as in the first T6.
- Command (in the det run dir, a private copy of `tools/d2ddet/pair.sh`; the only change is that each run gets its own `--addr` port, 8480 plus its letter, because the original fixed port 8479 makes parallel runs fail with "address already in use"; the first attempt with the fixed port and `PAR=3` lost three of five runs, which were discarded and run again):

```
D2D_AGENT=sr-t6rerun D2D_BIN=<p5-build>/apps/d2d/d2d PAR=3 SDL_VIDEODRIVER=dummy ./pair.sh p6 d2bot.p6 23 12000 12m 5
./d2ddet compare p6-A.jnl p6-X.jnl -ignore state      # X = B, C, D, E
```

Same scenario as the first T6: `--backend d2d --managed --d2d-class 4 --char Dety --seed 23 --goals campaign`, fresh Sorceress in a run-private data dir, journal checkpoint every 250 ticks, 12,000 virtual ticks. Three runs at a time (A, B, C, then D, E), each about 90 s of wall time; the worker host had 8 of the 12 pool slots busy with other work. `-ignore state` is kept as in the first T6 (the `state` reply differs at tick 15 in every pair for the audio and wall-time tail fields, not read by the bot: sr-p5-t6-divergence.md section c; with it off all pairs differ at record 73 as before). It hides only `state` replies; it does not hide the commands that diverge below.

## Run 1: bot from main (RED)

Journal sha256 (first 16 hex): A `f0fefcb50608e9a7`, B `dcd18300db26eaa0`, C `4bfec943a1cd36d0`, D `df0507b9512cd0ca`, E `0425293289f19340`; 78,544 to 79,000 records, 48 checkpoints each, last tick 12046 to 12160.

| Pair | Result with `-ignore state` |
|---|---|
| A vs B, C, E | identical for 24,426 to 24,435 records, 16 equal checkpoints (to tick 4001); first divergence tick 4200 |
| A vs D | diverges at record 62, tick 5 (0 equal checkpoints) |

All four: "COMMAND differs with identical state so far: BOT-SIDE". Not the allocator (V): `grep -P '\tcmd (skillpt|stat)'` gives `skillpt 2` at tick 4200 and `stat` at 4351, 4426, 4501, 4576, 4651 in all five runs, in the same order (the first T6 had a different tick in every run). The first differing command is `debug presets` from `d2dsrc.(*Source).presets:458` (V, journal line 26990 of A and B): runs B, C, E send it at tick 4200 before `debug missiles`, run A does not; run D sends one at tick 5 that A does not. The `debug presets` ticks of the five runs are equal up to tick 3870 and then differ only by this extra read.

Which code (V, read at this tip): `Source.presets` (`internal/d2dsrc/items.go:450` to 462) caches the preset list and reads it again when the player moved or `presetMaxAge` (2 s, `items.go:329`) has passed, tested with `s.now().Sub(s.pset.at)` and `now` defaulting to `time.Now` (`internal/d2dsrc/source.go:92`). That is wall time: under lockstep the cache expires at whatever tick the host reached 2 wall seconds, so a loaded host (run D, slow start) reads it at tick 5. This is wall-clock source 2 (source 1 was the allocator ticker).

## Run 2: throwaway local build, source 2 removed, engine hash added (RED, next cause)

A local build (not committed, not on main; sha256 `8cd088f15973aaef12d1632e495f221b3e67098999435ed14d6ad5fe4bedc814`) with two edits: the wall-age test dropped from `presets` (the cache is then keyed on position only), and `"hash"` appended to `d2dctl.CheckpointVerbs` (`internal/d2dctl/journal.go:76`) so every journal checkpoint also covers the engine's own state hash (the `hash` verb of the P5 d2d, `apps/d2d/scenario_devctl.cpp`: `tick`, fnv, sha256, rounded; V that the journal header then reads `verbs=...;hash`). Same command, tag `p6h`. Journal sha256 (16 hex): A `5b00c7a6b38aedb1`, B `590b82f64e6dbaf7`, C `30d83d8fed3d8457`, D `7d017b82dba2a5d7`, E `30e50bd663c26780`.

Result: B vs A diverges at record 27,886 with 18 equal checkpoints (to tick 4501), first difference tick 4576; C, D, E vs A: 17 equal checkpoints (to tick 4251), first difference tick 4426. All with the engine hash equal at every earlier checkpoint (V), so the engine was in the same state when the bot's order changed: BOT-SIDE. The spend step at those ticks (`cmd stat`, tick 4426 and 4576) is followed in the journal by 40 to 43 repeated read groups (`state`, `debug players`, `dump ...`) in one tick: A 42 `state` reads at tick 4426, B 42, C, D, E 43 (V, `awk` on the journal). The count is the poll loop of `Desk.fresh` (`internal/points/desk.go:257` to 300): it re-reads the player every 150 wall ms (`time.After`) until the point shows or `readBackWindow` (6 wall seconds, `desk.go:257`) passes; 6 s / 150 ms is about 40, which fits. Under lockstep the stat is applied at the engine's next step and the allocator runs on the stepping goroutine (lockstepalloc), so the condition cannot become true while it polls: it always runs to the 6 s deadline, and the number of polls depends on wall speed. S for "applied at the next step" (the function's own comment); V that the poll count differs between runs and is about 40 (the journal). This is wall-clock source 3, and it also costs 6 wall seconds per spent point under lockstep.

## Run 3: throwaway local build, sources 2 and 3 removed (all 48 checkpoints equal)

Third local build (not committed; sha256 `7ffbccfaad6fc381a83f7bd2aaa3d88c8b20101ab6838605cafaee41ab2ab025`): run 2 plus `Desk.fresh` reading once and returning (no wall sleep and no wall deadline). Tag `p6i`. Journal sha256 (16 hex): A `9ae5b29b58bb1704`, B `dc38c693bcafeca6`, C `277f8e8be1e04dbf`, D `d906bc581c49a7da`, E `23dd6db6e9ebdb90`; 76,550 to 76,640 records, 48 checkpoints each.

| Pair | Result with `-ignore state` |
|---|---|
| A vs E | IDENTICAL: 69,424 records, 48 checkpoints, last checkpoint tick 12000 (the whole journal, to tick 12169) |
| A vs B, C, D | identical for 69,349 to 69,420 records, **48 equal checkpoints, last equal checkpoint tick 12000**; the first difference is at tick 12151 to 12172: one run issues `save` where the other issues `step 3` |

V that, with these edits, every journal checkpoint to tick 12,000 (command digests, state dump, monsters, ground and the engine hash) is equal in all five runs, and the command streams are equal to tick 12,000 and beyond. The remaining difference is at the end of the run, after the 12,000 ticks of the gate: one run stops (`save`) a few ticks before or after another (ticks 12151 to 12172; A and E stop together at 12169). The stop is the bot's run-end (`--run-for` or the `D2DSOAK_HOURS` wall cap, set by `pair.sh` to 12000/90000 h); which wall-clock check ends it is U (not traced). It is a fourth wall-clock read, outside the 12,000 ticks.

## What this means for T6

- The gate "five same-seed full-bot runs identical to 12,000 ticks" is **not met on main** (red at tick 4200). The engine half is not shown red: the engine hash was equal at every checkpoint before every divergence in runs 2 and 3 (V), and the first differing command was always a command the bot chose.
- With the two small bot edits of run 3 the gate is met on journal digests and engine hash (V, one host, one build, one seed, one day; `-ignore state`). Those two edits are not on main; they are the fix list for a bot-lane card (below).
- Other wall-clock candidates not hit in 12,000 ticks (U, grep only): `tipMaxAge` 30 s in `internal/d2dsrc/tooltips.go:18` and `:48` (`time.Since`), `LinkIdle` in `internal/d2dworld/world.go:292`. They did not fire here (the runs have no tooltip refetch by age and the link did not idle), but a longer run could.

## Proposed card for the bot lane (text only)

Owns `internal/d2dsrc/items.go`, `internal/points/desk.go` and its wiring (`cmd/d2bot/pointswire.go`). (1) `Source.presets`: under lockstep take the age from the virtual clock (ticks), not `time.Now`; wall mode keeps 2 s. (2) `Desk.fresh`: under lockstep read back once per step (use the pacer's sleep, a fixed number of ticks, instead of `time.After` and the wall deadline), or accept the first read and verify at the next tick; this also removes a 6 s wall stall per spent point. (3) Add `hash` to `d2dctl.CheckpointVerbs` only when the backend is the lab d2d (the verb is the P5 build's; a stock d2d answers `err`; the checkpoint treats a command error as failed, so gate it, U what the journal does on `err`). (4) Find the run-end `save` trigger. Re-run T6 after each.

## Not done, and limits (U)

- The engine state hash in the journal needed no fork change: the P5 d2d already has the `hash` verb; the missing piece is bot-side (item 3). So no fork commit was made and nothing was pushed to the fork's remote.
- Not run: a second day, other seeds, other hosts. Run 1 is the only run of the unmodified bot; runs 2 and 3 used local builds with edits that are not in this repo. The edits are three: one condition in `presets`, one list entry in `CheckpointVerbs`, and one loop body in `Desk.fresh`; the proposal above is the full text.
- Host load: 8 of 12 slots held by others during the runs; three of mine at a time. The first attempt (fixed port) was a harness fault and is not counted.
- The tick-15 `state` difference is still hidden by `-ignore state`; its field is not named (raw `state` text not kept in the journal).
