---
id: TASK-75429
title: >-
  verifyrows2: three more all-ticked Verify cards (75394, 75396, 75405) closed
  or given live-checks rows
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T19:45:00Z'
updated_date: "2026-12-24T18:00:00Z"
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69239000
card: "verifyrows2"
no_milestone: "coordinator refill 2026-12-22, baseline prep"
branch: agent/verifyrows2
lane: next
verify: live
verified: "offline"
result: "docs only, not verified live: TASK-75396 (ciqueue, research doc) and 75405 (pvpdeath8, posted-line evidence card) are not play changes, so by the TASK-75325 rule they move Verify to Done. TASK-75394 (skpevidence) stays open on purpose: partial cards are NOT exempt from hygiene verify_all_ticked (only an open docs/live-checks.md row is), and 11 skp proof cards still need lab runs, so it gets a live-checks row; hygiene verify_all_ticked 102 to 100 on origin/main"
live_check: "hygiene.py verify_all_ticked is at most 99 on main after merge"
owns:
  - "backlog/tasks/"
  - "docs/live-checks.md"
exclusive: []
contracts: []
evidence: "python3 hygiene.report before 102 after 100 (75394 exempt via live-checks row; 75396 and 75405 Done); live check met: hygiene.py --json 2026-12-24: verify_all_ticked 96 (<=99); merge 1ccc7a8d94 on origin/main (groomapply1224, TASK-75744)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TASK-75394, 75396 and 75405 are each Done (evidence/doc cards, rule of TASK-75325 and 75368) or carry a live-checks row, each justified in result; TASK-75394 is partial with 11 open proof cards: decide whether partial cards leave Verify
- [x] #2 Live check: hygiene.py verify_all_ticked is at most 99 on main after merge (live check)
<!-- AC:END -->
