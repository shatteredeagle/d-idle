---
id: TASK-76275
title: 'leavefall4: why crowd episodes stay 0.4-0.7 per vh (unit or behaviour), fix or written reason'
status: Verify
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
evidence: "zstdcat + python read of the three sorc-b bot logs; go test ./internal/combat ok"
result: "verdict: not the unit (episodes equal 30 s-gap lines; old pin raw lines are an upper bound of its episodes), not a repeated verdict: 39 episodes in 81 vh, all crowd-abandon with portal guard refusal and no step, 35 with an empty belt, so nothing to act with. Fix: drinkSkipReason names empty belt or cooldown before chose-crowd-first (115 of 165 lines in one arm were empty-belt mislabels), no behaviour change, no throttle. Gate counter change proposed in docs/leavefall4.md. Log read offline only; merged, not verified live; lab sorc-b re-read pending."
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
updated_date: '2027-01-01 16:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Verdict unit vs behaviour with numbers from the 3 sorc-b arm logs (virtual time)
- [x] #2 Every episode classified: no action and why (guard refusal, no step, potion ready or not)
- [x] #3 potion-not-drunk-for-crowd lines: root cause and fix or written reason
- [x] #4 Tests pass: go test -p 1 ./internal/combat (two builds)
- [x] #5 Lab re-read of a sorc-b group named (not run here)
- [ ] #6 Live check: lab sorc-b read (live check)
<!-- AC:END -->
