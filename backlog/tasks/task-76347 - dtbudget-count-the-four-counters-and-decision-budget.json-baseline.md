---
id: TASK-76347
title: 'dtbudget-count: the four counters and decision-budget.json baseline'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:42:00Z'
labels:
  - bot
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69575000
card: "dtbudget-count"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtbudget-count
lane: now
verify_by:
  - "unit-only"
verified: U
owns:
  - "tools/ci/decisionbudget.py"
  - "tools/ci/decision-budget.json"
  - "tools/ci/test_decisionbudget.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.1 (what counts) and 5.2 (baseline file). Prior cards: TASK-75254 lanedec-freeze (freeze, no check), TASK-76077 darkcap2 (owner-filtered dark cap), TASK-75413 alsomain; tools/ci/knobbudget.py is report-only and stays for its evidence-row half. This card makes the numbers, dtbudget-gate makes them fail. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One script generates tools/ci/decision-budget.json from fixed counting rules: K knob rows (KNOB_ROW pattern of tools/ci/knobbudget.py, baseline 553), D data leaves in the listed decision data files (profiles 680, other classdata 188, boss 310, decide 245, rest generated), S decision sites (name, regex, path globs, count per decision; per-package literal counts), L dark and by_design ledger rows plus arm overrides that pin the default (31 rows; 522 of 1,445)
- [ ] #2 Each counting command is fixed in the file so two readers get one number; the two site counts the review could not reproduce are settled (Town.ToTown( 17 vs 29, BotDecidesGear() 11 vs 20) and the settled numbers are written into the baseline
- [ ] #3 Test: a synthetic branch that adds one knob row moves K above baseline; before/after counts of all four counters recorded in the result
<!-- AC:END -->
