---
id: TASK-75714
title: 'verifyd4: independent verifier for the timedstate D4 candidate (TASK-75555)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T02:04:00Z'
labels:
  - docs
  - readonly
  - lane-decomp
dependencies: []
priority: high
ordinal: 69346000
card: "verifyd4"
no_milestone: "decomp lane, outside the milestones"
branch: agent/verifyd4
lane: next
verified: U
owns:
  - "docs/upstream/verifier-timedstate-d4-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier pass required by upstream-pr.md before fid/timedstate-d4-r1 can be posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Gate 2 re-derived from game.exe (put, wrapper, Taunt do, every path that ends a state node)
- [ ] #2 Refutation attempts recorded; verdict GO / NO-GO / INCOMPLETE against docs/contracts/upstream-pr.md with what remains
<!-- AC:END -->
