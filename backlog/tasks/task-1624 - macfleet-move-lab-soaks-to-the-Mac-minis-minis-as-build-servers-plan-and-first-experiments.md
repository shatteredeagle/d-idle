---
id: TASK-1624
title: 'macfleet: move lab soaks to the Mac minis, minis as build servers (plan and first experiments)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-04T16:20:00Z'
labels:
  - ops
  - research
dependencies: []
priority: medium
ordinal: 734000
card: "macfleet"
no_milestone: "owner request 2026-12-04, one-off research"
branch: agent/macfleet
lane: next
verified: U
owns:
  - "docs/research/mac-lab-fleet-2026-12-04.md"
  - "tools/macshims/flock/main.go"
  - "tools/macshims/setsid/main.go"
  - "tools/macshims/agentrun-mac.sh"
  - "tools/macshims/d2dslot-bash32.patch.txt"
  - "tools/macshims/mac-engine-deps.sh"
  - "tools/macshims/mac-engine-build.sh"
  - "tools/macshims/mac-pg-slot-trial.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner goal 2026-12-04. Done when the plan doc exists, the lab engine CI result is recorded and the shims are tested on a mini.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Feasibility with evidence: Proving Ground Linux-only list, lab engine macOS CI, Go on both minis, what the minis cannot build
- [ ] #2 Plan doc with phases P0 to P4, ops patch, owner decision list
- [ ] #3 One accelerated slot trial on the M4 compared with the worker host (live; may stay unticked)
<!-- AC:END -->
