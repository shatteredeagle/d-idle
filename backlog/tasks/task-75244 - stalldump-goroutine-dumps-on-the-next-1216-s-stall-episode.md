---
id: TASK-75244
title: 'stalldump: goroutine dumps on the next 1,216 s stall episode'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:37:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69135000
card: "stalldump"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
verify: live
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
controls: TODO
result: "planned, not done"
owns:
  - "docs/probes/stalldump-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 2 (probe, no code; Haiku collects, the lab lead reads). Why: 2 of 4 killing arms went RED with 7,748 virtual seconds of silent stepping and the root cause is unknown. Depends on the merged pprof routes and on crowdtrip merging. Its result names the loop that card stallroot then fixes. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 On the next episode over 1,216 s: two goroutine dumps 30 wall seconds apart, one status read (is the hero dead), the d2dtrace step and dump counters before and after
- [ ] #2 The acting goroutine's top 10 frames are pasted on the card; the dump files sit under <arm>/pprof/ (pprof routes are merged)
<!-- AC:END -->
