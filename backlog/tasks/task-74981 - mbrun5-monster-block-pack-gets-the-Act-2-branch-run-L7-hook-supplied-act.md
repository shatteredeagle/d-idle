---
id: TASK-74981
title: 'mbrun5: monster-block pack gets the Act 2 branch run (L7, hook-supplied act)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T20:27:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68982000
card: "mbrun5"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbrun5
lane: now
verified: U
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: contract; closes L7 up to the stated caveat. Done when: pack updated; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pack records the L7 run: game.exe's Act 2 branch (FUN_006427f0 hooked to return 1), 2,469 cases 0 differ, hook reached 1,546 times, control 0, negative control 24, caveat that the act index is the only act-dependent read (I)
- [ ] #2 Act 2 bring-up fault (mb_act2.py 41, emu fault at 0067c581) and a lab/emu card draft for the real level-41 run recorded; still-open list updated
<!-- AC:END -->
