---
id: TASK-76121
title: 'seedrelease: seedpool.py release-unstarted <experiment> with audit entry'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T23:37:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69500000
card: "seedrelease"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/seedrelease
lane: later
verified: U
owns:
  - "tools/provingground/seedpool.py"
  - "tools/provingground/seedpool_test.py"
exclusive: []
contracts: []
result: "seedpool.py release-unstarted EXPERIMENT --reason TEXT [--dry-run]: appends a released audit line (ledger never rewritten), refuses without reason, with any arm trace under exp-EXPERIMENT or a process naming it; tests in seedpool_test.py; merged, not verified live (not run against the real ledger)"
evidence: "python3 -I tools/provingground/seedpool_test.py (13 tests ok); tools/preflight-local.sh"
updated_date: '2026-12-29 14:28'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): twice an arm launcher drew seeds and died before any arm started; the pool refuses a redraw ('one draw per experiment'), so the experiment was stuck. Fix: seedpool.py release-unstarted <experiment> returns the draw only when no arm of the experiment started (checked against the arm records), writes an audit entry (who, when, why), and refuses otherwise. Done proves: a launcher that died pre-start can redraw, and an experiment with a started arm cannot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release-unstarted refuses when any arm started and succeeds otherwise, with tests
- [x] #2 Every release writes an audit entry; docs updated
<!-- AC:END -->
