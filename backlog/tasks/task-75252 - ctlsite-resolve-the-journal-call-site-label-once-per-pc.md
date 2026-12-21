---
id: TASK-75252
title: 'ctlsite: resolve the journal call-site label once per pc'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:41:00Z'
labels:
  - bot
  - chore
  - lane-core
dependencies: []
priority: low
ordinal: 69143000
card: "ctlsite"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "internal/d2dctl/journal.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 16, optional, last priority, Sonnet, size S. R3 names lane bot but journal.go is in lane core per tools/lanes/lanes.tsv, so the card carries lane-core. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The call-site label is resolved once per program counter (cache), or only when a journal is written
- [ ] #2 CPU profile: runtime.Callers under 2 percent (11.6 percent today)
<!-- AC:END -->
