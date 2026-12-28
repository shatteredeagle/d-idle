---
id: TASK-76096
title: 'evmatrix: evidence matrix floor of 2 classes and 3 seeds replaces the 2-of-3 flake rule (proposal)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T20:08:00Z'
labels:
  - docs
  - research
  - lane-lab
milestone: m-23
dependencies: []
priority: medium
ordinal: 69489000
card: "evmatrix"
serves: "evidence"
branch: agent/evmatrix
lane: next
verified: U
owns:
  - "docs/probes/evidence-matrix-floor-2026-12-28.md"
exclusive: []
contracts: []
result: "proposal written, read-only analysis, not verified live: fix10 text is not in the repo (only the audit index); the 2-of-3 lives as a smoke bar in heldout.json, GLOSSARY 321, variable-control.md line 22; floor rule, RED/VOID handling, file list and 7 open questions in the probe doc"
evidence: "git grep over docs, tools, data, release, ops repo; seedpool.py, run-labels.md, heldout.json read"
controls: "free: read-only analysis"
updated_date: '2026-12-28 20:12'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/evidence-matrix-floor-2026-12-28.md: where the 2-of-3 flake rule (r1128-06-fix10) lives today, the replacement rule (floor 2 classes x 3 seeds for evidence claims) consistent with the seed registry and the 8-of-10 release rule, the exact files and lines a card must change; owner-approved 2026-12-28 via the coordinator
<!-- AC:END -->
