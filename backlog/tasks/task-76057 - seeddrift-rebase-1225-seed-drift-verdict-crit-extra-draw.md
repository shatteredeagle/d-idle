---
id: TASK-76057
title: 'seeddrift: rebase 1225 seed drift verdict (crit extra draw)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T05:14:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69467000
card: "seeddrift"
serves: "upstream"
no_milestone: "decomp lane docs card"
branch: agent/seeddrift
lane: next
verified: U
result: "Doc written: seed-specific drift from an upstream-intended crit extra draw, not a fork bug; docs only, not verified live (CHEATED-setup Proving Ground cells, mechanics evidence)."
evidence: "bisect critoff-A/B GREEN 2/2 vs ctl-A/B-s3 RED; seeds 4 and 5 old vs new logs; see docs/research/rebase-1225-seed-drift.md"
owns:
  - "docs/research/rebase-1225-seed-drift.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 05:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Docs only. Owner decides the d2d.current flip. Done when the doc is written and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc states the verdict (seed-specific drift from an upstream-intended change, not a fork bug) with every number tagged V (file) or U
- [x] #2 Doc lists the cells, bins and results of the bisect, the control build, seeds 4 and 5, and what stays U
<!-- AC:END -->
