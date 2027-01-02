---
id: TASK-76347
title: 'dtbudget-count: the four counters and decision-budget.json baseline'
status: Done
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
result: "Done offline, not verified live (no Go, no game). tools/ci/decisionbudget.py (report-only; --write, default compare, --strict for the later gate) generates tools/ci/decision-budget.json, rules stored in the file. Baseline on this tree: K 552 (review 553; main moved one knob), D 2233 leaves (numeric plus boolean per group in the file; numeric alone reproduces the review 680 / 188 / 310 / 245 exactly), S 10 named sites + literals 1067 (bot 268, combat 239, nav 161, boss 125, town 95, leveler 82, resource 59, loot 38), L 562 = 13 dark + 18 by_design (31, as review) + 531 arm default pins (of 1485 arm overrides; review 522 of 1,445, drift since its snapshot). Settled: Town.ToTown = 29 (regex Town\\.ToTown\\b in internal/bot non-test, comments stripped; the 17 came from a regex with an opening paren, which misses 12 sites that pass the method as a value); BotDecidesGear = 20 (regex .(BotDecidesGear|botGear)() over internal and cmd non-test, func lines skipped; the bare BotDecidesGear() call gives 9 because town wraps it in botGear()). Not wired into check.sh (not in owns; proposed line: shared decisionbudget python3 -I tools/ci/decisionbudget.py plus selftest tools/ci/test_decisionbudget.py, in the dtbudget-gate card)."
evidence: "python3 -I tools/ci/test_decisionbudget.py OK (10 tests; a synthetic tree with one added knob row gives K 3 > baseline 2); python3 -I tools/ci/decisionbudget.py --write then no-arg run prints decisionbudget ok"
updated_date: '2027-01-01 23:06'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.1 (what counts) and 5.2 (baseline file). Prior cards: TASK-75254 lanedec-freeze (freeze, no check), TASK-76077 darkcap2 (owner-filtered dark cap), TASK-75413 alsomain; tools/ci/knobbudget.py is report-only and stays for its evidence-row half. This card makes the numbers, dtbudget-gate makes them fail. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One script generates tools/ci/decision-budget.json from fixed counting rules: K knob rows (KNOB_ROW pattern of tools/ci/knobbudget.py, baseline 553), D data leaves in the listed decision data files (profiles 680, other classdata 188, boss 310, decide 245, rest generated), S decision sites (name, regex, path globs, count per decision; per-package literal counts), L dark and by_design ledger rows plus arm overrides that pin the default (31 rows; 522 of 1,445)
- [x] #2 Each counting command is fixed in the file so two readers get one number; the two site counts the review could not reproduce are settled (Town.ToTown( 17 vs 29, BotDecidesGear() 11 vs 20) and the settled numbers are written into the baseline
- [x] #3 Test: a synthetic branch that adds one knob row moves K above baseline; before/after counts of all four counters recorded in the result
<!-- AC:END -->
