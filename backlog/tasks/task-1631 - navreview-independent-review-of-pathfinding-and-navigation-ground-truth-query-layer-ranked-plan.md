---
id: TASK-1631
title: >-
  navreview: independent review of pathfinding and navigation, ground-truth
  query layer, ranked plan
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T18:19:00Z'
updated_date: '2026-12-05T04:56:00Z'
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
result: "docs/research/pathfinding-review-2026-12-04.md written: architecture as-is with file:line, defect-class table, 6-verb ground-truth spec with fork locations, ranked plan with kill lists, 3 owner decisions. Docs only; read the bot repo and the fork source, fetched d2bs ActMap.cpp and kolbot Pather.js; nothing run against a game; docs only, no live check applies. No build-specific part (geometry only). Extension (same day): sections 10 to 15 add root causes for the Cathedral exit (a door owned by the neighbour level, read from the navsweep2 logs and failure maps) and seed 242 (barrels behind an open door, read from the committed failure map), and reviews of town navigation, Teleport and waypoints with four draft cards (navfarside, navbreak, townnpcpreset, wptables)."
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
