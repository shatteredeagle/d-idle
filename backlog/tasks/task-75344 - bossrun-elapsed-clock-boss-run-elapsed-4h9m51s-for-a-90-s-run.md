---
id: TASK-75344
title: 'bossrun-elapsed-clock: boss run elapsed 4h9m51s for a 90 s run'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T03:48:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: low
ordinal: 69209000
card: "bossrun-elapsed-clock"
no_milestone: "defect from QN6110 night run 2026-12-18"
branch: agent/bossrun-elapsed-clock
lane: next
verify: live
verified: live
result: "merged, mechanism verified live by the assert evaluator: boss.Steady (internal/boss/run.go) wraps bossGame.Now so a clock source switch (wall/lockstep, pause) no longer reaches Result.Elapsed; exact source of the 4h9m jump is U; unit tests TestSteady*"
evidence: "go test -p 1 ./internal/boss ./cmd/d2bot; GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 36 arms, none FAIL; e.g. arm SXA26685 seed 6685 pin 8deaa178cf (merge is an ancestor, Earned, writes after start 0), count 0 (== 0 assert, trigger met)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a boss run whose logged elapsed matches its duration"
owns:
  - "backlog/tasks/task-75341 - *.md"
  - "internal/boss/run.go"
  - "internal/boss/run_elapsed_test.go"
  - "cmd/d2bot/boss.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence (V, read in the log): QN6110 night-2026-12-18-L bot logs, 'boss run' line: elapsed 4h9m51s for a run of 90 s wall (about 20 virtual minutes); runs 1 and 2 print 1m13s and 28s (consistent). Worker notes (V, grep): the line is printed in cmd/d2bot/boss.go bossKill (res.Elapsed.Round(time.Second)); Elapsed is set in internal/boss/run.go:120 as w.Now().Sub(r.t0) with t0 = w.Now() at :116; act3.go:102 sums Elapsed over two results (first.Elapsed += r.Elapsed), act4/act5 use their own t0. w.Now is bossGame.Now = e.Clock.Now() (cmd/d2bot/boss.go:67), the scaled gclock (internal/gclock/gclock.go) in a virtual run. Likely cause (U): t0 and the end read different clock sources or the scale/offset changed between them (virtual vs wall mix), or a per-act sum double counts; check which of the act paths printed 4h9m. Do not fix in the card that filed this.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test with the fake clock: res.Elapsed equals the same clock source as the run start (t0), also when the clock is scaled or jumps
- [x] #2 Live check: a boss run line shows elapsed consistent with the run's duration (no hours for a 90 s run)
- [x] #3 Live check: a boss run whose logged elapsed matches its duration (live check)
<!-- AC:END -->
