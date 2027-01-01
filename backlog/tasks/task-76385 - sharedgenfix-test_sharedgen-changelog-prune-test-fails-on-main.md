---
id: TASK-76385
title: 'sharedgenfix: test_sharedgen changelog-prune test fails on main'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T23:27:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: medium
ordinal: 69605000
card: "sharedgenfix"
serves: "infra"
no_milestone: "found by dtbudget-gate worker 2027-01-02"
branch: agent/sharedgenfix
lane: next
ship: on
evidence: python3 -I tools/sharedgen/test_sharedgen.py passes
verified: U
owns:
  - "tools/sharedgen/test_sharedgen.py"
  - "tools/sharedgen/sharedgen.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Pre-existing failure: tools/sharedgen/test_sharedgen.py test_changelog_prune_of_the_real_files_keeps_every_marker fails on the base (the dtbudget-gate worker reproduced it without its change, 2027-01-02). Normal priority.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 test_changelog_prune_of_the_real_files_keeps_every_marker passes on a clean checkout of main; cause written on the card (test data drift vs generator bug)
- [ ] #2 python3 -I tools/sharedgen/test_sharedgen.py all green; tools/preflight-local.sh clean
<!-- AC:END -->
