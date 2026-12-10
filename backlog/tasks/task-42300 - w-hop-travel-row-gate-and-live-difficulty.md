---
id: TASK-42300
title: 'W-HOP: act hop gates on quest bit 0 of the live difficulty, never clicks Talk (HELD until 22:00 EST)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T14:30:00Z'
updated_date: '2026-12-10T14:30:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: low
ordinal: 734301
card: "w-hop"
no_milestone: "decomp67 finding B2; held, not queued until after the 0.1.7 cut"
branch: agent/w-hop
lane: later
verified: offline
owns:
  - "internal/talk/talk.go"
  - "internal/talk/talk_test.go"
  - "internal/quest/dialog.go"
  - "internal/quest/quest_test.go"
  - "cmd/d2bot/task.go"
  - "cmd/d2bot/task_test.go"
  - "backlog/tasks/task-42300 - w-hop-travel-row-gate-and-live-difficulty.md"
evidence: "fake-menu tests, Paladin and Sorceress, both hops; go test -p 1 talk quest task d2bot"
result: "The Go East / Sail East rows gate on quest 6 / 14 bit 0 (decomp67, V run); the adapter waits for bit 0, greets again up to 3 times, then fails with ErrHopRowAbsent without clicking, instead of forcing the row and hitting Talk. Plus: saveQuestReader.status reads the live difficulty (was Status(0,...), so Nightmare and Hell read Normal's word); the per-difficulty record offsets are U (decomp75 doc not landed), the existing Status(diff, ...) semantics are used. HELD: not queued before 22:00 EST. Not run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp67 B2: a forced-visible travel row clicks Talk when bit 0 never arrives. Done when: a test with a Talk/Cancel-only menu shows no click and a typed failure.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 no click and ErrHopRowAbsent when bit 0 is missing, Paladin and Sorceress, both hops
- [x] #2 row clicked once the bit shows after a re-greet
- [x] #3 Nightmare and Hell read their own difficulty's word (TestStatusReadsTheLiveDifficulty)
<!-- AC:END -->
