---
id: TASK-76241
title: 'corpsed2or: emulator oracle for the corpse 75 percent step (gen/game/d2d)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T18:49:00Z'
labels:
  - d2d
  - oracle
  - lane-lab
dependencies: []
priority: low
ordinal: 69549000
card: "corpsed2or"
serves: "upstream"
no_milestone: "oracle for decomp card corpsed2"
branch: agent/corpsed2or
lane: next
verified: U
result: "oracle file moved from card corpsed2 (one lane per card); its seed 1 and 7 runs (240,000 cases) are in docs/research/death-corpse-d2-trace.md on agent/corpsed2. Not verified live."
evidence: "tools/emu/cd2_corpse_step.py gen/game/d2d, seeds 1 and 7"
owns:
  - "tools/emu/cd2_corpse_step.py"
exclusive: []
contracts: []
updated_date: '2026-12-31 20:20'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Split from corpsed2 (one lane per card). Docs-only decomp card corpsed2 cites this file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 oracle runs gen/game/d2d for seeds 1 and 7 as cited in docs/research/death-corpse-d2-trace.md
<!-- AC:END -->
