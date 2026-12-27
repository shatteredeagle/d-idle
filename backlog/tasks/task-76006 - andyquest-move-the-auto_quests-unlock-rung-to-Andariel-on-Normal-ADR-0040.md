---
id: TASK-76006
title: 'andyquest: move the auto_quests unlock rung to Andariel on Normal (ADR 0040)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-27T20:59:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 69448000
card: "andyquest"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/andyquest
lane: next
verified: U
owns:
  - "data/unlocks/automations.json"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner accepted ADR 0040: quest auto-start unlocks at the Andariel kill on Normal (account scope: the same feat on 3 heroes). Data only, no Go literal. Player outcome: a player who kills Andariel stops tapping Start for every quest. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 data/unlocks/automations.json row auto_quests uses Andariel on Normal; docs/automation-unlocks.md and release/features.json text match; tests pass
<!-- AC:END -->
