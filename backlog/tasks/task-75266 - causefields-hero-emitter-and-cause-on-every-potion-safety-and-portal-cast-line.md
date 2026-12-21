---
id: TASK-75266
title: 'causefields-hero: emitter and cause on every potion, safety and portal cast line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T07:55:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69151000
card: "causefields-hero"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/board-1221a
lane: next
ship: on
evidence: go test -p 1 ./internal/combat
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "not started: card only"
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/safety.go"
  - "internal/combat/potioneffect.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 6 and 4.1 item 6 (Sonnet, S, no behaviour change). Why: E8, E9 and E12 each had to guess emitters from time proximity, and 25 percent of town trips never write a trip line (S E8; evidence E8-trips-scrolls.md, E9-emitters-arbiter.md). Metric: share of potion, safety and portal cast lines with an emitter (guard, fight, boss) and a cause: today unmeasured, target 100 percent. Seam: the bot half (causefields-bot, TASK-75246) depends on this card and lands after it. Freeze text: instrument only, no new knob, no decision changes; removal line: none needed because nothing is switchable; if the commands-only pair differs, revert.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every combat potion, safety decision and portal cast line carries emitter (guard, fight, boss) and cause
- [ ] #2 Unit test per emitter; no decision changes: commands-only pair identical
<!-- AC:END -->
