---
id: TASK-75929
title: >-
  badvars: stronger known-bad door-bench variants (no-kit, half-life) for the
  discrimination test
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T19:33:00Z'
updated_date: '2026-12-26T20:58:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69416000
card: "badvars"
no_milestone: "lab trust test (b) discrimination, owner 2026-12-26"
branch: agent/badvars
lane: next
verified: U
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
  - "internal/scenario/doorbench.go"
  - "internal/scenario/doorbench_test.go"
  - "internal/scenario/earned.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
result: 'merged-ready, not verified live: stage ops clear_kit (new, belt clear + clearinv) and life_pct (debug hit); U: clearinv leaves worn gear alone'
evidence: 'bash tools/provingground/doorbench_test.sh; go test ./internal/scenario ./cmd/d2scenario'
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
pal door row kills 10/10 even with potions-low, so the control is too weak. no-kit (stage clear_kit) and half-life (stage life_pct 50).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variants no-kit and half-life in data/doorbench/variants.json
- [x] #2 plan lists 10 Paladin jobs per variant; door-apply shows the stage written (doorbench_test.sh)
<!-- AC:END -->
