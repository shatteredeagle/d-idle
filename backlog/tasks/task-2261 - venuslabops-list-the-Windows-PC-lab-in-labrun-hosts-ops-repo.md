---
id: TASK-2261
title: 'venuslabops: list the Windows PC lab in labrun hosts (ops repo)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
  - parked
dependencies: []
priority: low
ordinal: 760100
card: "venuslabops"
no_milestone: "ops request of 2026-12-05 (move lab work off the worker host)"
lane: parked
verified: U
owns:
  - "docs/research/venuslab-labrun-host-2026-12.md"
evidence: "none yet"
result: "none yet: follow-up of venuslab, owner or ops branch"
exclusive: []
contracts: []
controls: "not a measuring card; TODO before any run"
lane_note: "bclean-todo1 2026-12-20: parked. Follow-up of venuslab (2026-12-05); the Windows PC lab has had no d2lod run or tooling change since 2026-12-06 (last tools/labwin.sh commit 6515c43582, no probe since), and lab time goes to the earned runs on the existing hosts. Unpark when the owner or the coordinator brings the PC lab back into the night plan (question in docs/probes/backlog-cleanup-todo1-2026-12-20.md)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: tools/labwin.sh does its own mirror and detach because the PC is not a labrun host. Done when: either labrun hosts lists it (ops repo change, owner merges) or the doc says why not.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Decision recorded
<!-- AC:END -->
