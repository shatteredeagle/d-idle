---
id: TASK-75268
title: 'manatripgate: mana trip fires on the SoloLeveling rule, old 60 gold gate deleted'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T07:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75247
priority: medium
ordinal: 69153000
card: "manatripgate"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/board-1221a
lane: next
ship: on
evidence: go test -p 1 ./internal/town
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "not started: card only"
owns:
  - "internal/town/chores.go"
  - "internal/town/chores_test.go"
  - "docs/contracts/town-basics.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 11 and 4.1 item 4 (Sonnet, S, behaviour). Why: our mana trip fires under 2 potions with a 60 gold gate (S E10; R2 read internal/town/chores.go:99-108), and 43 percent of scroll trips return less than a scroll (S E8; evidence E10-supply-sheet.md, E8-trips-scrolls.md). Owner rule: follow SoloLeveling unless proven bad. Metric: mana potions bought per virtual hour and share of trips that return less than a scroll (43 percent now), read on panel2. Needs panel2 (TASK-75247). Freeze rule (R3 5.5): no new knob; any knob this card adds needs a named failure, the panel metric it moves, and a removal date at most 14 days out (knob becomes a constant or the card is reverted). Behaviour card: one behaviour change per arm group, read on its own lightning group; until an earned reading it is merged, not verified live. Removal line: net minus one lever: the 60 gold gate is deleted in this card; no knob is added. Contract town-basics changes only if it names the rule (this card owns it).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The mana trip fires on SoloLeveling's three conditions (zero mana potions in the belt, purse above 500, a tome); the old 60 gold gate is deleted in the same card
- [ ] #2 Two-build unit test (Sorceress and one other class); town tests need the game tables on the worker host
- [ ] #3 Reading: R3 section 6.3 gate on one lightning group (live box)
<!-- AC:END -->
