---
id: TASK-75250
title: 'cfg3waychk: CI check that an arm carries no undeclared knob'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-21T01:40:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies:
  - TASK-75249
priority: medium
ordinal: 69141000
card: "cfg3waychk"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/cfg3way
lane: next
verified: U
result: "merged, not verified live (offline test 5 ok; check.sh wiring left as a patch for the coordinator, check.sh is not in owns)"
owns:
  - "tools/ci/knobs3way_check.py"
  - "tools/ci/test_knobs3way_check.py"
live_check: "a lane-lab arm with an undeclared knob fails the CI check"
evidence: "python3 -I tools/ci/knobs3way_check.py; python3 -I tools/ci/test_knobs3way_check.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 13, second half (the check under tools/ci). Owner decision 2026-12-20: the four arm-baseline knobs are dropped from new arms (A3). result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fails when an arm carries a knob outside the scenario row and a declared list; passes on main once the declared list is written (tools/provingground/arms.txt; python3 -I tools/ci/test_knobs3way_check.py 5 ok)
- [ ] #2 LIVE: a lane-lab arm launched with an undeclared knob is refused
<!-- AC:END -->
