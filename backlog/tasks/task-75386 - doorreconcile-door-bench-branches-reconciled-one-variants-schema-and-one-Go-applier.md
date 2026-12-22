---
id: TASK-75386
title: >-
  doorreconcile: door bench branches reconciled, one variants schema and one Go
  applier
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T15:39:00Z'
updated_date: '2026-12-22T17:41:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69229000
card: "doorreconcile"
no_milestone: "worker card"
branch: agent/doorreconcile
lane: next
verify: live
verified: U
result: "Merged doorbench-rows with stage+variants: one schema didle.doorbench.variants/1 and one applier (Go door-apply, called by doorbench.py). Runnable: baseline, fireball, nova (Sorceress only), potions-low, potions-high, merc-on, retreat-on, retreat-off, drink-early; blocked: merc-off, stage-line-35, stage-line-60. Offline only, not verified live."
evidence: "go test -p 1 ./internal/scenario ./cmd/d2scenario; tools/provingground/doorbench_test.sh; door-apply on every variant x both classes validates"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab runs the full door bench grid from the merged tree on the worker host (no scratch): tools/provingground/doorbench.sh batch over the runnable variants, both control keys"
owns:
  - "data/doorbench/variants.json"
  - "internal/scenario/doorbench.go"
  - "internal/scenario/doorbench_test.go"
  - "cmd/d2scenario/main.go"
  - "cmd/d2scenario/doorapply.go"
  - "cmd/d2scenario/doorapply_test.go"
  - "tools/provingground/doorbench.py"
  - "tools/provingground/doorbench_test.sh"
  - "internal/scenario/earned.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "tools/lanes/lanes.tsv"
  - "backlog/tasks/task-75374*"
  - "backlog/tasks/task-75379*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: agent/doorbench-rows and agent/doorbench-stage/variants defined two variants.json schemas and the driver never called the Go applier. Done when: merged tree has one schema and one applier.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one schema didle.doorbench.variants/1 (build, knobs, stage, blocked, seed_block, classes); every variant names the baseline seed block
- [x] #2 doorbench.py applies variants only through d2scenario door-apply (Go DoorVariants.Apply); no Python port
- [x] #3 go test internal/scenario cmd/d2scenario, doorbench_test.sh, vet, gofmt clean; every runnable variant validates for Sorceress and Paladin
- [ ] #4 Live check: lane-lab runs the full door bench grid from the merged tree on the worker host (no scratch): tools/provingground/doorbench.sh batch over the runnable variants, both control keys (live check)
<!-- AC:END -->
