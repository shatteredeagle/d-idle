---
id: TASK-5600
title: 'questgatefix: quest board gates match the game (rite_of_passage, terrors_end, seven_tombs)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T05:55:00Z'
updated_date: '2026-12-07T05:55:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 5600000
card: "questgatefix"
no_milestone: "follows questgates evidence"
branch: agent/questgatefix
lane: next
verified: offline
owns:
  - "data/questboard/act2.json"
  - "data/questboard/act4.json"
  - "data/questboard/act5.json"
  - "internal/questboard/gatefix_test.go"
  - "internal/questboard/chunks_test.go"
  - "internal/questboard/placefix_test.go"
  - "internal/questboard/state_test.go"
  - "internal/watch/testdata/quests/"
  - "docs/act4.md"
  - "docs/progression/quests.md"
evidence: "go vet and go test -p 1 internal/questboard, quest, task, watch ok on the worker host at nice 19 | 2026-12-24 verifybatch1, tip 8c98abb7e5: the worker host via labrun -- nice -n 19 go test -p 1 ./internal/questboard ./internal/quest ./internal/task: ok questboard 9.3s, quest 0.2s, task 6.2s on the worker host (the other lab box was saturated, load 55 to 84); python3 -I tools/backlog/check.py 0 findings; data-only chain fix with no live_check, nothing behavioural left to run"
result: "rite_of_passage requires siege_harrogath (Betrayal now optional), terrors_end requires guardian, seven_tombs softAfter summoner; test on the chain, 8 watch goldens regenerated, docs notes. Offline only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the game offers Rite of Passage without Betrayal and Terror's End after the Guardian (V Blizzard Given-by lines). Done when: the board data and tests say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Board gates changed as data, chain tests pass, goldens updated
- [x] #2 Docs updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): the worker host via labrun -- nice -n 19 go test -p 1 ./internal/questboard ./internal/quest ./internal/task: ok questboard 9.3s, quest 0.2s, task 6.2s on the worker host (the other lab box was saturated, load 55 to 84); python3 -I tools/backlog/check.py 0 findings; data-only chain fix with no live_check, nothing behavioural left to run
