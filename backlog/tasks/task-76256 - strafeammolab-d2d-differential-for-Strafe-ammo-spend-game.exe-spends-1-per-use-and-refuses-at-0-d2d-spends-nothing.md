---
id: TASK-76256
title: 'strafeammolab: d2d differential for Strafe ammo spend (game.exe spends 1 per use and refuses at 0, d2d spends nothing)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T22:22:00Z'
labels:
  - d2d
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69553000
card: "strafeammolab"
serves: "upstream"
no_milestone: "decomp ammomulti TASK-76255 deviation D1; small clean upstream shape, below umblastlab"
branch: agent/coord-1231c
lane: later
verified: U
result: "card only: not started; not verified live"
partial: true
partial_reason: "card filed from decomp ammomulti; work not started"
owns:
  - "backlog/tasks/"
  - "tools/emu/sk_ammo.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp ammomulti (TASK-76255, docs/research/ammo-multishot-strafe-trace.md) read both sides: game.exe spends 1 ammo per Strafe use and refuses at 0; d2d needs_ammo is false for Strafe (missiles.cpp:460, 701-716, 810-816). Plan for sk_ammo.py is in the trace. Ranked behind umblastlab. Done when: differential run with numbers on the card; nothing posted upstream without the owner's go; upstream PR diff check (title-only so far) done first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2d-side differential of Strafe ammo spend and refusal at 0 ammo against game.exe (FUN_005dacd0 spend at 0x5dae1d); before-fix count above 0, after the fix candidate 0; local only
<!-- AC:END -->
