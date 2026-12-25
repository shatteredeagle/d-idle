---
id: TASK-75424
title: 'epichyg: hygiene.py exempts epic cards from no_lane_label'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T18:42:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69232000
card: "epichyg"
no_milestone: "coordinator decision 2026-12-22 (epics carry no lane-*, docs/backlog-howto.md)"
branch: agent/epichyg
lane: next
verify: live
verified: offline
result: hygiene.py no_lane_label skips epic-* cards (card key convention); test added; count 17 -> 0 (936, 945 and the rest were epics). Offline.
live_check: "hygiene.py no_lane_label no longer lists TASK-936/945 on main after merge"
owns:
  - "tools/backlog/hygiene.py"
  - "tools/backlog/test_hygiene.py"
exclusive: []
contracts: []
evidence: "python3 -I tools/backlog/test_hygiene.py OK (24); hygiene.py shows no_lane_label 0; merge 4c34455ae3 of agent/epichyg on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): python3 -I tools/backlog/hygiene.py on 2026-12-25 shows no_lane_label 0; test_hygiene.py OK; merge 4c34455ae3"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hygiene.py no_lane_label skips epic cards (how epics are identified: card key or label epic; read the code), with a test for epic and non-epic
- [x] #2 Live check: hygiene.py no_lane_label no longer lists TASK-936/945 on main after merge (live check)
<!-- AC:END -->
