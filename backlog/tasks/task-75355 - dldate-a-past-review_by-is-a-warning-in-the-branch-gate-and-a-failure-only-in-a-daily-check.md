---
id: TASK-75355
title: >-
  dldate: a past review_by is a warning in the branch gate and a failure only in
  a daily check
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T13:56:00Z'
updated_date: '2026-12-22T23:16:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69214000
card: "dldate"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/dldate
lane: next
verified: U
owns:
  - "tools/darklaunch/check.py"
  - "tools/darklaunch/test_check.py"
exclusive: []
contracts: []
result: "merged, not verified live. check.py: past review_by is WARN (exit 0) unless the branch touches data/darklaunch/ or --strict is given; test_check.py covers both modes."
evidence: "python3 -I tools/darklaunch/test_check.py OK; python3 -I tools/darklaunch/check.py --today 2026-12-31 exit 0"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q3-4 (TASK-75027): the hygiene gate fails by calendar date, unrelated to the branch. Rows were extended (75046) and retired (75260) but the mechanism stays. Done when a date alone cannot red every branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/darklaunch/check.py with a row whose review_by is in the past prints WARN and exits 0 when the branch does not touch data/darklaunch/, and FAILs when it does
- [x] #2 A scheduled-mode flag (--strict) keeps the old FAIL for a daily job; test for both modes with --today
- [x] #3 python3 -I tools/darklaunch/check.py --today 2026-12-31 on main does not fail a branch that touches nothing under data/darklaunch/
<!-- AC:END -->
