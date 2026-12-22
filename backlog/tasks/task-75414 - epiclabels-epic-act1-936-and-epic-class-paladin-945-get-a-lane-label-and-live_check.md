---
id: TASK-75414
title: 'epiclabels: epic-act1 (936) and epic-class-paladin (945) get a lane-* label and live_check'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T18:25:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69232000
card: "epiclabels"
no_milestone: "coordinator ready list 2026-12-22"
branch: agent/epics
lane: next
verify: live
verified: offline
result: "partial: live_check added to TASK-936 and TASK-945 (both cards). Lane labels NOT added: docs/backlog-howto.md Code lanes says epic cards carry no lane label (owner decision 2026-12-17), and TASK-936/945 are in hygiene no_lane_label, not the scheme metric; the coordinator must decide (exempt epics in hygiene, or label them)."
partial: true
partial_reason: "AC 1 needs the coordinator decision on lane labels for epics (owner rule: epics carry none); the live check stays open after merge"
live_check: "hygiene.py no_lane_label metric no longer lists TASK-936/945 after merge (they are not in the scheme metric)"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
evidence: "python3 -I tools/backlog/hygiene.py: no_lane_label lists TASK-936 and TASK-945; scheme metric does not; python3 -I tools/backlog/check.py: 0 findings"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TASK-936 and TASK-945 carry a lane-* label (decide from their owns) and a live_check line; check.py clean
- [ ] #2 Live check: hygiene.py scheme metric no longer lists TASK-936/945 after merge (live check)
<!-- AC:END -->
