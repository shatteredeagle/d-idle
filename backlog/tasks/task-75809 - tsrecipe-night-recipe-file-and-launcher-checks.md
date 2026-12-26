---
id: TASK-75809
title: 'tsrecipe: night recipe file and launcher checks'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T20:32:00Z'
updated_date: '2026-12-26T03:38:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69386000
card: "tsrecipe"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tsrecipe
lane: next
ship: on
evidence: "python3 -I tools/provingground/recipecheck_test.py (12 tests OK); recipecheck.py check recipes/example.json against arms.txt exits 0"
verified: U
result: "merged, not verified live: recipecheck.py check/report, recipes/example.json, 12 offline fixture tests"
owns:
  - "tools/provingground/recipes/"
  - "tools/provingground/recipecheck.py"
  - "tools/provingground/recipecheck_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 4 (section 3.3, 3.4, 6). One recipe file per night: one pin (newest origin/main commit that passed the queue at launch), groups (C = control per class, D1..Dk = pin plus ONE named dark knob), seeds, caps. Launcher checks run as a dry-run before the window, next to knobs3way.sh check and nightcheck.sh (not edited here). Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Recipe file format: pin, groups (C and D1..Dk with one declared knob each), seeds, virtual-minute caps, stop-at-read and sentinel per group
- [x] #2 Mixed pins in one night are refused (test with two pins; night AF used six)
- [x] #3 Spent-seed report: seed register (653 entries in 64 files today) joined with all ledgers; a night needing more unspent seeds than exist for a row is refused
- [x] #4 Budget fits the window: a fresh arm's virtual budget at the loaded pace (median 13.6, busy nights 9.8 to 11.6 virtual per wall minute) ends inside the window; the 6000-minute fresh rows are refused with the S2 pointer
- [x] #5 The seed register must be present in the pin's checkout, else the night is Unverified and the check says so
- [x] #6 Dry-run test passes with no game and no slot
<!-- AC:END -->
