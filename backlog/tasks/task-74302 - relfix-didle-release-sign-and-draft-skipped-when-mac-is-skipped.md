---
id: TASK-74302
title: 'relfix: didle-release sign and draft skipped when mac is skipped'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T05:47:00Z'
labels:
  - ops
  - bug
milestone: m-10
dependencies: []
priority: medium
ordinal: 68718000
card: "relfix"
branch: agent/relfix
lane: next
verified: U
owns:
  - ".github/workflows/didle-release.yml,tools/didle-gate-check_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sign and draft if: carry !cancelled() and needs result success
- [x] #2 gate-check test fails on the old file
<!-- AC:END -->
