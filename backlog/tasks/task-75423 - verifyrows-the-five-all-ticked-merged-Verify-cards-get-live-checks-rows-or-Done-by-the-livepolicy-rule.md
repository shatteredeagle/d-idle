---
id: TASK-75423
title: >-
  verifyrows: the five all-ticked merged Verify cards get live-checks rows or
  Done by the livepolicy rule
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T18:42:00Z'
updated_date: "2026-12-24T18:00:00Z"
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69232000
card: "verifyrows"
no_milestone: "coordinator ready list 2026-12-22 (hygiene sweeps)"
branch: agent/verifyrows
lane: next
verify: live
verified: "offline"
result: "docs only, not verified live: TASK-75347, 75350, 75365, 75391 (pvpdeath7: posted line for PR 1228, evidence/doc card) (pvpdeath4/5/6: upstream PR evidence pack docs and fork headless runs), 75367 (fablegaps: docs table) and 75384 (fkhash8: fork state-hash, headless mutation cases) are not play changes (no internal/bot, combat, nav, town, pickit, plan or game edits), so by the TASK-75325 rule they move Verify to Done, no live-checks row; hygiene verify_all_ticked 105 to 100 on origin/main cc6d4559de"
live_check: "hygiene.py verify_all_ticked is at most 99 on main after merge"
owns:
  - "backlog/tasks/"
  - "docs/live-checks.md"
exclusive: []
contracts: []
evidence: "python3 hygiene.report before 105 after 100; all five cards had 0 open boxes; live check met: hygiene.py --json 2026-12-24: verify_all_ticked 96 (<=99); merge 86a62f4956 on origin/main (groomapply1224, TASK-75744)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TASK-75347, 75350, 75365, 75367 and 75384 each get a docs/live-checks.md row (if a play change, per hygexempt/livepolicy) or move to Done by the rule in TASK-75325; each decision justified in result
- [x] #2 Live check: hygiene.py verify_all_ticked is at most 99 on main after merge (live check)
<!-- AC:END -->
