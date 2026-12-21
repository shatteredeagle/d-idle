---
id: TASK-75273
title: 'hbase2: lower the backlog hygiene baseline to the counts after the cleanup shards and the lane relabel'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T09:53:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69158000
card: "hbase2"
no_milestone: "backlog cleanup 2026-12-20 follow-up (baseline ratchet)"
branch: agent/board-1221c
lane: next
verified: U
evidence: "python3 -I tools/backlog/hygiene.py --write-baseline then --check on origin/main 648a0d945"
result: "baseline lowered; merged"
owns:
  - "tools/backlog/hygiene-baseline.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence: tools/backlog/hygiene.py --check ok before and after. Done when: merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 baseline written from tools/backlog/hygiene.py --write-baseline on origin/main 648a0d945: no_lane_label 71 to 17, lane_mismatch 21 to 11, verify_old_unchecked 108 to 0, verify_all_ticked 532 to 99, dead_dependency 78 to 32, parked_no_note 9 to 0, scheme 81 to 5
<!-- AC:END -->
