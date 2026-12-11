---
id: TASK-25719
title: >-
  decomp47: monster missile flight (L6) and hit recovery (L10), game.exe vs d2d
  vs bot
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T05:05:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - research
  - fidelity
milestone: m-25
dependencies: []
priority: medium
ordinal: 25611000
card: "decomp47"
branch: agent/decomp47
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp47-missile-flight-hitrecovery-trace.md"
  - "tools/emu/d47_life.py"
  - "tools/emu/d47_flinch.py"
exclusive: []
contracts: []
result: "L6 flight and L10 gate/length match game.exe by read and proof (aim, start, speed, hit test; 400 flights V run on the port; life ranges V run); one head deviation D1 (frozen monster flinches, V read, no differential); no PR candidate; not verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with Q, deviations, bot findings, recipe, matrix text
<!-- AC:END -->
