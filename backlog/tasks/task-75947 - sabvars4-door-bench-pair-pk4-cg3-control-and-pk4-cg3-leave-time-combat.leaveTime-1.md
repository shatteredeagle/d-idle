---
id: TASK-75947
title: >-
  sabvars4: door-bench pair pk4-cg3 (control) and pk4-cg3-leave-time
  (combat.leaveTime 1)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T02:07:00Z'
updated_date: '2026-12-27T03:00:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69428000
card: "sabvars4"
no_milestone: "lab trust"
branch: agent/sabvars4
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
Trust arena leaveTime question for the owner; control pair, coordinator approved 2026-12-26.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variants pk4-cg3 (bot.castGuardMode 3) and pk4-cg3-leave-time (plus combat.leaveTime 1) apply on the kit-hp4mp4-pk4 stage, bench-only
- [x] #2 doorbench_test.sh covers both (knobs, stage kept, Paladin refused)
<!-- AC:END -->
