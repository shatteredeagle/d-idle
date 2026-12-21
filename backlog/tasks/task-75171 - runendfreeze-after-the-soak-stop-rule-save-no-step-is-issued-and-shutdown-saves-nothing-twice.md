---
id: TASK-75171
title: >-
  runendfreeze: after the soak stop-rule save no step is issued and shutdown
  saves nothing twice
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T02:37:00Z'
updated_date: '2026-12-20T04:31:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69090000
card: "runendfreeze"
branch: agent/runendfreeze
lane: next
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): run-end freeze: sr-p5-t6-stretch5.md (V) says all six runs end with quit at the same tick 7263 and the one-core pair E vs F is identical to the end (383,767 records); the remaining RED in that doc is the run-end shutdown order, not a step after the stop rule. Original result: merged, not verified live: LateClock.Freeze (set by the soak stop fn before its save) makes Sleep, Pause and Poll send no step and wait 50 ms wall or ctx; Proc.SaveNow marks the save and SaveExit skips its own once (quit still sent); wall mode unchanged; pacer.go not needed. AC 4 (lab pair compare) open."
evidence: "go vet and go test -count=1 -p 1 ./internal/d2denv ./internal/d2dinput ./cmd/d2bot green; TestFreezeIssuesNoStepAndSpinsNowhere, TestSaveExitSkipsTheSaveTheStopRuleSent; cleanup 2026-12-20: docs/probes/sr-p5-t6-stretch5.md; merge fdbf9095dc (agent/runendfreeze)"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/d2denv/env.go"
  - "internal/d2denv/env_test.go"
  - "internal/d2denv/proc.go"
  - "internal/d2denv/proc_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot analysis (V, code read): the stop fn (cmd/d2bot/d2dbackend.go:560) sends SaveNow then cancel(); other goroutines keep calling Pacer.Sleep, each a step 3, until shutdown; the shutdown path (Cycler.ExitGame then SaveExit) sends a SECOND save wall-timed; journals differ in how many step 3 land before it (7619 vs 7622, docs/probes/sr-p5-t6-stretch3.md). Design: (1) LateClock gets a frozen flag set by the stop fn right after SaveNow; (2) Pacer.Sleep, Pause and Poll once frozen issue no step, advance no virtual time and wait on ctx.Done or a short wall sleep (no reads sent); (3) Proc remembers the stop-rule save and SaveExit skips its own save (quit still goes out); fallback: keep the second save, tick-exact because nothing steps between. Lane-bot prefers LateClock-only (pacer.go in owns only if needed). Size S, Sonnet worker.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fake Stepper test: after the stop fn fired, N Sleep or Poll calls issue zero Step calls and burn no virtual time, and return on ctx cancel without spinning (wall sleep counted by a fake)
- [x] #2 test: the stop fn then shutdown sends save once (or save at the same tick if the fallback is used) then quit, with no step between
- [x] #3 nothing class-specific; wall mode unchanged
- [ ] #4 lab: PAR=1 PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2 and the five-run pair compare IDENTICAL to the last record including save; the result says merged, not verified live until then
<!-- AC:END -->
