---
id: TASK-75458
title: 'detfloor73plan: decision tree for the quiet-box probe and the queue status'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:40:00Z'
updated_date: '2026-12-22T23:17:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69248000
card: "detfloor73plan"
no_milestone: "decomp lane card"
branch: agent/detfloor73
lane: next
verified: U
result: "plan written: decision tree R1..R4 with leaf cards, counters, send-back list; record-73 cause I = old bot a5c3489 predates the state audio mask (journals read, digests only); queue banner added; docs only, nothing run, not verified live"
evidence: "python over oo-101-A/B journals (5998 of 6010 state reads differ, first non-state diff at record 7415); git merge-base --is-ancestor a5c3489 c11b337751"
owns:
  - "docs/probes/detfloor73-plan.md"
  - "docs/decomp-queue.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decision tree and counters written
- [x] #2 decomp-queue status banner
<!-- AC:END -->
