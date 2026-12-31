---
id: TASK-75741
title: >-
  groom1224: full backlog grooming pass, phase 1: a read-only inventory with
  recommended actions for the owner
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T14:49:00Z'
updated_date: '2026-12-24T15:24:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 69361000
card: "groom1224"
no_milestone: "board work, backlog hygiene (owner 2026-12-24)"
branch: agent/groom1224
lane: parked
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: owner reads the proposal and picks the actions to apply in phase 2); closed by board-drift-1229d after a git check of the merge. Earlier result: docs/research/backlog-groom-2026-12-24.md written: 6 sections, nothing applied, no card edited; not run live, docs only. Counts: 320 Proposed/To Do split into 18 Done candidates, 54 to Verify, 37 partial, 45 card-only, 19 other, 147 unmerged; 95 all-ticked Verify; 233 Verify with an open box grouped into 14 run groups; 11 hygiene exceptions with a recommendation; NOW 8 and NEXT 20"
evidence: "merge 4669fac401 on origin/main changed files under the card owns (git diff --name-only 4669fac401^1 4669fac401); drift.py code D before; board-drift-1229d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner reads the proposal and picks the actions to apply in phase 2"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/research/backlog-groom-2026-12-24.md"
exclusive: []
contracts: []
lane_note: "owner 2026-12-28 (drift triage Q13): refresh first; apply none of the 12-24 actions as written (the board has moved)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-24: start a full grooming pass. Phase 1 is read-only: no card edits. Read docs/process/backlog-hygiene.md, docs/backlog-howto.md, python3 -I tools/backlog/plan.py, board.py, hygiene.py --json, drift.py. Produce one doc with these sections: (1) stale: Proposed and To Do cards with no commit for 60 days or already satisfied on main (cite the merge); (2) duplicates (same title or same job); (3) Verify cards: those whose live check already ran (cite the run) so they can close, and those that wait on a lab run, GROUPED by the run or arm that would close them so lane-lab can batch them; (4) epics and umbrella cards with every child Done; (5) the 5 scheme gaps, 2 lane mismatches, 2 dead dependencies, 2 idle In Progress cards with a recommendation each; (6) a re-ranked NOW (max 8) and NEXT (max 20) with one line of why each, given the owner's current objectives: Act 1 done = all classes pass Act 2 R1; SoloLeveling alignment; the fabletrack group read; the PR ladder. Tag claims V (cite card file or git) or U. Recommend only; apply nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Proposal doc lists, per class of card, the recommended action with the card ids and the evidence: duplicates, stale Proposed/To Do, Verify cards that can close, Verify cards waiting on a lab run (grouped by the run that closes them), dead epics, and the re-ranked NOW and NEXT lists
- [ ] #2 Live check: owner reads the proposal and picks the actions to apply in phase 2 (live check)
<!-- AC:END -->
