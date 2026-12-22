---
id: TASK-62605
title: 'roamloop: sweepPass pending-reset spin and no-time guard'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T17:06:00Z'
updated_date: '2026-12-15T21:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 62601000
card: "roamloop"
branch: agent/roamloop
lane: next
verified: offline
evidence: "merged via queue #2938 (commit 9fa36a5, 2026-12-11); not verified live. Closed 2026-12-20 (backlog cleanup verify6): bot fix with a rig test red before and green after (loop guard); behaviour at play level is not claimed"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/bot/flail_test.go"
exclusive: []
contracts: []
result: "sweepPass waits a tick at the pending-farm-reset return and recovery drops pending; Run forces a tick after 200 acting steps at one game time. Rig test red before, green after. Not verified live. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: seed 6111 froze the lockstep clock for 5.4 h in a roam-done loop. Done when: guard and test in.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rig test red-before, green-after
- [x] #2 no-time loop guard in Run
<!-- AC:END -->
