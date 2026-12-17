---
id: TASK-74981
title: 'mbrun5: monster-block pack gets the Act 2 branch run (L7, hook-supplied act)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T20:27:00Z'
updated_date: '2026-12-17T20:40:00Z'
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
result: "V run in the emulator, no live game; docs only. Pack section 14.3: game.exe's Act 2 branch (FUN_00664860) run natively with the act index hooked to 1 (hook reached 1,546 times): 0 differing cases against the plain Act 1 run, and r4 equals it (2,469 cases, 0 differ); control 0; negative control (Act 2 table entry overwritten) 24 differ. Dead ends recorded (bring-up fault at 0x67c581, level 40 hang). Caveat tagged I: the act index supplied by a hook, not a real Act 2 level; lab card draft included. PROOF stays incomplete until the determinism hashes (detmb)."
evidence: "monster_block.py game with a scratch hook on FUN_006427f0 (script not in the repo), diff of the game outputs, monster_block.py compare; mb_act2.py 41 and 40 attempts; own disassembly of 0x664860..0x66490b; run on the worker host through the process wrapper at nice 19, one job"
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
- [x] #1 pack records the L7 run: game.exe's Act 2 branch (FUN_006427f0 hooked to return 1), 2,469 cases 0 differ, hook reached 1,546 times, control 0, negative control 24, caveat that the act index is the only act-dependent read (I)
- [x] #2 Act 2 bring-up fault (mb_act2.py 41, emu fault at 0067c581) and a lab/emu card draft for the real level-41 run recorded; still-open list updated
<!-- AC:END -->
