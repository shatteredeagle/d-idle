---
id: TASK-1892
title: 'pinfirst: count a failed retreat at once, drink before a second retreat'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 741892
card: "pinfirst"
no_milestone: "neo incident follow-up"
lane: next
verified: U
owns:
  - "internal/combat/pinfirst.go"
  - "internal/combat/pinfirst_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/crowd.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/neo-incident-2026-12-05.md: pin was only declared at the unwind, and at 41 percent the ladder preferred a retreat that had just gone nowhere. Done when: offline tests pass; related to TASK-1891 (do that first or together).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A retreat that left the hero within pinRadius counts when the walk ends or its own 3 s deadline passes, not when the 15 s safety context dies
- [ ] #2 With a failed retreat in the last 5 s the potion comes before another retreat; two builds tested offline
- [ ] #3 Result names which knobs (if any) carry the 3 s and the 5 s
<!-- AC:END -->
