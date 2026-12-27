---
id: TASK-75928
title: >-
  launchfail: manifest launcher checks the engine env before arm 1 and detects a
  failed arm start
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T18:55:00Z'
updated_date: '2026-12-26T20:28:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69415000
card: "launchfail"
no_milestone: "lab live test finding 2026-12-26"
branch: agent/launchfail
lane: next
verified: U
owns:
  - "tools/provingground/exp/launch.sh"
  - "tools/provingground/exp/manifest.py"
  - "tools/provingground/exp/exp_test.py"
exclusive: []
contracts: []
result: "engine env checked in manifest.py engine_check (check, plan, dry run); launch.sh waits up to EXP_START_WAIT s per arm and stops the night by registered name on an andyrecert: error; offline tests only, not verified live"
evidence: "python3 -I tools/provingground/exp/exp_test.py: 12 tests OK"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
First manifest night mn1 died at arm 1 (no PG_D2D_BIN) and launch.sh polled 870 s without noticing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 manifest.py check/plan refuses a missing or wrong PG_D2D_BIN, PG_DATA, PG_HERO_CORPUS or long-run gate, naming the variable
- [x] #2 launch.sh stops the night by registered name and exits non-zero when an arm start log holds an andyrecert: error
- [x] #3 exp_test.py covers both
<!-- AC:END -->
