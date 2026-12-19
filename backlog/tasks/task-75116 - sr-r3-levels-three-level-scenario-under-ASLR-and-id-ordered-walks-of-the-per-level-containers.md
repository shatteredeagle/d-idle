---
id: TASK-75116
title: 'sr-r3-levels: three-level scenario under ASLR and id-ordered walks of the per-level containers'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-19T16:35:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69045000
card: "srr3levels"
branch: agent/srr3levels
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/sr-r3-levels.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F3: plan risk R3 untested; no proof run had more than two levels. Fork work; this repo owns only the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a scenario with three outdoor levels holding live rooms at once: 20 runs, one hash
- [ ] #2 the pointer-keyed loops (gamedata.cpp:871, :886, objgroups.cpp:1432, world/objects.cpp:797) iterate in level-id order, with a mutation or order test named
- [ ] #3 fork commit pushed to the fork's private remote the same day, cited by sha
<!-- AC:END -->
