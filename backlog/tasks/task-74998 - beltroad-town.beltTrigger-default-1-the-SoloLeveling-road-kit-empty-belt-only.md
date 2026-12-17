---
id: TASK-74998
title: 'beltroad: town.beltTrigger default 1, the SoloLeveling road kit (empty belt only)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T23:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68988000
card: "beltroad"
no_milestone: "owner priority 1 SL economy"
branch: agent/beltroad
lane: next
epic: epic-slecon
verified: U
owns:
  - "internal/env/tuning_town.go"
  - "internal/env/belttrigger_test.go"
  - "data/darklaunch/town.beltTrigger.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 town.beltTrigger defaults to 1 (road kit counts off, SL empty-belt trip); mercReserve unchanged per card 74885
<!-- AC:END -->
