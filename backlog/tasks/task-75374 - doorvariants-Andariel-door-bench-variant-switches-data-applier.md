---
id: TASK-75374
title: 'doorvariants: Andariel door bench variant switches (data + applier)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:55:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69227000
card: "doorvariants"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/doorbench-variants
lane: next
verify: live
verified: offline
result: Door bench variants as data (data/doorbench/variants.json) plus Apply in internal/scenario/doorbench.go; build and knob variants run on the earned row; potion/merc stage variants are CHEATED bench-only and the from_save rule refuses them today; merc-off and stage-line variants are blocked (no op, no knob). Offline only, not verified live.
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "run the door bench rows per variant on the worker host (lane-lab): one earned snapshot, each variant, N seeds"
owns:
  - "internal/scenario/doorbench.go"
  - "internal/scenario/doorbench_test.go"
  - "data/doorbench/variants.json"
exclusive: []
contracts: []
evidence: "go test -p 1 ./internal/scenario ok; GOOS=windows go vet ./internal/scenario; merge d913387e4c of agent/doorbench-variants on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/doorbench/variants.json holds the five switch groups as data (variant -> build, knob overrides, stage writes)
- [x] #2 internal/scenario/doorbench.go applies a variant to a row, tested against two builds, refusing blocked variants by name
- [x] #3 gaps (stage line percent, merc off, from_save with stage writes) listed with the minimal patch
- [ ] #4 Live check: run the door bench rows per variant on the worker host (lane-lab): one earned snapshot, each variant, N seeds (live check)
<!-- AC:END -->
