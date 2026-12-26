---
id: TASK-75872
title: >-
  invwatch: a long virtual-time gap in the field is a Hard invariant, the
  invclock reset must not mute it
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T04:37:00Z'
updated_date: '2026-12-26T07:58:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69401000
card: "invwatch"
no_milestone: "reassess of invclock 75857 (lane-decomp ctrlsock-rootcause 2026-12-25)"
branch: agent/invwall
lane: next
verify: live
verified: offline
result: "merged, not verified live: new Hard row call-stall (600 s gap in the field, once per gap); invclock reset kept; no-state-read unchanged"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned arm where one call runs long in the field: the log carries the hard invariant with the gap, the arm goes RED; normal arms stay green"
started: 2026-12-25
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 -run Invariant ./internal/bot ok (TestInvariantCallStall, TestInvariantClockStepIsNotAStall)
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25 + lane-decomp final (doc ~/.cache/tick/ctrlsock-rootcause-2026-12-25.md): the SXPC6683 stall was a bot-side hot loop in d2dctl.approach (not a blocked socket); the virtual clock really ran 33383 s while the runner made thousands of 5 ms calls. invclock (57df358b94, merged #4357) restarts the since-timers on a tick gap > 30 s, which also silenced mode-no-exit, the signal that correctly fired; no-state-read is not Hard so the arm no longer goes RED. Reassess: keep the reset (timers are about ordinary time without progress) but add a Hard invariant for a long virtual gap in the field (threshold named as a constant with the reason, suggestion 600 s, the same as the card approachcap's cap sits well below). Card approachcap 75870 bounds the loop itself; this card keeps the symptom visible.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 invclock keeps restarting the since-timers across a clock step (no false mode-no-exit/xp-frozen), AND a virtual gap above 600 s between two ticks while the hero was in the field raises ONE Hard invariant hit naming the gap, state, step (the livelock symptom of SXPC6683: stuckFor 33382 s unnoticed); no-state-read (30 s, not Hard) stays as is
- [x] #2 Rig test: a 33383 s step in the field fires the Hard hit once; a 300 s gap in town or a 100 s gap in the field does not; two states/heroes; the invclock tests still pass
- [x] #3 go vet and go test -p 1 -run Invariant ./internal/bot pass; docs/invariants.md row needed? if yes STOP and name it
- [ ] #4 Live check: an Earned arm where one call runs long in the field: the log carries the hard invariant with the gap, the arm goes RED; normal arms stay green (live check)
<!-- AC:END -->
