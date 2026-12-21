---
id: TASK-75191
title: 'act2thawing: Duriel Thawing prep, buy 8 at the town trip and drink at the lair door (SoloLeveling does)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: high
ordinal: 69105000
card: "act2thawing"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/boss ./internal/supply; live: log lines 'shop: Thawing' and the drink line before the Duriel fight"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/cure.go"
  - "internal/supply/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-code-vs-sololeveling-2026-12-20.md section 7 and card 3, docs/probes/paladin-act2-build-gates-2026-12-20.md D7 (V: SoloLeveling buys 8 Thawing and drinks before the fight; ours has a disabled stub in the Duriel encounter row and no purchase). Data first: one encounter row plus one supply line, class independent (cold is the Paladin's Duriel risk, every class gains). Align with SoloLeveling; if the buy is dropped later it needs a measured failure.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: the Duriel encounter row is enabled and names the Thawing line; the supply profile buys 8 before the Duriel door when gold allows, fewer when not
- [ ] #2 Unit: the door step drinks one Thawing when the hero has none active; no drink when already active. Two-build test: the rule is read as data and asserted on the Paladin and on one other build (the Sorceress sololeveling_sorceress_start), no class check in Go.
- [ ] #3 LIVE (U): earned or lab Duriel entry logs 'buy Thawing 8' and 'drink Thawing' before the fight
<!-- AC:END -->
