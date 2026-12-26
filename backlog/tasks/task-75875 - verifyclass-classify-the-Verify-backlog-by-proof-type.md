---
id: TASK-75875
title: 'verifyclass: classify the Verify backlog by proof type'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T04:39:00Z'
updated_date: '2026-12-26T06:06:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69401000
card: "verifyclass"
no_milestone: "board hygiene"
branch: agent/verifyclass
lane: next
verified: offline
result: "Classified all 347 Verify cards: 21 E, 23 LE, 184 L, 56 O, 63 N (35 flagged U); top 15 oracle questions listed. Judgment only, nothing run; not verified live."
evidence: "grep of status Verify in backlog/tasks, script over card fields, doc docs/research/verify-proof-classes-2026-12-26.md"
controls: "none (read-only classification)"
owns:
  - "docs/research/verify-proof-classes-2026-12-26.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner asked to use the decomp oracle to prove out Verify cards; this sorts which cards the oracle can close (engine facts) from bot-logic, outcome and never-closable ones.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc lists every Verify card with a class
<!-- AC:END -->
