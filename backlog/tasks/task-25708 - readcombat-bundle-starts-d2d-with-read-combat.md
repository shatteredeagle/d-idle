---
id: TASK-25708
title: 'readcombat: bundle starts d2d with --read-combat'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T01:59:00Z'
labels:
  - bot
  - feature
milestone: m-15
dependencies: []
priority: medium
ordinal: 25607000
card: "readcombat"
branch: agent/readcombat
lane: next
verified: U
result: "bundle d2d args now end with --read-combat (reads only; V fork source: no state writes, allowed in measured runs, one atomic load per event, bounded 1024 ring); go test ./cmd/didlebundle ok; not run live."
owns:
  - "cmd/didlebundle"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Engine flags step 2. Reads only, ships ON.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D2DArgs includes --read-combat, tests and doc updated
<!-- AC:END -->
