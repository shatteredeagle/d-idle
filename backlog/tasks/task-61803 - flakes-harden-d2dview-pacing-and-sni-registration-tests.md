---
id: TASK-61803
title: 'flakes: harden d2dview pacing and sni registration tests'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T16:24:00Z'
labels:
  - bot
  - bug
milestone: m-16
dependencies: []
priority: medium
ordinal: 59504000
card: "flakes"
branch: agent/flakes
lane: next
verified: U
owns:
  - "cmd/d2dview/pacing_test.go"
  - "internal/dbusmini/sni/sni_test.go"
exclusive: []
contracts: []
result: "Both tests now end on event or frame count with a 20-30 s upper bound only. Under 16 busy loops on the test host, 20 runs each: pacing 10 of 20 failed before and 0 after, sni 4 of 20 before and 0 after. Follow-up (flakes2): the strict cadence check skipped in 20 of 20 loaded runs, so the pacing writer is now driven in lockstep with the client (waits for each frame): the strict check ran in 20 of 20 loaded and 20 of 20 idle runs, 0 skips, 0 failures; a stamp one step late fails it 3 of 3. Mutations (publish stamp off the draw grid; wrong registered name) still fail them. Not verified live (offline test change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPacingEndToEnd and TestRegistersAndReregisters stable under CPU load, each still fails on a mutation
<!-- AC:END -->
