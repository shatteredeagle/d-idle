---
id: TASK-75190
title: 'act2summfloor: fix the Summoner 28 versus Duriel 24 inversion and the stale ''optional'' tags in the Act 2 board'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T22:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies:
  - TASK-75189
priority: high
ordinal: 69104000
card: "act2summfloor"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/task ./internal/questboard (TestAct2SummonerBeforeDuriel); live: 'Quest: summoner' started below clvl 28 in an earned run"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "data/questboard/act2.json"
  - "internal/task/act2.go"
  - "internal/task/act2_campaign.go"
  - "internal/plandata/progression-normal.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-code-vs-sololeveling-2026-12-20.md section 6 and card 2, docs/probes/paladin-act2-code-2026-12-20.md card summ-floor-one (V: the chain demands clvl 28 for the Summoner, the prerequisite of Duriel, and clvl 24 for Duriel; SoloLeveling has no gate; our Summoner bare-spawn life is 82, V boss/act2.go comment). No measured failure of SoloLeveling behind the removed number. One owner for the number (reconcile 28/24/22), make the 'optional' and Skip: true text true (the Summoner is required for Duriel), and add a test that the board never drops summoner while seven_tombs is open. Depends on act2slfloors so the two do not edit the same golden at once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: the Summoner gate is not higher than the Duriel gate in act2.go, act2.json and progression-normal.json (one number, one owner)
- [ ] #2 Unit: the board never drops summoner while seven_tombs is open; no 'optional' tag on a chunk another chunk requires
- [ ] #3 Two-build test: Paladin and Sorceress Act2Order contain summoner before seven_tombs
- [ ] #4 LIVE (U): earned Act 2 run reaches the Summoner step without a level hold at clvl below 28 (log line names the step)
<!-- AC:END -->
