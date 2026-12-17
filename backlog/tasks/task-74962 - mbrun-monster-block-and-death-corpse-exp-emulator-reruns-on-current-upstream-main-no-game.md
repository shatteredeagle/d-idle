---
id: TASK-74962
title: 'mbrun: monster-block and death-corpse-exp emulator reruns on current upstream main (no game)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T16:45:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68968000
card: "mbrun"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbrun
lane: now
verified: U
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/research/pr-death-corpse-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode; goal is monster-block at PROOF: complete. Done when: packs updated from real runs; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 monsterblock-rebase: P07 rebased on current upstream main in the fork checkout (private remote, same day), differential re-run in the emulator, counts and mutants m1..m19 recorded in the pack; PROOF line updated honestly
- [ ] #2 deathcorpse-rebase and monsterblock-look recorded the same way; every number from a run, with the command
<!-- AC:END -->
