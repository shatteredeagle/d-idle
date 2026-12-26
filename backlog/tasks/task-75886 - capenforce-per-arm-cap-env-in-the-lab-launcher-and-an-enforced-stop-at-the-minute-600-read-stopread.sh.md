---
id: TASK-75886
title: 'capenforce: per-arm cap env in the lab launcher and an enforced stop at the minute-600 read (stopread.sh)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T07:06:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69403000
card: "capenforce"
no_milestone: "lab cards of the first recipe night"
branch: agent/lab-cards-2026-12-26c
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/stopread.sh"
  - "tools/provingground/stopread_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner stop-and-cap decision 2026-12-25 stands but the tooling does not enforce it: RN1 (2026-12-26) ran every arm to the row budget (about 6000 vmin) with no cut at vmin 600 because stopread.sh is advisory (never kills, fields U) and the launcher has no per-arm cap env. Coordinator accepted both deviations for RN1 only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/provingground/andyrecert.sh honours a per-arm virtual-minute cap env (e.g. ANDY_CAP_VMIN, default today's row budget) and the recipe launcher passes the group's cap_virtual_min
- [ ] #2 stopread.sh group/read STOPS (by exact pid of the arm it registered, never pkill) a non-sentinel arm at the minute-600 read when the read decides, with a fake-clock test in tools/provingground/stopread_test.sh; the results.json field names it reads are checked against a real results.json
<!-- AC:END -->
