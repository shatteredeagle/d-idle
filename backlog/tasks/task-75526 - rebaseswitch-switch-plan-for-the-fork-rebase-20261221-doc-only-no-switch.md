---
id: TASK-75526
title: 'rebaseswitch: switch plan for the fork rebase 20261221 (doc only, no switch)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T09:29:00Z'
updated_date: '2026-12-23T09:51:00Z'
labels:
  - d2d
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69289000
card: "rebaseswitch"
no_milestone: "docs plan for an owner decision"
branch: agent/rebaseswitch
lane: next
verified: U
controls: "free: docs plan; cited runs are fork tests and Proving Ground mechanics runs (Unverified or CHEATED setup), not gate or baseline evidence"
owns:
  - "docs/probes/fork-rebase-20261221-switch.md"
exclusive: []
contracts: []
result: 'switch plan written (docs only, nothing switched); verified: wirecheck exit 0 on the existing rebase build, ctest and Proving Ground records cited from the tests doc; clean install and paired comparison not run'
evidence: 'tools/d2ddet/wirecheck.sh on the rebase build rc 0; ctest rerun 4 baseline fails only; pg vs pg-base red sets'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Doc only. Done when the plan is committed and queued; the owner decides the switch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 plan written with commands, rollback, paired comparison, owner asks
<!-- AC:END -->
