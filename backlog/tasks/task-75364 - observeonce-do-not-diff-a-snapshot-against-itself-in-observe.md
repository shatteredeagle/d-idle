---
id: TASK-75364
title: 'observeonce: do not diff a snapshot against itself in observe'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:01:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69223000
card: "observeonce"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/observeonce
lane: next
verify: live
verified: offline
result: "merged, not verified live: observe skips the delta part (observeKills, observeItems) for a reused snapshot pointer, minute line carries reusedLooks"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the minute line counts looks that reused a pointer; the next soak shows no change in XP-fall confirmations"
owns:
  - "internal/bot/observe.go"
  - "internal/bot/observe_test.go"
exclusive: []
contracts: []
evidence: "go vet ./internal/bot; go test on the worker host -p 1 ./internal/bot ok; TestObserveReusedSnapshotDoesNotConfirmXPFall (Sorceress, Paladin); merge 48fbeede7c of agent/observeonce on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review B loops (fable-review-fbloops-2026-12-18.md, proposed card P4c, low).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A counter in the minute line of looks that reused an identical snapshot pointer
- [x] #2 The delta part of observe is skipped for an identical pointer while the time-driven part still runs
- [x] #3 Test: a reused pointer does not confirm an XP fall; test on the default Sorceress and one other build
- [ ] #4 Live check: the minute line counts looks that reused a pointer; the next soak shows no change in XP-fall confirmations (live check)
<!-- AC:END -->
