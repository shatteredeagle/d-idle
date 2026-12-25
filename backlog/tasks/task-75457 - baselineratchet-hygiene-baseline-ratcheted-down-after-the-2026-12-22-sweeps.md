---
id: TASK-75457
title: 'baselineratchet: hygiene baseline ratcheted down after the 2026-12-22 sweeps'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:25:00Z'
updated_date: '2026-12-24T22:42:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: low
ordinal: 69248000
card: "baselineratchet"
branch: agent/board-baseline
lane: next
verified: U
owns:
  - "tools/backlog/hygiene-baseline.json"
exclusive: []
contracts: []
result: "baseline ratcheted: no_lane_label 17->0, dead_dependency 32->30, in_progress_idle 10->3, others unchanged (verify_all_ticked 99); verified offline by hygiene.py --check; not a play change"
evidence: "python3 -I tools/backlog/hygiene.py --check on this branch vs origin/main 080edf79d8; commands in the commit"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator step (docs/backlog-howto.md hygiene: only the coordinator re-ratchets). Numbers: lane-ops hygiene-baseline-prep FINAL block.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/backlog/hygiene-baseline.json records no_lane_label 0, dead_dependency 30, in_progress_idle 3 (measured on origin/main 080edf79d8, verify_all_ticked 99 unchanged); python3 -I tools/backlog/hygiene.py --check passes
<!-- AC:END -->
