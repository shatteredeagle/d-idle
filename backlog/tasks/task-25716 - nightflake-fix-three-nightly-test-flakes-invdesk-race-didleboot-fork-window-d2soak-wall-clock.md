---
id: TASK-25716
title: 'nightflake: fix three nightly test flakes (invdesk race, didleboot fork window, d2soak wall clock)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T04:51:00Z'
labels:
  - bot
  - bug
milestone: m-23
dependencies: []
priority: medium
ordinal: 25611000
card: "nightflake"
branch: agent/nightlytriage
lane: next
verified: U
owns:
  - "internal/invdesk/capflap_test.go"
  - "cmd/didleboot/dev_test.go"
  - "cmd/d2soak/zz_e2e_telemetry_test.go"
exclusive: []
contracts: []
result: "Three test-side flakes of the 2026-12-08 nightly fixed (invdesk test raced its own background read, didleboot test read a pre-exec child cmdline, d2soak had a 20 s wall-clock ceiling); not verified live (offline tests only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 invdesk cap test waits for the background read
- [x] #2 didleboot shim-guard test waits for exec
- [x] #3 d2soak 24h log test has no wall-clock ceiling
<!-- AC:END -->
