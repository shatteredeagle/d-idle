---
id: TASK-75058
title: 'gcfacts: one line a minute with GC cycles, bytes allocated, bucket table size'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:57:00Z'
updated_date: '2026-12-18T17:36:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69014000
card: "gcfacts"
branch: agent/gcfacts
lane: now
verified: live
owns:
  - "cmd/d2bot/heapguard.go"
  - "cmd/d2bot/gcfacts_test.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/d2dbackend.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): gcfacts minute line (gcCycles, allocMB, heapAllocMB, buckHashSysKB, gcPauseMs, gcPercent, windowSec) present in 73 earned arm logs of night-2026-12-18-L (e.g. GA6186 gcCycles 81 then 135, gcPercent 200 applied). Original result: merged, not verified live. Item 1: bot.gcPercent now applied (and logged once: prev, applied, source) after the tuner merged row/tuning.json in BOTH runLive and runD2D; before, runD2D never applied it (and had no heap guard). Item 2: gcfacts minute line (gcCycles, allocMB, heapAllocMB, buckHashSysKB, gcPauseMs, gcPercent) in the heap guard loop; the d2d path runs a limit-off guard for it."
evidence: "go vet ./cmd/d2bot; go test -p 1 ./cmd/d2bot (TestStartGCPercentRowKnob, TestGCFactsMinuteLine, TestHeapGuardCarriesFacts); cleanup 2026-12-20: grep gcfacts in the bot.log.zst of GA6186 and 72 other arms (writes after start 0); merge 9b6622ba41 (agent/gcfacts)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbpipe-2026-12-18.md (review A, branch agent/fbpipe). Finding 1 (V): in w2, 20.3 s of 45.1 s under gcBgMarkWorker is mProf_Flush (the memory-profile bucket walk), real marking is 24 s in both windows; mProf_Flush grew 7x between process minute 1 and 25; it is NOT a listener artifact (heapguard.go:99 links the heap profile, nothing sets runtime.MemProfileRate). Add a once-a-minute slot-log line with deltas of runtime.MemStats NumGC, TotalAlloc, HeapAlloc, BuckHashSys, PauseTotalNs; no new ticker (reuse the heap guard's 2 s read). d2botreprof quotes it for both windows. Ship on, no decision change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 minute line with the five MemStats fields, no new ticker, test
<!-- AC:END -->
