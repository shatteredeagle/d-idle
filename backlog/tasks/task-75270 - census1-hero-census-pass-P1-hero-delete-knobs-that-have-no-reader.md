---
id: TASK-75270
title: 'census1-hero: census pass P1 (hero): delete knobs that have no reader'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T07:56:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75251
priority: medium
ordinal: 69155000
card: "census1-hero"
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
R3 section 5.1 card 15 and 4.1 item 8, hero half (Sonnet, M). Owner decision A1 (R3 section 8): dead levers only. Why: 575 knobs (docs/knobs.md) and E11 shows the growth; P1 deletes only knobs with no reader (evidence E11-knob-growth-d2d-sample.md, E3-levers.md). Metric: knob count in the hero knob files, printed before and after on the card (the 575 total may not rise). Nothing is deleted because it is unused in Act 1, nothing cold is deleted. Proof needs detpair (TASK-75251): compile, tests, commands-only pair identical. The bot half is a separate card in the bot lane. docs/knobs.md is generated and lives outside the hero lane: regenerate it per tools in the commons card or report the line (see owns note). Freeze text: removal only, no new knob; removal line: n/a, this card is the removal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Knobs in the hero tuning files with no reader are deleted; the before and after count is printed on the card
- [ ] #2 Compile, go test -p 1 of the touched packages, commands-only pair identical (detpair)
<!-- AC:END -->
