---
id: TASK-74983
title: >-
  detmbprep: binaries for the monster-block hash check (main+patch base and
  base+r4)
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T20:36:00Z'
updated_date: '2026-12-17T21:07:00Z'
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
owns:
  - "docs/probes/detmb-prep.md"
exclusive: []
contracts: []
result: "Both d2d binaries built (base 573 s, r4 511 s) from detmb-base and detmb-r4 on the private remote; built, not run, no game used."
evidence: "cmake+ninja -j4 target d2d at nice 19 via agentrun in two worktrees; git diff detmb-base detmb-r4 --stat shows only the 8 r4 files; git ls-remote proof in docs/probes/detmb-prep.md"
controls: "n/a: build prep only, no run; docs/probes/detmb-prep.md lists the shas and flags"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prep for TASK-74979.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 both binaries built from branches that differ only by the r4 claim commits
<!-- AC:END -->
