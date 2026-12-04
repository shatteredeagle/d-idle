---
id: TASK-1609
title: >-
  runresults: results.json for externally stopped Proving Ground runs, seed
  register check in CI
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T04:26:00Z'
updated_date: '2026-12-04T05:25:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 731000
card: "runresults"
no_milestone: "tooling card on the splits initiative"
branch: agent/runresults
lane: next
verified: offline
evidence: "cmd/d2scenario/stop_test.go (real SIGTERM to a test subprocess), data/seeds/test_check.py"
result: "Verified offline, not live: an external stop of exec-one (SIGTERM, SIGINT, wall cap) now writes a BLOCKED result with reason, last split lines, virtual minutes and writes after start; a signal to run forwards SIGTERM and gives unstarted runs a BLOCKED row. data/seeds/check.py plus a test run in tools/ci/check.sh."
owns:
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/stop.go"
  - "cmd/d2scenario/stop_test.go"
  - "docs/splits.md"
  - "data/seeds/check.py"
  - "data/seeds/test_check.py"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a killed or capped Proving Ground run left no results.json row, so d2splits compare could not read it. Done when: every stop path writes a row; a malformed seed register fails CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 External stop (SIGTERM, SIGINT, wall cap) writes a BLOCKED results.json row with reason, last split lines, writes after start
- [x] #2 data/seeds/check.py and its test run in tools/ci/check.sh
<!-- AC:END -->
