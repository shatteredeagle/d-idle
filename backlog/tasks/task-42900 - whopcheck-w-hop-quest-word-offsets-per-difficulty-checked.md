---
id: TASK-42900
title: 'whopcheck: w-hop quest-word offsets per difficulty checked against decomp75'
status: Done
verified: offline
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
card: "whopcheck"
branch: agent/whopcheck
milestone: m-18
owns:
  - "docs/research/whop-offsets-check-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only, code read not run, nothing live. Bot save stride (0x159+96d+2w) and memory stride (pdata+0x10+4d) match decomp75; w-hop's status fix covers the gating path; its test would pass with a wrong stride; add one Nightmare/Hell save-decode test in internal/saves/saves_test.go. docs/research/whop-offsets-check-2026-12-10.md"
evidence: "merged to main, merge commit 362e2fcbc (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: w-hop marked the per-difficulty offsets U. Done when: the doc lists every quest-word decode site and the test gap.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc lists decode sites, stride check and test gap with V/I tags
<!-- AC:END -->
