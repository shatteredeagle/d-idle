---
id: TASK-75118
title: 'detdoc: docs/d2d-determinism.md follows the comparer and the state mask'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-19T17:03:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: low
ordinal: 69045000
card: "detdoc"
branch: agent/sctail
lane: next
verified: U
controls: TODO
owns:
  - "docs/d2d-determinism.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-ups from scdetfloor, scjournal and the Fable review.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 line 25 lists the -min-checkpoints flag and exit code 3 (REFUSED); line 28 no longer says a prefix counts as identical
- [ ] #2 the doc says -ignore state is no longer needed (only sfx= and music_old= are masked, per docs/probes/sr-state-tokens.md) and that source 6 (camera smoothing) is stale
<!-- AC:END -->
