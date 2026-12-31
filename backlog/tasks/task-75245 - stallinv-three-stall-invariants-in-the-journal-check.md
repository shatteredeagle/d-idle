---
id: TASK-75245
title: 'stallinv: three stall invariants in the journal check'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T01:38:00Z'
updated_date: '2026-12-21T05:27:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69136000
card: "stallinv"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/stallinv
lane: next
verified: offline
result: "merged, not verified live. Rows dead-no-respawn, verdict-no-action, no-state-read (constants, no knob) write a journal stall event with cause and step on the virtual clock. The RN6181 window replays (inline 4-row fixture) and fires no-state-read, count in Counters/panel; the other two are covered synthetically on Sorceress and Paladin facts."
evidence: "go test -count=1 -p 1 ./internal/bot (ok, on the worker host); TestInvariantReplayRN6181, TestInvariantDeadNoRespawn, TestInvariantVerdictNoAction, TestInvariantNoStateRead, TestInvTickWritesStallEvent; verified offline 2026-12-25 (verifysprint): go test -p 1 -run 'TestInvariantReplayRN6181|TestInvariantDeadNoRespawn|TestInvariantVerdictNoAction|TestInvariantNoStateRead|TestInvTickWritesStallEvent' ./internal/bot ok; merge 499088e2e1"
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 4, model Sonnet, size S. No dependency. Owner approved the NOW set 2026-12-20. Freeze rule 1 applies: no new knob. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Three journal invariants: hero dead with no respawn action for 60 virtual s; one safety verdict repeated 3 times with no executed action; more than 30 virtual s in the field with no state read. Each writes 'stall' with the step name. No new knob (constants)
- [x] #2 Fires on the recorded RN6181 window replayed through a rig; the count appears on the panel
<!-- AC:END -->
