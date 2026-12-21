---
id: TASK-5700
title: 'sevenfix: restore seven_tombs requires summoner (revert the softening of questgatefix)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T06:30:00Z'
updated_date: '2026-12-07T06:30:00Z'
labels:
  - ops
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 5700000
card: "sevenfix"
no_milestone: "follows questgatefix"
branch: agent/sevenfix
lane: next
verified: offline
owns:
  - "data/questboard/act2.json"
  - "internal/questboard/placefix_test.go"
  - "internal/questboard/state_test.go"
  - "docs/act4.md"
  - "docs/research/quest-gates-vs-game-2026-12-07.md"
evidence: "go vet and go test -p 1 internal/questboard, quest, task, watch ok on the worker host at nice 19"
result: "seven_tombs requires summoner again (V lab 2026-11-23: the Canyon needs the Summoner's portal); the two correct questgatefix gates stay; docs note and evidence correction. Offline only, not verified live. Cleanup 2026-12-20: closed offline: a data requirement (seven_tombs requires summoner) with unit tests; Act 2 is not reached by earned runs, and the data was confirmed in the lab on 2026-11-23 (V in the result)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: questgatefix softened seven_tombs to softAfter summoner, but V lab 2026-11-23 shows no exit leads to the Canyon until the Summoner's portal exists. Done when: the board data, tests and docs say requires summoner again.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 seven_tombs requires summoner restored as data, tests pass, goldens unchanged by it
- [x] #2 Docs and the evidence record corrected
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
