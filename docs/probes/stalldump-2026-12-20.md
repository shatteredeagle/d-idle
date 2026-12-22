# stalldump: goroutine dumps on the 1,216 s stall episodes (TASK-75244)

Read from the lab sidecar files of arms SXQD6110, SXO6110 and SXQN6110 (night 2026-12-18-L, seed 6110, row level.fresh-andariel-sorc-b, the Underground Passage refusal). Paths below are relative to the arm directory. Nothing here comes from a merged build claim; the arms are Unverified lab arms (all three ended VOID, rc 3, "campaign stalled"). Earlier arms A3009 and G3011 are summarised at the end (S: from the lab report, not re-read here). Tag V = read from the named file.

## Per episode

Each arm has two goroutine dumps (`pprof/stall-goroutine1-*`, `pprof/stall-goroutine2-*`) and two status reads (`pprof/stall-status-*`). The two dumps are 5 wall seconds apart in every arm (file names and mtimes), not 30 s. V.

| arm | dump 1 / dump 2 (EST) | first mode-no-exit hit | exit | hero | Runner goroutine |
|---|---|---|---|---|---|
| SXQD6110 | 02:07:02 / 02:07:07 | 02:07:00 (for=1211s) | stall exit 02:07:22 | alive, in town, life 143/143 | #81 |
| SXO6110 | 00:59:52 / 00:59:57 | 00:59:50 (for=1211s) | stall exit 01:00:15 | alive, in town, life 154/154 | #65 |
| SXQN6110 | 00:25:31 / 00:25:36 | 00:28:22 (for=1211s) | stall exit 00:29:13 | alive, clearing, life 149/149 | #85 |

Hero state (V): from the status files (`stall-status-*`, SXO, SXQN) and, for SXQD, from the `minute` lines of `level.*/out/*.bot.log.zst` at the dump times, because the SXQD status files are cut before the life field. No arm shows a dead hero. SXQN is different: its dumps were taken about 3 virtual-stalled minutes BEFORE the first mode-no-exit hit (hero still "Quest: fighting (Level up to 21)", kills 18935 frozen across both reads), so they sample the lead-in, not the 1,216 s state; the refusal text appears in its log only later.

## Acting goroutine, top 10 frames

Function and file:line copied from the dump (argument words dropped). V.

SXQD6110 dump 1 (`pprof/stall-goroutine1-020702.txt`, goroutine 81 [runnable]): inside JSON decoding of the quest board store, called from the route guard.
```
encoding/json/jsontext.(*decoderState).consumeValue   decode.go:857
encoding/json/jsontext.(*decoderState).consumeObject  decode.go:1048
encoding/json/jsontext.(*decoderState).consumeValue   decode.go:885
encoding/json/jsontext.(*decoderState).consumeArray   decode.go:1106
encoding/json/jsontext.(*decoderState).consumeValue   decode.go:887
encoding/json/jsontext.(*decoderState).consumeObject  decode.go:1048
encoding/json/jsontext.(*decoderState).consumeValue   decode.go:885
encoding/json/jsontext.(*decoderState).ReadValue      decode.go:731
encoding/json/jsontext.(*Decoder).ReadValue           decode.go:679
encoding/json/v2.makeMethodArshaler.func6             arshal_methods.go:342
```
then store.(*File).read file.go:189 <- Load file.go:145 <- questboard.(*Store).load plan.go:253 <- UpdateSM store_sm.go:155 <- Exec.SMRuns desk_reason.go:133 <- bot.parkedBossAreas questboard.go:227 <- guardedAreasNoFarm routeguard.go:370 <- guardedAreas routeguard.go:364 <- homeBandArea resource.go:255 <- starveStepEx resource.go:219 <- starveArea leveling.go:255 <- target0 goal.go:1177 <- target goal.go:1034 <- runGoal goal.go:144 <- runGoalArb shadow.go:74 <- step loop.go:173 <- Run loop.go:46.

SXQD6110 dump 2 (`pprof/stall-goroutine2-020707.txt`, goroutine 81 [IO wait]), SXQN6110 both dumps (goroutine 85 [IO wait]) and SXO6110 dump 1 (goroutine 65): the same top 10, a Step reply wait:
```
internal/poll.runtime_pollWait               runtime/netpoll.go:351
internal/poll.(*pollDesc).wait               fd_poll_runtime.go:84
internal/poll.(*pollDesc).waitRead           fd_poll_runtime.go:89
internal/poll.(*FD).Read                     fd_unix.go:170
net.(*netFD).Read                            fd_posix.go:68
net.(*conn).Read                             net.go:196
bufio.(*Reader).fill                         bufio.go:113
bufio.(*Reader).ReadSlice                    bufio.go:377
d2dctl.(*Client).readRaw                     client.go:392
d2dctl.(*Client).readReply                   client.go:360
```
then exchange1 client.go:334 <- exchange client.go:317 <- Do client.go:220 <- Step verbs.go:523 <- bot.waitIn fieldpause.go:29 <- handleRefused outcome.go:201 <- do loop.go:503 <- travel goal.go:1404 (SXQD, SXO) or boardSlice questboard.go:1177 <- boardRun :1013 <- boardStep :934 <- runGoal goal.go:124 (SXQN) <- runGoalArb shadow.go:74 <- step loop.go:173 <- Run loop.go:46.

SXO6110 dump 2 (`pprof/stall-goroutine2-005957.txt`, goroutine 65 [runnable]): inside the route computation of the guard.
```
internal/runtime/maps.typedmemmove            mbarrier.go:235
internal/runtime/maps.(*table).uncheckedPutSlot  table.go:404
internal/runtime/maps.(*table).grow           table.go:1314
internal/runtime/maps.(*table).rehash         table.go:1226
nav.(*Navigator).edges.func1                  route.go:191
nav.(*Navigator).edges                        route.go:205
nav.(*Navigator).Route                        route.go:265
bot.(*Runner).beyondClosedRoad                routeguard.go:427
bot.(*Runner).guardedAreasNoFarm              routeguard.go:386
bot.(*Runner).guardedAreas                    routeguard.go:364
```
then homeBandArea resource.go:255 <- starveArea leveling.go:255 <- target0 goal.go:1177 <- runGoal goal.go:144 <- Run.

Reading (V for the frames, interpretation S): not a hang. The Runner alternates between two parts of one loop: the refusal wait (`handleRefused outcome.go:201` -> `waitIn`, a Step wait) and the re-pick (`target0 goal.go:1177` -> `starveArea` -> `guardedAreas` -> route guard recompute, which reads the quest board store and runs `Navigator.Route` each pass). The log reason is the same in all three arms: `area not allowed now: Underground Passage Level 1 (10): route guard (no town portal for the underground_passage road)`, with `failsafe: skipped the stalled target area Pit Level 2 reason gate` (SXQN). That agrees with the card result for A3009 and G3011 and with the stallroot3 fix (a broke hero is not offered hero-gated rows behind the closed road).

## Counters (d2dtrace)

The bot log carries a `d2dtrace` line every 30 s (`out/*.bot.log.zst`); the sidecar did not take its own before/after read. Nearest lines either side of the dumps, V:

| arm | time | step n | dump verb n | virtual s |
|---|---|---|---|---|
| SXQD6110 | 02:06:38 | 1814001 | 7124684 | 203338 |
| SXQD6110 | 02:07:08 | 1831442 | 7131266 | 205414 |
| SXO6110 | 00:59:23 | 2021373 | 7927086 | 236107 |
| SXO6110 | 00:59:53 | 2034746 | 7931602 | 237991 |
| SXQN6110 | 00:25:08 | 1172751 | 3669864 | 151359 |
| SXQN6110 | 00:25:38 | 1177538 | 3673041 | 151933 |

Steps advance by 4,500 to 17,000 per 30 s in every pair, so the game keeps stepping. The `dump` verb is the d2d memory dump, not the goroutine dump.

## Criterion 1: what is missing

Not ticked. Present: two goroutine dumps per arm, a status read per dump, d2dtrace lines. Missing, exactly:
1. The dumps are 5 s apart, not 30 s (sidecar v2b takes dump 2 at +5 s on purpose, see the card result); the criterion text still says 30.
2. The status files are truncated at about 609 bytes (SXQD cuts before `life`; SXO and SXQN reach it), so "is the hero dead" is only partly from the status read.
3. The counters are the periodic 30 s d2dtrace lines, not a before/after pair taken by the sidecar at the dump.
4. SXQN's dumps precede the first mode-no-exit hit by about 3 minutes (they are not an over-1,216 s sample).
Criterion 2 stays ticked (top frames pasted, dump files under `<arm>/pprof/`).

## Earlier arms A3009 and G3011 (S, lab report of 2026-12-21)
Same acting stack as above (net.Conn.Read ... d2dctl readRaw client.go:392 -> Step verbs.go:523 -> d2dinput.Pacer.Sleep pacer.go:124 -> waitIn fieldpause.go:29 <- handleRefused outcome.go:200 <- do loop.go:502 <- travel goal.go:1404), same refusal reason. A3009: dump 2 fell into the shutdown sequence; G3011: no dump 2 and empty status reads; B3011 stalled with no mode-no-exit hit and has no dump. Sidecar v2b (dump on campaign-stall and on 30 virtual min without progress, dump 2 at +5 s) produced the SXQD, SXO and SXQN files above.
