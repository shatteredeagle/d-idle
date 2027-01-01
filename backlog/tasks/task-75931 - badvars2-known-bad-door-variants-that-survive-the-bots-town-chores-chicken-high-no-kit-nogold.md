---
id: TASK-75931
title: >-
  badvars2: known-bad door variants that survive the bot's town chores
  (chicken-high, no-kit-nogold)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T21:09:00Z'
updated_date: '2026-12-26T23:17:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69417000
card: "badvars2"
no_milestone: "lab trust test (b) discrimination, owner 2026-12-26"
branch: agent/badvars2
lane: next
verified: U
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
  - "internal/scenario"
result: "Added chicken-high (combat.chickenPct 45, knob max; range 10-45) and no-kit-nogold (clear_kit + new stage op clear_gold: debug stat 14 0 / 15 0). Offline only, not verified live: whether stat 14/15 write of 0 sticks is U."
evidence: "bash tools/provingground/doorbench_test.sh; go test -p 1 ./internal/scenario ./cmd/d2scenario"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
no-kit/half-life/potions-low do not hurt the Sorceress because town chores undo the stage; add variants the chores cannot undo
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variants chicken-high and no-kit-nogold in variants.json
- [x] #2 doorbench_test.sh and scenario tests pass
<!-- AC:END -->
