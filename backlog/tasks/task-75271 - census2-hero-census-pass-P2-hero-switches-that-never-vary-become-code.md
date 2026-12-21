---
id: TASK-75271
title: 'census2-hero: census pass P2 (hero): switches that never vary become code'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T07:57:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75270
priority: medium
ordinal: 69156000
card: "census2-hero"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/board-1221a
lane: next
ship: on
evidence: go build ./... && go test -p 1 ./internal/combat ./internal/env
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "not started: card only"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_resource.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 15 and 4.1 item 8, hero half (Sonnet, M). Owner decision A1: dead levers only, graduated switches (never varying) and duplicates, nothing deleted for being cold. Why: switches whose default is on and that no preset, arm, mode row or handicap profile ever sets off are constants in effect (evidence E3-levers.md, E11-knob-growth-d2d-sample.md). Metric: knob count in the hero knob files before and after, printed on the card. Runs after census1-hero because both edit the same files. Proof needs detpair (TASK-75251). Freeze text: removal only, no new knob; removal line: n/a, this card is the removal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Switches in the hero tuning files whose default is on and that no preset, arm, mode row or handicap profile ever sets off become code; count printed on the card
- [ ] #2 Compile, tests, commands-only pair identical (detpair)
<!-- AC:END -->
