---
id: TASK-75131
title: 'dxpausemenu: the player''s Pause through the game menu'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:10:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-8
dependencies: []
priority: medium
ordinal: 69058000
card: "dxpausemenu"
branch: agent/dxpausemenu
lane: next
verified: U
owns:
  - "internal/d2denv/freeze.go"
  - "internal/d2denv/freeze_test.go"
  - "docs/pause.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 14, NOW, 4 h plus one live check. Decision D5 (move Pause to the game menu) is recommended yes after this probe; the card is the probe and keeps the fallback, so it changes nothing by default beyond the order in CanFreeze. ship: on with the fallback. Off-switch: the mode order in CanFreeze. Build-specific: none. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a second freezer mode opens the game menu through the input path and confirms the pause by two clock reads a wall second apart showing no game time passed; resume closes it and confirms time moves
- [ ] #2 CanFreeze picks the menu mode when its probe passes, else today's lockstep on/off, else no button; the choice is logged once
- [ ] #3 unit tests with the fake client for both modes and for a menu that does not pause (hosted game)
- [ ] #4 live box (may stay unticked): in a real-time headless d2d the socket answers, the frame feed keeps its last frame and ten minutes of pause resume cleanly
- [ ] #5 docs/pause.md says which mode is used and why
<!-- AC:END -->
