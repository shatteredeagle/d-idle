---
id: TASK-75934
title: >-
  stallblock: manifest-level stall block (stall_v2, stall_lines, signals) turned
  into an env the runner reads
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T21:43:00Z'
updated_date: '2026-12-26T23:06:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69417000
card: "stallblock"
no_milestone: "owner 2026-12-26 stall v2 live via andyrecert"
branch: agent/stallblock
lane: next
verified: U
result: "Manifest key stall (v2, lines 10..300, signals xp|kills|gold|area, min_lines, wait_lines, silent_min) becomes D2SCEN_STALL_* env per arm only when present; runner env overrides the row when set. Not verified live."
evidence: "python3 -I tools/provingground/exp/exp_test.py; go test -p 1 ./cmd/d2scenario ./internal/scenario"
owns:
  - "tools/provingground/exp/manifest.py"
  - "tools/provingground/exp/launch.sh"
  - "tools/provingground/exp/exp_test.py"
  - "cmd/d2scenario/stall.go"
  - "cmd/d2scenario/stall_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Manifest key stall validated; env set only when present
- [x] #2 Runner reads D2SCEN_STALL_* over the row; unset unchanged
<!-- AC:END -->
