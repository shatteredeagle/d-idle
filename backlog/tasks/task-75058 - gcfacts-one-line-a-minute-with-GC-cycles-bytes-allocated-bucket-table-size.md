---
id: TASK-75058
title: 'gcfacts: one line a minute with GC cycles, bytes allocated, bucket table size'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T14:57:00Z'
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
verified: U
owns:
  - "cmd/d2bot/heapguard.go"
  - "cmd/d2bot/gcfacts_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 16:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbpipe-2026-12-18.md (review A, branch agent/fbpipe). Finding 1 (V): in w2, 20.3 s of 45.1 s under gcBgMarkWorker is mProf_Flush (the memory-profile bucket walk), real marking is 24 s in both windows; mProf_Flush grew 7x between process minute 1 and 25; it is NOT a listener artifact (heapguard.go:99 links the heap profile, nothing sets runtime.MemProfileRate). Add a once-a-minute slot-log line with deltas of runtime.MemStats NumGC, TotalAlloc, HeapAlloc, BuckHashSys, PauseTotalNs; no new ticker (reuse the heap guard's 2 s read). d2botreprof quotes it for both windows. Ship on, no decision change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 minute line with the five MemStats fields, no new ticker, test
<!-- AC:END -->
