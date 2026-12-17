---
id: TASK-74884
title: 'sleconportal: town tome before potions (SoloLeveling TownOverrides.js:358-362), no stuck-in-Tristram with no portal'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68963000
card: "sleconportal"
no_milestone: "owner priority 1 SL economy"
branch: agent/sleconportal
lane: now
epic: epic-slecon
verified: U
partial: true
partial_reason: "card-only branch: the work is not started, this branch only files the card (owner priority 1, 2026-12-17)"
owns:
  - "internal/town/acts.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 5; ours knobs.md:182,225 (potions first, tome from 450 gold). Find the real owning file under internal/town and widen owns with the coordinator's OK first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tome of town portal is bought before potions; a hero never stands in town without a portal when it can afford one; two-build test
<!-- AC:END -->
