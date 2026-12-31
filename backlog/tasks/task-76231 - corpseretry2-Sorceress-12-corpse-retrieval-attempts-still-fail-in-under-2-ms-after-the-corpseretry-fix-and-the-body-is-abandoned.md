---
id: TASK-76231
title: 'corpseretry2: Sorceress 12 corpse retrieval attempts still fail in under 2 ms after the corpseretry fix and the body is abandoned'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T16:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69547000
card: "corpseretry2"
serves: "player:the hero fetches its body after dying in Stony Field"
no_milestone: "bug card from lab lane run, no initiative fits"
branch: agent/corpseretry2
lane: next
verified: U
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check: ~/.cache/tick/e3chain10.sh 'corpse.stonyfield.death-retrieve Sorceress 12' on 1b89a0689b (includes TASK-76215 and TASK-76207; CHEATED setup, mechanics only). Expected: corpse attempt retrieved=true. Got: died to Carver in Stony Field (area 4), corpse decision retrieve=true gearFirst=true lost=body armour, 'corpse: waypoint and walk instead of the town portal', then 'corpse attempt ok=false retrieved=false' within 1 ms on try 1 and 2 of 3, death line 'retrieval failed, abandoned'. Paladin 12 same row GREEN; Pal11 and Sor11 never died (void). Results: ~/.cache/andyrecert/exp-e3-rerun9-2026-12-31/corpse.stonyfield.death-retrieve-Sorceress-12 (bot.log lines 1094-1135). Frequency 1 of 1 on this commit. Suspected internal/bot/death.go (lane bot). Acceptance: same command passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 corpse.stonyfield.death-retrieve Sorceress 12 logs 'corpse attempt ... retrieved=true' on main
<!-- AC:END -->
