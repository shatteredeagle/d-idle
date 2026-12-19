---
id: TASK-75114
title: >-
  d2ddetfloor: the comparer refuses short or truncated journals; pair.sh keeps
  the exit code and a port per run
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
updated_date: '2026-12-19T16:57:00Z'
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
result: 'comparer exits 3 (REFUSED) for an empty journal, a strict prefix, or fewer equal checkpoints than -min-checkpoints (default 2); pair.sh logs the real exit code and gives run i the port 8480+i. Verified offline (unit tests; pair.sh PAR=3 of five with a fake runner: five distinct ports, exit 7 kept). Not run on the live d2d; docs/d2d-determinism.md line 28 still says a prefix counts as identical (not owned).'
evidence: 'go test -count=1 -p 1 ./cmd/d2ddet; fake-runner pair.sh run'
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
- [x] #1 tests for empty, prefix and below-floor journals: the comparer does not print IDENTICAL
- [x] #2 pair.sh logs the runner's real exit code and gives each run its own port; a PAR=3 run of five completes
<!-- AC:END -->
