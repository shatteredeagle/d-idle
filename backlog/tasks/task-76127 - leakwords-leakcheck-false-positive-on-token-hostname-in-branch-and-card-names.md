---
id: TASK-76127
title: 'leakwords: leakcheck false positive on a private host-name token in branch and card names'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:39:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: low
ordinal: 69506000
card: "leakwords"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: later
verified: U
owns:
  - "cmd/leakcheck/main.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): leakcheck flags a private host-name token inside harmless names such as 'et(host name)ill' (ether+drill). Fix: either allowlist such words (ether*/etherlive style) in cmd/leakcheck or document the naming rule in docs/process/public-split.md and new_task.py. Done proves: a branch named agent/et(host name)ill passes leakcheck, or the rule is documented and enforced at card creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 leakcheck no longer flags et(host name)ill-style names, or the naming rule is documented and warned at card creation
- [ ] #2 Test covers the case
<!-- AC:END -->
