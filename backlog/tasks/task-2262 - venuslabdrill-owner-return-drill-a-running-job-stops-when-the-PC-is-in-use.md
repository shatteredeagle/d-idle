---
id: TASK-2262
title: 'venuslabdrill: owner-return drill, a running job stops when the PC is in use'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - ops
  - chore
  - lane-lab
  - parked
dependencies: []
priority: low
ordinal: 760200
card: "venuslabdrill"
no_milestone: "ops request of 2026-12-05 (move lab work off the worker host)"
lane: parked
verified: U
owns:
  - "docs/research/venuslab-guard-drill-2026-12.md"
evidence: "none yet"
result: "none yet: follow-up of venuslab"
exclusive: []
contracts: []
controls: "TODO: simulate the busy answer with a test copy of the guard before the run; no real game on the PC"
lane_note: "bclean-todo1 2026-12-20: parked. Follow-up of venuslab (2026-12-05); the Windows PC lab has had no d2lod run or tooling change since 2026-12-06 (last tools/labwin.sh commit 6515c43582, no probe since), and lab time goes to the earned runs on the existing hosts. Unpark when the owner or the coordinator brings the PC lab back into the night plan (question in docs/probes/backlog-cleanup-todo1-2026-12-20.md)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the watchdog stop was written but not exercised with a real busy answer. Done when: a job is stopped by a simulated owner activity and RUN.txt says stopped.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Drill run and recorded
<!-- AC:END -->
