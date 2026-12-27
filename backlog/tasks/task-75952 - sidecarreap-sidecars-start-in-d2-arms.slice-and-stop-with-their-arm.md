---
id: TASK-75952
title: 'sidecarreap: sidecars start in d2-arms.slice and stop with their arm'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T04:08:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69431000
card: "sidecarreap"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26k
lane: next
verified: U
partial: true
partial_reason: "card only, work not started"
result: "not started: card only"
owns:
  - "tools/provingground/sidecar/start.sh"
  - "tools/provingground/sidecar/wire.sh"
  - "tools/provingground/sidecar/test_sidecar.py"
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
  - "tools/provingground/exp/launch.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found 2026-12-26 by lane-ops cgroup check and lane-lab: the pprof sidecars of the mn7 arms 129340/129341 (agentrun sidecar-level.fresh-andariel-sorc-b-*, nice 19, ttl 40000) were in app.slice (hc-hold scope) and outlived their arms by about 5 h after STOP-ENFORCED at minute 600. Same leak family as the 3200-sidecar incident of 2026-12-26 morning, so keep the test's process-count guard. owns widened to the files above (start.sh/wire.sh start the sidecar, andyrecert.sh line 204 wires it, launch.sh moves on after an arm stops); coordinator approved the widening.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 sidecars start through cpureserve.sh run arms so they land in d2-arms.slice (cat /proc/<pid>/cgroup)
- [ ] #2 a stopped arm (STOP-ENFORCED, CAPPED, RED-stalled, SIGTERM) stops its sidecar by exact registered name via tools/agentreap.sh before launch.sh moves on; test with a fake sidecar and a process-count guard
<!-- AC:END -->
