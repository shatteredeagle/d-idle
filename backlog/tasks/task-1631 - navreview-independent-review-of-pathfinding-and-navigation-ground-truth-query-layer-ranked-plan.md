---
id: TASK-1631
title: 'navreview: independent review of pathfinding and navigation, ground-truth query layer, ranked plan'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T18:19:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 737000
card: "navreview"
no_milestone: "one-off owner-requested review"
branch: agent/navreview
lane: next
verified: offline
result: "docs/research/pathfinding-review-2026-12-04.md written: architecture as-is with file:line, defect-class table, 6-verb ground-truth spec with fork locations, ranked plan with kill lists, 3 owner decisions. Docs only; read the bot repo and the fork source, fetched d2bs ActMap.cpp and kolbot Pather.js; nothing run against a game; docs only, no live check applies. No build-specific part (geometry only)."
evidence: "docs/research/pathfinding-review-2026-12-04.md sections 1.4, 3.2, 6, 8; go run ./cmd/leakcheck -mode fail and python3 -I tools/backlog/check.py pass"
owns:
  - "docs/research/pathfinding-review-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner asked 2026-12-04 for an independent review of navigation. Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Review doc with defect-class table, ground-truth verb spec, ranked plan, 3 owner decisions
- [x] #2 leakcheck and backlog check pass
<!-- AC:END -->
