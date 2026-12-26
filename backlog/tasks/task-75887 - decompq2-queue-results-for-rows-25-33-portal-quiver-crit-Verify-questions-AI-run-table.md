---
id: TASK-75887
title: >-
  decompq2: queue results for rows 25-33 (portal, quiver, crit, Verify
  questions, AI run table)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T07:21:00Z'
updated_date: '2026-12-26T08:21:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69404000
card: "decompq2"
no_milestone: "decomp lane queue upkeep"
branch: agent/decompq2
lane: next
verified: U
owns:
  - "docs/decomp-queue.md"
exclusive: []
contracts: []
result: "rows 25-27 carry their results; rows 28-33 added for belt, monster run/ranged, AI run table, dual-wield, quest bits, Countess; docs only, results are V read/run or S as tagged in each row"
evidence: "git diff docs/decomp-queue.md; python3 -I tools/backlog/check.py"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the oracle answers (read-first, owner 2026-12-26) must be in the lane's own ranked queue so the next session does not redo them, and so the bot lanes see which Verify cards do not close.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decomp-queue.md rows 25-27 carry their results and rows 28-33 cover the Verify questions and the AI run table, each with route and V/S/U
<!-- AC:END -->
