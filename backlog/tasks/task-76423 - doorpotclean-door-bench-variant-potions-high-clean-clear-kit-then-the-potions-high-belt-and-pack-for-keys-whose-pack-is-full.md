---
id: TASK-76423
title: 'doorpotclean: door bench variant potions-high-clean (clear kit, then the potions-high belt and pack) for keys whose pack is full'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-02T17:03:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69612000
card: "doorpotclean"
serves: "evidence"
no_milestone: "lab experiment, coordinator 2027-01-02: supply vs damage (doorbarb5)"
branch: agent/doorpotclean
lane: now
verify: live
verify_by:
  - "unit-only"
verified: U
result: "potions-high-clean and strong-mace-clean added as data (clear_kit + the same belt/pack or two worn Morning Stars in ONE stage; mergeStage already allowed it and setup runs debug belt clear / clearinv before every give, so no code change); unit + doorbench_test.sh green; NOT verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "doorbench.sh plan --keys bar-earned-before-andariel-129567=Barbarian --variants potions-high-clean --seeds 2 lists 2 jobs; go test -p 1 ./internal/scenario passes; lane-lab runs the arm afterwards"
started: 2027-01-02
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
  - "internal/scenario/doorbench_test.go"
  - "internal/scenario/*.go"
  - "backlog/tasks/task-76421*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: potions-high (belt 4 hp5 + 4 mp5, pack 8 hp5 + 4 mp5) stages fine on key bar-earned-before-andariel-129566 but all 20 runs on keys -129567 and -129568 are VOID at setup: 'debug give mp5 pack: d2d: no room' (their packs are already fuller). Two stage variants cannot be combined (Apply refuses a second stage), so no-kit + potions-high is not possible. Fix: one variant that clears first. Evidence: ~/.cache/doorbench-barb5b/bar-earned-before-andariel-129567-potions-high-7500/run.log. Done when lane-lab can plan and run it on the three keys.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/doorbench/variants.json gets variant potions-high-clean: stage clear_kit true plus the same belt (4 hp5, 4 mp5) and pack (8 hp5, 4 mp5) as potions-high, seed_block baseline, note says bench-only CHEATED; potions-high itself unchanged
- [x] #2 Apply accepts the variant as ONE variant (clear_kit and belt/pack in the same stage); a test covers it; if the driver stages clear_kit after the gives, say so and fix the order so the clear comes first
- [x] #3 go test -p 1 ./internal/scenario and doorbench_test.sh green, gofmt
- [ ] #4 Live check: doorbench.sh plan --keys bar-earned-before-andariel-129567=Barbarian --variants potions-high-clean --seeds 2 lists 2 jobs; go test -p 1 ./internal/scenario passes; lane-lab runs the arm afterwards (live check)
<!-- AC:END -->
