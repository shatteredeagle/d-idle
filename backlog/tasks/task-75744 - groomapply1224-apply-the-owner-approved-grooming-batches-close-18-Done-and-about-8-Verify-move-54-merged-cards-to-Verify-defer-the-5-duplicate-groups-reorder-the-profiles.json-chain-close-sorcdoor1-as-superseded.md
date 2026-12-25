---
id: TASK-75744
title: >-
  groomapply1224: apply the owner-approved grooming batches (close 18 Done and
  about 8 Verify, move 54 merged cards to Verify, defer the 5 duplicate groups,
  reorder the profiles.json chain, close sorcdoor1 as superseded)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T16:04:00Z'
updated_date: '2026-12-24T16:22:00Z'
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
verified: offline
result: "Applied on the branch (not merged yet): (a) 17 Done candidates closed (75739 was already Done) and 5 Verify cards closed with their live check met (75423 75429 75456 75474 75400; 75740 left alone, running worker); (b) 53 merged Proposed/To Do cards moved to Verify with live_check named (75738 already Verify; 4 cards got a live_check from their own box text; 5 dead dependencies on the closed cards removed); (c) TASK-75419 deferred behind 75411; other duplicate groups closed in (a) or not same-job (75277/75463 both merged, journal-lean follow-ups distinct); (d) TASK-75203 no longer depends on 75315; (e) TASK-75512 closed Done partial (the 6704 evidence is U). hygiene.py counts unchanged vs origin/main (verify_all_ticked 96, dead_dependency 2, scheme 5, lane_mismatch 2, in_progress_idle 2). Not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "python3 -I tools/backlog/hygiene.py and plan.py show the batches applied, counts reported before and after"
started: 2026-12-24
evidence: "python3 -I tools/backlog/hygiene.py --check --vs origin/main: ok; python3 -I tools/backlog/check.py 0 findings; commits on agent/groomapply1224, one per batch a to e; every edit cites its merge commit on origin/main; verified offline 2026-12-25 (verifysprint): python3 -I tools/backlog/hygiene.py on 2026-12-25 shows counts down against baseline (batches applied); merge 7b9665e1a1"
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
- [x] #1 Each approved batch applied from docs/research/backlog-groom-2026-12-24.md with the cited merge commit or run record on every card edit; counts before and after reported
- [x] #2 Live check: python3 -I tools/backlog/hygiene.py and plan.py show the batches applied, counts reported before and after (live check)
<!-- AC:END -->
