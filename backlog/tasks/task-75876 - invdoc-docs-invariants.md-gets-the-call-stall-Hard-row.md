---
id: TASK-75876
title: 'invdoc: docs/invariants.md gets the call-stall Hard row'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T04:45:00Z'
labels:
  - docs
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69401000
card: "invdoc"
no_milestone: "follows invwatch 75872"
branch: agent/invdoc
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: docs only; the row text matches the code of invwatch (internal/bot/invariants.go call-stall)"
started: 2026-12-25
owns:
  - "docs/invariants.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25: the invwatch worker could not edit docs/invariants.md (outside its owns). Add the call-stall row after build-drift and add it to the Hard counters list. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/invariants.md has a call-stall row in the table and the Hard counters list names it, matching the Hard row of invwatch 75872 (Secs 600, once per gap)
- [ ] #2 Live check: none: docs only; the row text matches the code of invwatch (internal/bot/invariants.go call-stall) (live check)
<!-- AC:END -->
