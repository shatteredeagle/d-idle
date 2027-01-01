---
id: TASK-76323
title: 'srdebuginv: inventory of devctl debug setters vs the 8 runner ops and of tests/*_d2d.py users (SR program)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:55:00Z'
labels:
  - d2d
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69478000
card: "srdebuginv"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srdebuginv
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/research/sr-debug-setter-inventory.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read-only inventory for his cleanup asks. Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md. Prior cards: pr4diff 75742, epic 74968.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Doc lists each debug setter, its runner equivalent or gap, which d2d py tests use it and whether they need the app tier, V-tagged from upstream main
- [ ] #2 Proposes the srdebugmove and srpymove PR batches with order
<!-- AC:END -->
