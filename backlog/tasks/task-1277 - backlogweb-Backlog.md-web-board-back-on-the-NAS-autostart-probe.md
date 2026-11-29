---
id: TASK-1277
title: 'backlogweb: Backlog.md web board back on the NAS, autostart, probe'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:00Z'
updated_date: '2026-11-29T17:33:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 590000
card: "backlogweb"
branch: agent/backlogweb
lane: next
ship: on
evidence: curl of the board's /api/tasks returns 200 with the task count of main; POST returns 403
owns:
  - "docs/probes/backlog-web-2026-11-29.md"
exclusive: []
result: "Verified on the NAS and by curl from the dev box (no game): the existing read-only board container (backlog-board, Backlog.md 1.55.3) was down since the 2026-11-21 NAS reboot because it was not on autostart; started it (healthy), added it to the Docker autostart list. Serves main's head, 1218 of 1219 tasks and milestones, POST refused. TASK-393 is skipped by Backlog.md (duplicate result: key). Not build-specific. docs/probes/backlog-web-2026-11-29.md."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Board container running, healthy and on the NAS autostart list
- [x] #2 Board serves main's tasks and milestones on the LAN; writes refused
- [x] #3 Probe doc records the check and the TASK-393 parse skip
<!-- AC:END -->
