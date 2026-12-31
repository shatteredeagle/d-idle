---
id: TASK-75946
title: >-
  sabvars3: door-bench known-bad variant pk4-slow-potion (K3, combat.potionGapMs
  3000)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T02:00:00Z'
updated_date: '2026-12-27T02:30:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69427000
card: "sabvars3"
no_milestone: "lab trust"
branch: agent/sabvars3
lane: next
verified: U
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
exclusive: []
contracts: []
result: "merged-ready, not run live"
evidence: "bash tools/provingground/doorbench_test.sh (all ok)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Trust arena K3, coordinator approved 2026-12-26.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variant pk4-slow-potion applies potionGapMs 3000 on the kit-hp4mp4-pk4 stage
- [x] #2 doorbench_test.sh covers it
<!-- AC:END -->
