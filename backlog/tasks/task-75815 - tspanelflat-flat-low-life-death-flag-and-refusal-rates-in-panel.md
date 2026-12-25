---
id: TASK-75815
title: 'tspanelflat: flat-low-life death flag and refusal rates in panel'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:39:00Z'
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
evidence: panel prints flat-low-life deaths per run and refusals per virtual hour by reason on a stored arm
verified: U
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
- [ ] #1 Panel flags a death as flat-low-life when beltHP 0 and packHP 0 and the life trail shows no drink (test on the death lines of seed 6712)
- [ ] #2 Panel prints refusals per virtual hour by reason and deaths per boss run
- [ ] #3 Weapon and ammo fields appear in SIGNALS.json row 7 once present
- [ ] #4 rowmetrics_test.py passes
<!-- AC:END -->
