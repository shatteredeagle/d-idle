---
id: TASK-74990
title: >-
  scenmb: scripted-scenario drafts (d2d.scenario/1) for the monster-block and
  death-corpse nothing-else-moved gate
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T21:33:00Z'
updated_date: '2026-12-17T21:49:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68984000
card: "scenmb"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/scenmb
lane: now
verified: U
result: "Drafts written in docs/probes/scenarios-monster-block-death-corpse.md: three monster-block files (affected rows, controls, bosses) and three death-corpse files, the expected comparison, the commands and the builds. Docs only; nothing built or run, so verified: U. Seven loader gaps (difficulty, unit ids, skill/equip ops, per-section digests and others) are named and tagged U."
evidence: "read-only git show and git grep on fork branch scenario-runner (tip 6bb50f0ab) and the sr-p0..p4 probe docs; no run"
owns:
  - "docs/probes/scenarios-monster-block-death-corpse.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: detmb same-binary pairs diverge (bot start-up or P0 merge), so the scripted scenario runner (fork branch scenario-runner, P4) is the alternative gate for 'nothing else moved'. Done when: drafts documented; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 monster-block scenario draft: JSON in format d2d.scenario/1 spawning the claim-affected monsters and a hero, a fixed command script, N ticks, and the expected comparison (same-binary pairs identical; base vs r4 equal up to the first claim-changed block roll)
- [x] #2 death-corpse scenario draft with exactly one hero death; both validated against the loader doc; what the runner must provide (verbs) listed as U where not read
<!-- AC:END -->
