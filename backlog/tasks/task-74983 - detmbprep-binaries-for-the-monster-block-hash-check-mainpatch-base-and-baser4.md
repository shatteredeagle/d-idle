---
id: TASK-74983
title: 'detmbprep: binaries for the monster-block hash check (main+patch base and base+r4)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T20:36:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 68982000
card: "detmbprep"
no_milestone: "owner order 2026-12-17"
branch: agent/detmb-prep
lane: now
verified: U
controls: TODO
owns:
  - "docs/probes/detmb-prep.md"
exclusive: []
contracts: []
result: "Both d2d binaries built (base 573 s, r4 511 s) from detmb-base and detmb-r4 on the private remote; built, not run, no game used."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prep for TASK-74979.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 both binaries built from branches that differ only by the r4 claim commits
<!-- AC:END -->
