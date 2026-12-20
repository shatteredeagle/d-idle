---
id: TASK-75095
title: >-
  herostripfix: the act gate reasons test iterates the rows that still carry a
  level gate
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T22:00:00Z'
updated_date: '2026-12-19T01:53:00Z'
labels:
  - bot
  - bug
  - lane-api
milestone: m-22
dependencies: []
priority: high
ordinal: 69031000
card: "herostripfix"
branch: agent/herostripfix
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): test-data fix; the result said it was not run together with slecongate18 (75091): checked now on origin/main, which contains both: go test -count=1 -run TestActGateReasonsMatchTheBossLine ./internal/watch ok (2026-12-20, V). Original result: merged, not verified live; test data only. Verified: go test -count=1 -run TestActGateReasonsMatchTheBossLine ./internal/watch and go vet ./internal/watch pass on this branch (not merged with slecongate18; the gate check there is the combined run)"
evidence: "go test -count=1 -p 1 -run TestActGateReasonsMatchTheBossLine ./internal/watch: ok; go vet ./internal/watch: exit 0; not run with slecongate18 merged; cleanup 2026-12-20: go test -count=1 -p 1 -run TestActGateReasonsMatchTheBossLine ./internal/watch ok on origin/main bd986c0417; merge 6b57401e6b (agent/herostripfix)"
owns:
  - "internal/watch/herostrip_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot (slecongate18, TASK-75091, branch agent/slecongate18 tip d82ca824c): with the Paladin and Sorceress Andariel level gate at none (owner decision 2026-12-18), internal/watch/herostrip_test.go TestActGateReasonsMatchTheBossLine fails in the whole-repo gate ('caster: gate reasons map[gate_potions:...] no longer fit the page's reading'): a clvl 1 hero is no longer short of a level at those rows. Test-data fix only: iterate the rows that still carry a level gate: {summoner, necromancer} and {melee, barbarian} (level 18 and 16, unchanged), or drop the gate_level expectation for the paladin and sorceress rows and keep the gate_potions check; the producer's pin to the page's 'level N' reading stays through the necromancer row. No production change. Must queue together with or before slecongate18. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test iterates level-gated rows, passes with slecongate18 merged
<!-- AC:END -->
