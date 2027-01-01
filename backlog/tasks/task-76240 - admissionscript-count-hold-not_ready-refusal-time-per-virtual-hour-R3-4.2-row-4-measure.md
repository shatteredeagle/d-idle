---
id: TASK-76240
title: 'admissionscript: count hold:not_ready refusal time per virtual hour (R3 4.2 row 4 measure)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T18:35:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69549000
card: "admissionscript"
serves: "infra"
no_milestone: "fabletrack TASK-75278 box 14: R3-final 4.2 row 4 is unmeasured, no counting script"
branch: agent/coord-1231b
lane: next
verified: U
result: "card only: not started; not verified live"
partial: true
partial_reason: "card filed from fabletrack TASK-75278; work not started"
owns:
  - "tools/rowmetrics"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: row 4 (one admission, S6) trigger is hold:not_ready refusal time over 2 vh in an earned arm while the act gate says go; the 2026-12-25 re-check counted lines only. Done when: a script prints refusal virtual hours per arm and the act gate state, read once on the latest arm group.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 script counts hold:not_ready refusal virtual hours per arm and reads the act gate state; one read of the latest arm group is on the card
<!-- AC:END -->
