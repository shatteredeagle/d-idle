---
id: TASK-75964
title: 'seedblock2: fresh door-bench seed block (60 unused seeds)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T14:36:00Z'
updated_date: '2026-12-27T15:06:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69437000
card: "seedblock2"
no_milestone: "lab trust"
branch: agent/seedblock
lane: next
verified: U
owns:
  - "data/seeds/heldout.d/doorbench.json"
  - "tools/provingground/doorbench_test.sh"
exclusive: []
contracts: []
result: "merged-ready, not run live (offline plan test only)"
evidence: "bash tools/provingground/doorbench_test.sh: all ok incl. plan kit-hp4mp4-pk4@slot5 = seeds 13008-13027; seed scan of data/seeds, scenarios and ~/.cache/doorbench-* run folders (max 7539, repo max 13007) found no collision"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fresh confirmation blocks for the trust arena (design card 11, risk R5).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 slot5 to slot7 registered (13008-13067), none used before
- [x] #2 doorbench_test.sh resolves kit-hp4mp4-pk4@slot5 to the new seeds
<!-- AC:END -->
