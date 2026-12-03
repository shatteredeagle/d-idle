---
id: TASK-1153
title: >-
  bootpid: boot.pid guard survives container restart; flip waits for container
  ready
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T16:46:00Z'
updated_date: '2026-11-28T16:59:00Z'
labels:
  - container
  - bug
milestone: m-12
dependencies: []
priority: medium
ordinal: 545000
card: "bootpid"
lane: next
owns:
  - "cmd/didleboot"
  - "tools/flip"
exclusive: []
contracts: []
result: "boot.pid holds pid+start time, own ancestors and stale files ignored, removed on clean exit; flip waits for the container (240 s) before verify, write and restart, pending write retry idempotent. Offline tests only, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 otherShimRunning ignores a reused pid, ancestors, stale files; keeps real second shim guard
- [x] #2 flip verify/restore wait for container ready (bounded 240 s), pending write retry idempotent
<!-- AC:END -->
