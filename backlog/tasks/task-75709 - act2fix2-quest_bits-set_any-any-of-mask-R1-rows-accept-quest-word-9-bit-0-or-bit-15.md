---
id: TASK-75709
title: >-
  act2fix2: quest_bits set_any (any-of mask), R1 rows accept quest word 9 bit 0
  or bit 15
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T20:21:00Z'
updated_date: '2026-12-23T20:49:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69344000
card: "act2fix2"
no_milestone: "fix of act2fix1 assert"
branch: agent/act2fix2
lane: next
verify: live
verified: offline
result: quest_bits gets set_any (at least one bit of the mask; Validate, Evaluate, Want text, TargetsDone); the 3 act2verify r1 rows assert record 9 set_any 0x8001 (bit 0 or bit 15 = Interpret's done; 6700 read 0x803e). boss_killed Radament kept. Merged, not verified live
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Rerun act2v.paladin.r1.from-earned-save seed 6700 judgement: word 0x803e now GREEN on quest_bits"
started: 2026-12-23
owns:
  - "internal/scenario/state.go"
  - "internal/scenario/official.go"
  - "internal/scenario/scenario_test.go"
  - "tools/provingground/scenarios/act2verify.json"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate ok 441; CI-env go test -p 1 ./internal/scenario ./cmd/d2scenario ok incl. TestQuestBitsSetAny; setup-golden ok; effcfg 91c76e41246d = origin/main gates.json
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 quest_bits set_any added with unit test (0x203d, 0x803e green; 0x2022, 0 red)
- [x] #2 three r1 rows use set_any 0x8001
- [x] #3 validate, scenario tests, setup golden, effcfg hash unchanged
- [ ] #4 Live check: Rerun act2v.paladin.r1.from-earned-save seed 6700 judgement: word 0x803e now GREEN on quest_bits (live check)
<!-- AC:END -->
