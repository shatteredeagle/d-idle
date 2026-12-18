---
id: TASK-74987
title: 'pvpdeath: game.exe skips the death experience penalty when a player or player-owned monster kills; d2d still takes it (one claim, candidate pack)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-17T21:21:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68983000
card: "pvpdeath"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/pvpdeath
lane: later
verified: U
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
exclusive: []
contracts: []
updated_date: '2026-12-18 00:56'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: found by the Opus verifier of death-corpse-exp-r2 (0 of 2,000 probe cases told the corpse anything when the killer was a player or a player-owned monster). Source: docs/research/pr-death-corpse-verifier-r2.md and pack section 10.1 (agent/dcfix). Done when: pack on branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pack states the claim (killer is a player or a player-owned monster: no experience penalty in game.exe FUN_00535ab0, d2d takes experience and sets exp_lost), the chain tagged V/S/U, the differential plan, and the next missing proof
- [ ] #2 listed in docs/upstream/pack-inventory with its readiness; lab/emu card draft if a run is needed
<!-- AC:END -->
