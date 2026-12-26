---
id: TASK-75812
title: 'tsbackfill: backfill queue in the launcher'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T20:37:00Z'
updated_date: '2026-12-26T03:38:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69387000
card: "tsbackfill"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tsbackfill
lane: next
ship: on
evidence: "python3 tools/provingground/backfill_test.py (6 tests, fake slot table and load, no game)"
verified: U
result: "merged, not verified live: backfill.py with injected fake slot, load, clock and starter; real slot and load sources are thin adapters, not run"
owns:
  - "tools/provingground/backfill.py"
  - "tools/provingground/backfill_test.py"
  - "tools/provingground/backfill/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 7 (section 3.4). A queue file of S1 and S2 rows; when a slot frees and the 5-minute load is under the gate (30 on the 16-core worker host), the launcher starts the next entry (under 90 min each); today the mean is 5.6 of 12 slots. Tested with a fake slot table and a fake load. Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Queue file lists S1 and S2 rows with a per-row maximum duration (under 90 min)
- [x] #2 A freed slot is refilled from the queue only when the 5-minute load is under the gate (fake load test: over the gate nothing starts)
- [x] #3 Heavy jobs (whole-repo race, builds, more than one queue preflight) never enter the queue
- [x] #4 Fake-slot test passes with no game
<!-- AC:END -->
