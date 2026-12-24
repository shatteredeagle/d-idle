---
id: TASK-75459
title: 'tsd4: timedstate D4 cheap gate'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:45:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 69248000
card: "tsd4"
no_milestone: "decomp lane card"
branch: agent/tsd4
lane: next
verified: U
result: "D4 is a Taunt-only cell (Howl is not): 11,987 of 100,000 real-length sequences (20,000 of 20,000 Taunt-only) differ with D4 withheld, game side V run, d2d side transcribed; no PR candidate, park behind the R4 live drill; not verified live"
evidence: "tools/emu/tsd4_put.py mix 100000 20261102 and focus 20000 1; docs/research/timedstate-d4-gate.md; merge 6065b15625 of agent/tsd4 on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
owns:
  - "docs/research/timedstate-d4-gate.md"
  - "tools/emu/tsd4_put.py"
  - "tools/emu/tsd4_rows.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 real Taunt/Howl cells run
- [x] #2 game.exe Taunt end path read, verdict
<!-- AC:END -->
