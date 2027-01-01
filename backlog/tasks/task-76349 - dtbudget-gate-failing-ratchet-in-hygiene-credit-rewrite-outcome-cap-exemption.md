---
id: TASK-76349
title: 'dtbudget-gate: failing ratchet in hygiene, credit rewrite, outcome-cap exemption'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:43:00Z'
labels:
  - bot
  - feature
  - lane-ops
dependencies:
  - TASK-76347
priority: high
ordinal: 69576000
card: "dtbudget-gate"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtbudget-gate
lane: now
verify_by:
  - "unit-only"
verified: U
owns:
  - "tools/ci/check.sh"
  - "tools/ci/ownscheck.py"
  - "tools/ci/test_ownscheck.py"
  - "tools/ci/knobbudget.py"
  - "docs/process/decision-budget.md"
  - "docs/process/threshold-governance.md"
  - "docs/process/decision-budget-patches"
  - "tools/ci/decisionbudget.py"
  - "tools/ci/decision-budget.json"
  - "tools/ci/test_decisionbudget.py"
  - "tools/ci/test_knobbudget.py"
  - "tools/ci/decision-deadstock.txt"
  - "tools/sharedgen/sharedgen.py"
  - "backlog/tasks/task-76347 - dtbudget-count-the-four-counters-and-decision-budget.json-baseline.md"
result: "Done offline, not verified live (no game). Gate: check.sh runs decisionbudget.py --strict and test_decisionbudget.py in place of knobbudget.py --report (no --report mode left; knobbudget now fails a knob addition without two live removals of the same group). Credit: sharedgen regen calls decisionbudget.py --credit (baseline only down). Rule 6: BUDGET-EXEMPT lines only inside the Current-truth block; ownscheck append exception refuses them anywhere (fails before, passes after). Outcome cap: no script enforces it; decisionbudget.py --outcome-cap is the exemption test. Procedural: rule 3 ratio for D/S/L, rule 4 P-golden table, rule 5 date extension, dead-stock file. Knob count before and after: 552 / 552 (no knob added). Also edited docs/process/threshold-governance.md rule 3 (no longer says reports only; owns widened). BASELINE RESET 2027-01-03: main gained 2 default-pinning scenario overrides (L.total 562 -> 564) from tools/provingground/scenarios/stagedladder.json (new in stagedladder #4830; arm_default_pins 531 -> 533, arm_overrides 1485 -> 1489; mercchurn.json removal nets out) after the dtbudget-count baseline, so decision-budget.json starts from main as it is (564). Raising a baseline is refused by rule 6 unless a BUDGET-EXEMPT line names this card: needs `- BUDGET-EXEMPT: card=dtbudget-gate counter=L.total` in the Current-truth block."
evidence: "python3 -I tools/ci/test_decisionbudget.py; test_knobbudget.py; test_ownscheck.py; python3 -I tools/ci/decisionbudget.py --strict (ok on this tree); tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.2 and 8 question 2 (owner answered yes to all three: failing gate, same-meaning duplicates, outcome-cap exemption). Prior cards: TASK-75254 lanedec-freeze, TASK-76293 decappend (the docs/decisions.md append exception), TASK-75413 alsomain. Needs dtbudget-count. docs/decisions.md and GLOSSARY.md are NOT edited by this card. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/check.sh --hygiene-only fails a merge when any of K, D, S, L is above baseline, in place of the report-only line 158 (knobbudget.py --report); no --report mode left; tools/preflight-local.sh and the merge queue run it
- [x] #2 Rules 1 to 6 of review section 5.2 are encoded and documented in docs/process/decision-budget.md: ratchet; credit by baseline rewrite at merge (not banked, not transferable); an addition needs the same branch to remove at least two from the same decision, not from the dead-stock list; one site per named threshold; no third state for dark/by_design (date, then enabled or deleted); exemptions only as a line in the guarded block of docs/decisions.md naming card and counter
- [x] #3 Outcome-cap exemption (owner 2026-12-26 cap, review question 2): deletion and merge cards proven by golden or differential do not count against the outcome cap; the cap check names the exemption test
- [x] #4 Hole closed: the ownscheck.py exception that lets any card append lines to docs/decisions.md (decappend) must not admit budget exemption lines outside the guarded block; fails-before/passes-after test
- [x] #5 Freeze rule 2 exemption path deleted; a test branch that adds one knob fails tools/preflight-local.sh (Phase 0 exit criterion)
<!-- AC:END -->
