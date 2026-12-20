# Backlog cleanup, shard verify9, 2026-12-20

> status: current, 2026-12-20 (card bcleanverify9, TASK-75229). Running table of the shard file ~/.cache/tick/backlog-shards/verify9.txt (91 Verify cards). Evidence tags: V verified (log, doc or merge read), S secondary, U unverified. Earned-run evidence is read from the lab night run dirs (night-2026-12-18-L, 90 bot logs, `writes after start: 0` in every cheats ledger).

| TASK | old | new | verified | lane | reason and evidence | open question |
|---|---|---|---|---|---|---|
| TASK-75041 | Verify | Done | live |  | research doc is on main and its numbers come from 12 earned lab runs (zero writes after start); nothing further to check live. |  |
| TASK-75047 | Verify | Done | offline |  | review report only; the report is on main and its proposed cards were filed as text, no behaviour to check live. |  |
| TASK-75048 | Verify | Done | offline |  | review report only; on main, no behaviour to check live. |  |
| TASK-75049 | Verify | Done | offline |  | review report only; on main, no behaviour to check live (its findings became cards such as leavetime 75096, guardone 75087). |  |
| TASK-75050 | Verify | Done | offline |  | review report only; on main (its findings became corpsebook 75063, guardexitloop 75064, deathholdfarm 75067). |  |
| TASK-75051 | Verify | Done | offline |  | review report only; on main (its findings became andyzst 75062, stallwin 75061, slotclean 75078). |  |
| TASK-75056 | Verify | Done | offline |  | offline log replay analysis; doc and tool are on main, the analysis is the deliverable. |  |
| TASK-75070 | Verify | Done | offline |  | analysis doc only; on main, the bug it found is its own card. |  |
| TASK-75072 | Verify | Done | offline |  | analysis of the T6 divergence; the cause it named (wall-clock allocator) was fixed by lockstepalloc 75074 and confirmed by sr-p5-t6-rerun.md and sr-p5-t6-rerun2.md (GREEN). |  |
| TASK-75082 | Verify | Done | offline |  | docs-only verdicts; its follow-up (drop the armor rows) is card sorcarmordrop 75097, merged. |  |
| TASK-75084 | Verify | Done | offline |  | reconciliation doc only; the open rows it lists live on their own cards. |  |
| TASK-75101 | Verify | Done | offline |  | read-only analysis doc on main; recommendation handled by retrycaplab 75149 and bosstry 75158. |  |
| TASK-75118 | Verify | Done | offline |  | docs-only change (comparer flags, exit 3); nothing to run. |  |
| TASK-75122 | Verify | Done | offline |  | grep sweep doc on main; nothing to run. |  |
| TASK-75141 | Verify | Done | offline |  | plan and card-text docs on main, both ACs ticked; nothing to run. |  |
| TASK-75145 | Verify | Done | offline |  | research doc on main; the spike it proposed ran as drvspike 75154. |  |
| TASK-75147 | Verify | Done | offline |  | classification doc and pilot (6 cain rows GREEN on path 1) are the deliverable; lab evidence, not earned, as the result already says. |  |
| TASK-75170 | Verify | Done | offline |  | read-only measurement doc on main. |  |
| TASK-75175 | Verify | Done | offline |  | review doc on main; docs only. |  |
| TASK-75176 | Verify | Done | offline |  | draft text only (nothing posted); leakcheck and preflight clean at merge. |  |
| TASK-75183 | Verify | Done | offline |  | read-only audit docs on main; nothing to run. |  |
| TASK-75035 | Verify | Done | offline |  | allocation cut in the d2dsrc dump decode; the proof is the equality test against encoding/json on every recorded dump plus the benchmark (1027 to 289 allocs/op); no play change, nothing to check live. Items 2 and 3 were delivered by d2botgc2 75037 and d2botgc3 75044. |  |
| TASK-75037 | Verify | Done | offline |  | per-snapshot friendly lookup; equality tests (TestFriendlyInMatchesPerCall, TestFriendCatMemoMatchesFresh) and the benchmark are the proof; same decisions, no play change. |  |
| TASK-75044 | Verify | Done | offline |  | remaining friendly callers switched to the per-snapshot lookup; TestFriendlyFnMatchesIsFriendly (Sorceress, Paladin) proves equal answers; benchmark 160133 ns to 3211 ns per 60 monsters; no play change. |  |
| TASK-75071 | Verify | Done | offline |  | allocation cut in the control-socket line reader and parsers; TestParseMonsterEqualsOld and TestFightReplyLines are the proof. The result said it needed agent/readlean: its BenchmarkReadFight and TestReadLeanEqualsOld are now on main (internal/d2dsrc/readlean_bench_test.go). No play change. |  |
| TASK-75054 | Verify | Done | offline |  | choresDue and makeRoomDue judge the sell count once per snapshot; TestChoresDueJudgesSellsOncePerSnapshot fails before and passes after, plans unchanged for Sorceress and Paladin; no play change. |  |
| TASK-75039 | Verify | Done | offline |  | tests-only change (fake clock or load guard for wall-clock test ceilings); no play path touched; -count=20 and loaded -count=5 runs recorded at merge. |  |
| TASK-75046 | Verify | Done | offline |  | config-only change to five dark-launch review_by dates; the hygiene check validates them, nothing to run live. |  |
| TASK-75073 | Verify | Done | offline |  | config-only: Sorceress spare seeds 6180-6189 are registered; arms on those seeds (RN6180 to RN6185, GA6186 to GA6189) ran in night-2026-12-18-L, so the runner accepted them. |  |
| TASK-75098 | Verify | Done | offline |  | config-only: Sorceress spare seeds 6190-6209 are registered; arms on seeds 6190 to 6198 (GA6190, GA6191, RG3-6196 to RG3-6198) ran in night-2026-12-18-L. |  |
| TASK-75080 | Verify | Done | offline |  | config pin of release/gates.json config_hash; a pin has no live behaviour. Later bumps and the new hygiene check cfgpincheck 75086 keep it true. |  |
| TASK-75081 | Verify | Done | offline |  | default pin bump in the night scripts; no live behaviour. The pin is now guarded by the hygiene check (cfgpincheck 75086). |  |
| TASK-75086 | Verify | Done | offline |  | hygiene check tools/ci/cfgpin_check.sh is wired into tools/ci/check.sh --hygiene-only (3 references); test_cfgpin_check.sh covers six cases; runs on every preflight. |  |
| TASK-75095 | Verify | Done | offline |  | test-data fix; the result said it was not run together with slecongate18 (75091): checked now on origin/main, which contains both: go test -count=1 -run TestActGateReasonsMatchTheBossLine ./internal/watch ok (2026-12-20, V). |  |
| TASK-75097 | Verify | Done | offline |  | profiles.json rows removed for armors the Sorceress build never buys; TestSorceressProfilesNameOnlyBoughtSkills guards it; the default hero is unchanged (Frozen Armor stays first), so no live check applies. |  |
| TASK-75120 | Verify | Done | offline |  | golden wire text for the lockstep family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. |  |
| TASK-75123 | Verify | Done | offline |  | golden wire text for the state, debug and combat reads family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. |  |
| TASK-75124 | Verify | Done | offline |  | golden wire text for the input, command, item and session verbs family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. |  |
| TASK-75125 | Verify | Done | offline |  | golden wire text for the vault, gold, direct equip, respec and cube make family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. |  |
| TASK-75178 | Verify | Done | offline |  | comment-only change (wall-time wording in linkguard.go); the result already says a live check is N/A. |  |
| TASK-75091 | Verify | Done | offline |  | owner decision 2026-12-18 (TASK-75092) is data and is on main: internal/plandata/actgates.json has level 1 (none) for Paladin and Sorceress Andariel, kitLevel 18 kept; the old lane_note question (keep 18 or drop) is answered. Offline tests green at merge. Later play arms (RK6172C etc.) ran with it. |  |
| TASK-75036 | Verify | Done | offline |  | analysis-only card (no behaviour change); its recommendation was taken up by guardone 75087 (castGuardMode knob, merged) and arms GA/GB/GC 6186-6191 ran on it. |  |
| TASK-75038 | Verify | Done | offline |  | four preset knobs (bot.presetGear, presetRepair, presetGivers, presetFarmReset) with defaults that reproduce today; unit tests per preset (TestRunPreset*) are the proof; no play change at default. |  |
| TASK-75040 | Verify | Done | offline |  | effcfg shows the real gear layer for presetGear 0/1/2 and the presets reach the gear and repair wiring; TestGearLayerFollowsPreset (two classes) and the before/after JSON identity are the proof; tooling, no play change at default. |  |
| TASK-75043 | Verify | Done | live |  | knob bot.gcPercent applied before the heap guard; confirmed in earned runs: gcfacts lines in the night-2026-12-18-L bot logs show the applied gcPercent (card gcfacts 75058, default 200 by gcdefault 75079). |  |
| TASK-75053 | Verify | Done | live |  | pace line carries cpu_s and cpu_s_per_game_hour: 8543 pace lines across 73 earned arm logs of night-2026-12-18-L (e.g. cpu_s_per_game_hour 90.6 in GA6186). |  |
| TASK-75058 | Verify | Done | live |  | gcfacts minute line (gcCycles, allocMB, heapAllocMB, buckHashSysKB, gcPauseMs, gcPercent, windowSec) present in 73 earned arm logs of night-2026-12-18-L (e.g. GA6186 gcCycles 81 then 135, gcPercent 200 applied). |  |
| TASK-75079 | Verify | Done | live |  | default gcPercent 200 ships ON: arms that set no gc knob (e.g. GA6186, knobs only castGuardMode) log gcPercent 200 in gcfacts; the motivating perf pair MC (100) vs MD (200) is in the cache (card cites 69.1 vs 86.4 cpu_s per game hour, S: read from the card). |  |
| TASK-75069 | Verify | Done | live |  | nested clear refusal bound: before the fix (pin d6f6c69da, arm GR2) the nested-fight-refused line came 435 times with gaps under 50 ms (min 0.5 ms); after it (arms GA6186 and GC6186) the minimum gap between refusals is 2.0 s and 2.2 s, no burst (V, scanned bot.log.zst). |  |
