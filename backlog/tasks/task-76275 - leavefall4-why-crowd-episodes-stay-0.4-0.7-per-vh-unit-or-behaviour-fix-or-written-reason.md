---
id: TASK-76275
title: 'leavefall4: why crowd episodes stay 0.4-0.7 per vh (unit or behaviour), fix or written reason'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T10:07:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69558000
card: "leavefall4"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 2"
branch: agent/leavefall4
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab sorc-b read"
started: 2027-01-01
owns:
  - "internal/combat/safety.go"
  - "internal/combat/crowd.go"
  - "internal/combat/fighter.go"
  - "internal/combat/crowd_test.go"
  - "internal/combat/leavefalllog_test.go"
  - "docs/leavefall4.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Verdict unit vs behaviour with numbers from the 3 sorc-b arm logs (virtual time)
- [ ] #2 Every episode classified: no action and why (guard refusal, no step, potion ready or not)
- [ ] #3 potion-not-drunk-for-crowd lines: root cause and fix or written reason
- [ ] #4 Tests pass: go test -p 1 ./internal/combat (two builds)
- [ ] #5 Lab re-read of a sorc-b group named (not run here)
- [ ] #6 Live check: lab sorc-b read (live check)
<!-- AC:END -->
