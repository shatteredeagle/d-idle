---
id: TASK-75118
title: 'detdoc: docs/d2d-determinism.md follows the comparer and the state mask'
status: Done
assignee:
  - live-agent
created_date: '2026-12-19T17:03:00Z'
updated_date: '2026-12-19T18:26:00Z'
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
verified: offline
controls: "n/a: docs only"
result: "Closed 2026-12-20 (cleanup TASK-75229): docs-only change (comparer flags, exit 3); nothing to run. Original result: docs/d2d-determinism.md lists -min-checkpoints and exit 3 REFUSED, a prefix no longer counts as identical, and says -ignore state is not needed (sfx= and music_old= masked) and source 6 is stale. Docs only, not verified live."
evidence: "git diff docs/d2d-determinism.md; cmd/d2ddet/main.go read; cleanup 2026-12-20: docs/d2d-determinism.md present on origin/main (checked 2026-12-20); merge 586a472276 (agent/sctail)"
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
- [x] #1 line 25 lists the -min-checkpoints flag and exit code 3 (REFUSED); line 28 no longer says a prefix counts as identical
- [x] #2 the doc says -ignore state is no longer needed (only sfx= and music_old= are masked, per docs/probes/sr-state-tokens.md) and that source 6 (camera smoothing) is stale
<!-- AC:END -->
