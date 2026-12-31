---
id: TASK-75815
title: 'tspanelflat: flat-low-life death flag and refusal rates in panel'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T20:39:00Z'
updated_date: '2026-12-26T03:38:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies:
  - TASK-75814
  - TASK-75807
priority: medium
ordinal: 69390000
card: "tspanelflat"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tspanelflat
lane: next
ship: on
verified: U
result: "merged, not verified live; panel text and SIGNALS.json carry flat-low deaths (no drink in lifeTrail10s), deaths per boss run, minute-line refusal counters by reason and the weapon/ammo fields; the tssignals fixture bot.log (gitignored, never committed) is now built inside the test"
evidence: "python3 -I tools/provingground/rowmetrics_test.py (28 tests OK); tools/preflight-local.sh"
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 5, panel part (section 2 rows 3, 4). Same file as tssignals, so it merges after it. Panel reads the new minute-line fields and the death line (beltHP 0 and packHP 0, lifeTrail10s) and prints the flat-low-life death flag, deaths per boss run and refusals per virtual hour by reason. Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Panel flags a death as flat-low-life when beltHP 0 and packHP 0 and the life trail shows no drink (test on the death lines of seed 6712)
- [x] #2 Panel prints refusals per virtual hour by reason and deaths per boss run
- [x] #3 Weapon and ammo fields appear in SIGNALS.json row 7 once present
- [x] #4 rowmetrics_test.py passes
<!-- AC:END -->
