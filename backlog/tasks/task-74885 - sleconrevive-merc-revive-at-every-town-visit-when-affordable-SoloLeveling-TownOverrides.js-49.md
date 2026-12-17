---
id: TASK-74885
title: 'sleconrevive: merc revive at every town visit when affordable (SoloLeveling TownOverrides.js:49)'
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
ordinal: 68964000
card: "sleconrevive"
no_milestone: "owner priority 1 SL economy"
branch: agent/sleconrevive
lane: now
epic: epic-slecon
verified: U
partial: true
partial_reason: "card-only branch: the work is not started, this branch only files the card (owner priority 1, 2026-12-17)"
owns:
  - "internal/survival/revive.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 8; ours internal/survival/revive.go:43-78 (value model and caps). merc_left_dead was 83 to 126 lines per run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 revive happens every visit when gold covers it, before the potion kit; two-build test
<!-- AC:END -->
