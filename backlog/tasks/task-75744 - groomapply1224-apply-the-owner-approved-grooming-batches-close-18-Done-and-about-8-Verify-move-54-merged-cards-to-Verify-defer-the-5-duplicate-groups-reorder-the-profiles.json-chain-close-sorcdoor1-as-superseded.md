---
id: TASK-75744
title: 'groomapply1224: apply the owner-approved grooming batches (close 18 Done and about 8 Verify, move 54 merged cards to Verify, defer the 5 duplicate groups, reorder the profiles.json chain, close sorcdoor1 as superseded)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T16:04:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69362000
card: "groomapply1224"
no_milestone: "board work, backlog hygiene (owner 2026-12-24)"
branch: agent/groomapply1224
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "python3 -I tools/backlog/hygiene.py and plan.py show the batches applied, counts reported before and after"
started: 2026-12-24
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-24 approved: (a) close the 18 Done candidates (merge commit cited) and the ~8 Verify cards that already have their evidence; (b) move the 54 merged Proposed/To Do cards to Verify with the live check named; (c) defer the 5 duplicate groups (Deferred + lane: parked + lane_note pointing to the survivor, no deletion); (d) reorder the profiles.json chain so 75203, 75208 and 75212 (Amazon, Barbarian, Druid bands, high priority) no longer wait behind low-priority 75315; (e) close TASK-75512 sorcdoor1 as superseded: its cause (caster life-100 floor on the underground_passage road) was removed by slroadfloors (owner decision floors OFF, merged) and Sorc 6704 on current main reached Andariel (18 Andariel runs). NOT approved: parking the 30 old never-started cards. Source of truth: git. Never touch cards of running workers or cards with an unmerged agent/<branch>. Doc: docs/research/backlog-groom-2026-12-24.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Each approved batch applied from docs/research/backlog-groom-2026-12-24.md with the cited merge commit or run record on every card edit; counts before and after reported
- [ ] #2 Live check: python3 -I tools/backlog/hygiene.py and plan.py show the batches applied, counts reported before and after (live check)
<!-- AC:END -->
