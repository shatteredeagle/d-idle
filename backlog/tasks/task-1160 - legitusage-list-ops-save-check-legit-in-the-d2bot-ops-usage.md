---
id: TASK-1160
title: 'legitusage: list ops save check --legit in the d2bot ops usage'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T21:05:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - bot-fix
milestone: m-11
dependencies: []
priority: medium
ordinal: 549000
card: "legitusage"
lane: next
ship: on
evidence: d2bot ops usage text
owns:
  - "cmd/d2bot/opscmd.go"
  - "cmd/d2bot/opscmd_test.go"
exclusive: []
contracts: []
result: "d2bot ops usage lists save check --legit [--tables DIR]; TestOpsUsageListsLegit pins it. Offline."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 opsUsage lists save check --legit [--tables]
- [x] #2 a test pins it
<!-- AC:END -->
