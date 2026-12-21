---
id: TASK-75074
title: >-
  lockstepalloc: drive the point auto-allocator from the lockstep pacer, not a
  wall-clock ticker
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:22:00Z'
updated_date: '2026-12-18T17:36:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69023000
card: "lockstepalloc"
branch: agent/lockstepalloc
lane: next
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): under lockstep the point allocator runs from Pacer.Watch: sr-p5-t6-rerun.md (V) shows the first point spend and every stat spend at the same tick in all five same-seed runs, and sr-p5-t6-rerun2.md is GREEN (five runs identical to 12,000 ticks, 49 equal checkpoints). Headless d2d runs, no game window. Original result: merged, not verified live. Under lockstep the point allocator is driven by Pacer.Watch (3 s of virtual time), the wall ticker stays for live play and the original game; Pacer.Watch now holds a list of watchers (the guard and the allocator no longer replace each other). Earned-run check still to do (lab lane): two lockstep runs, same seed, first point spend (cmd skillpt) at the same virtual tick; other wall-clock tickers may show on the T6 re-run."
evidence: "go test -p 1 ./internal/d2dinput ./cmd/d2bot (TestPacerWatchManyWatchers, TestAutoAllocLockstepSameTickTwoBuilds Sorceress+Paladin, TestAutoAllocWallClockKeepsTheTicker); cleanup 2026-12-20: docs/probes/sr-p5-t6-rerun.md, sr-p5-t6-rerun2.md; merge cdaaf9317c (agent/lockstepalloc)"
owns:
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/pointswire.go"
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
  - "cmd/d2bot/autoalloc_lockstep_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/sr-p5-t6-divergence.md (card srt6, branch agent/srt6): the T6 same-seed divergence is bot-side nondeterminism (V): the first differing command is the first point spend 'cmd skillpt 2', sent by a wall-clock goroutine: cmd/d2bot/pointswire.go:192 starts runAutoAlloc (autoallocwire.go:258), a 3 s time.NewTicker calling AutoAllocOnce (internal/points/autoalloc.go:369); it lands at a different virtual tick each run (4516, 8568, 4633, 4486, 5341); the 'debug level' refetch is a symptom (an extra Source.Read, d2dworld/world.go:225). Fix: under lockstep drive the allocator from Pacer.Watch (internal/d2dinput/pacer.go:151) instead of a time.Ticker; Watch keeps only one watcher today, so it becomes a list; real wall-clock mode (live/original game) unchanged. Other wall-clock tickers may show up after this: the re-run is the test. Two-build test (Sorceress, Paladin). Decisions unchanged (same point spend). Result: merged, not verified live; the proof is T6 re-run (5 same-seed runs equal), owner: ScenarioRunner P5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 allocator runs on the lockstep pacer in lockstep, ticker otherwise, Watch holds several watchers, two-build test
<!-- AC:END -->
