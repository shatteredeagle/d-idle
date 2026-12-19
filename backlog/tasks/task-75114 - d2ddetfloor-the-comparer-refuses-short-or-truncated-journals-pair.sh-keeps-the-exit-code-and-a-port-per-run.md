---
id: TASK-75114
title: 'd2ddetfloor: the comparer refuses short or truncated journals; pair.sh keeps the exit code and a port per run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69043000
card: "d2ddetfloor"
branch: agent/scdetfloor
lane: next
verified: U
owns:
  - "cmd/d2ddet/main.go"
  - "cmd/d2ddet/main_test.go"
  - "tools/d2ddet/pair.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F5: cmd/d2ddet/main.go:144 prints IDENTICAL and exits 0 for prefix or empty journals; pair.sh:33 always logs exit 0 and has a fixed port.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tests for empty, prefix and below-floor journals: the comparer does not print IDENTICAL
- [ ] #2 pair.sh logs the runner's real exit code and gives each run its own port; a PAR=3 run of five completes
<!-- AC:END -->
