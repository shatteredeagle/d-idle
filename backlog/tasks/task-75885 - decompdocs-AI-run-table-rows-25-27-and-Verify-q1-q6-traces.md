---
id: TASK-75885
title: 'decompdocs: AI run table, rows 25-27 and Verify q1-q6 traces'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T07:02:00Z'
updated_date: '2026-12-26T08:21:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69403000
card: "decompdocs"
no_milestone: "decomp lane oracle upkeep"
branch: agent/decompdocs
lane: next
verified: U
owns:
  - "docs/research/decomp-ai-run-table.csv"
  - "docs/research/decomp-ai-run-rows557.csv"
  - "docs/research/decomp-ai-run-notes.md"
  - "docs/research/decomp-row25-trace.md"
  - "docs/research/decomp-row26-trace.md"
  - "docs/research/decomp-row27-trace.md"
  - "docs/research/decomp-verify-q1-trace.md"
  - "docs/research/decomp-verify-q2-trace.md"
  - "docs/research/decomp-verify-q3-trace.md"
  - "docs/research/decomp-verify-q4-trace.md"
  - "docs/research/decomp-verify-q5-trace.md"
  - "docs/research/decomp-verify-q6-trace.md"
exclusive: []
contracts: []
result: "12 docs filed: AI id to run table (150 AI rows), the 557 Run>0 rows, notes; traces for rows 25-27 and Verify q1-q6. Docs only; findings are V read (and V run where tagged), nothing live."
evidence: "git diff --stat; python3 -I tools/backlog/check.py; preflight-local"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked to aim the decomp oracle at open bot and Verify questions (2026-12-26). lane-hero holds the Runs() fix until it has a data table; the belt, crit, portal, quiver, dual-wield, quest-bit and Countess answers change what the bot lane may assume. The results were only in a scratch directory.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the AI id to run CSV (150 AI rows, 557 Run>0 rows) and its notes are in docs/research
- [x] #2 traces for queue rows 25-27 and the Verify oracle questions q1-q6 are in docs/research with V/S/U tags
<!-- AC:END -->
