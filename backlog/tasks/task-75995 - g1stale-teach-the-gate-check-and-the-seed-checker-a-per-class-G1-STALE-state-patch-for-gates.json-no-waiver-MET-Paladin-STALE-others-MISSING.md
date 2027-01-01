---
id: TASK-75995
title: 'g1stale: teach the gate check and the seed checker a per-class G1 STALE state; patch for gates.json (no waiver MET, Paladin STALE, others MISSING)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T20:29:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69447000
card: "g1stale"
no_milestone: "0.1.11 cut path, owner decision 2026-12-27 (G1 STALE state)"
branch: agent/g1stale
lane: next
verified: U
owns:
  - "tools/didle-gate-check.sh"
  - "tools/didle-gate-check_test.sh"
  - "data/seeds/check.py"
  - "data/seeds/test_check.py"
  - "docs/process/cut-0.1.11-checklist.md"
  - "docs/process/g1-stale-gates.patch"
exclusive: []
contracts: []
result: "Gate check and seed checker know per-class G1 STALE (rc warns, stable blocks); patch docs/process/g1-stale-gates.patch for the protected release/gates.json (Paladin STALE, six classes MISSING, waiver text removed); checklist 0b rule 4 and section 3 updated. Offline tools change, not verified live (no game involved); patch not applied by this branch."
evidence: "bash tools/didle-gate-check_test.sh; python3 -I data/seeds/test_check.py; git apply --check of the patch; gate check run on a patched copy of the tree for rc (exit 0) and stable (exit 1)"
updated_date: '2026-12-27 21:04'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner GO 2026-12-27 via coordinator. Paladin: 10/10 earned at pin cf5d8010d9; impact note docs/probes/g1-impact-paladin-2026-12-27.md verdict must be re-run => STALE. Coordinator writes the decisions.md line. gates.json is protected.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gate check and seed checker know three per-class G1 states: MET (earned evidence, impact note says it stands), STALE (carry-forward result whose impact_note verdict is 'must be re-run'; NON-blocking on rc, BLOCKING on stable) and MISSING (unchanged); STALE is printed per class; tests cover both channels
- [x] #2 docs/process/g1-stale-gates.patch (git apply --check clean, JSON parses) removes the old 0.1.10 waiver text from G1 so it no longer reports MET by waiver and records G1 per class: Paladin STALE, the other classes MISSING; release/gates.json is not edited on the branch
- [x] #3 Checklist sections 0b and 3 describe the STALE rule; the per-STALE-class low-priority re-run backlog card rule is stated; shell tests and seeds tests pass; preflight clean
<!-- AC:END -->
