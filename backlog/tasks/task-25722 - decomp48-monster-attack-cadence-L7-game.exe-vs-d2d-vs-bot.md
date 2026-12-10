---
id: TASK-25722
title: 'decomp48: monster attack cadence L7, game.exe vs d2d vs bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T05:19:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - research
milestone: m-25
dependencies: []
priority: medium
ordinal: 25611000
card: "decomp48"
branch: agent/decomp48
lane: next
verified: U
result: "Strike tick equal (0 of 3,072 run cases); mode end one tick short in d2d for Skeleton at Normal and rate-modified swings (D1); no PR candidate; bot flat 1500 ms interval (B1). Not live."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp48-attack-cadence-trace.md"
  - "tools/emu/d48_cadence.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Act 1 attack action frame and mode length per family. Done when the trace is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with Q, D, B, drill recipe and matrix text
- [x] #2 d48_cadence.py differential run against game.exe
<!-- AC:END -->
