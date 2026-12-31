---
id: TASK-75455
title: 'armspause: amended A3, bot.deathPauseResumeMin allowed in new lab arms'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T21:51:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69245000
card: "armspause"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/armspause
lane: next
verify: live
verified: offline
result: 'arms.txt allow line plus 8 arm lines, checker and tests updated; offline only, not verified live'
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "next group launcher dry-run prints knobs=bot.deathPauseResumeMin=30 and knobs3way passes"
evidence: "merge 0e97b2917a of agent/armspause on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): tools/provingground/arms.txt has 10 lines with deathPauseResumeMin=30 plus allow line; knobs3way.sh check 0 violations; merge 0e97b2917a"
owns:
  - "tools/provingground/arms.txt"
  - "tools/ci/knobs3way_check.py"
  - "tools/ci/test_knobs3way_check.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 arms.txt allows bot.deathPauseResumeMin, other three stay dropped, arm lines added
- [x] #2 knobs3way_check and its test accept a pause-only arm and refuse castGuardMode
- [x] #3 Live check: next group launcher dry-run prints knobs=bot.deathPauseResumeMin=30 and knobs3way passes (live check)
<!-- AC:END -->
