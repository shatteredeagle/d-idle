---
id: TASK-75242
title: 'crowdtrip: a crowd-abandon town trip that makes no progress is broken after N virtual minutes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T00:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69134000
card: "crowdtrip"
branch: agent/crowdtrip
lane: next
ship: on
evidence: "mode-no-exit episodes > 1216 s in state resupplying 'Going to town (crowd abandon)': RN6181 7764 virtual s, RG3-6198 6542 virtual s (castGuardMode 3), both arms had killed Andariel and turned RED"
result: "Not done: root cause of the silent stall not found offline (see the description notes); no code changed."
verified: U
owns:
  - "internal/bot/observe.go"
  - "internal/bot/loop.go"
  - "internal/env/tuning_bot.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Crowd-abandon town trip stalls 6500-7800 virtual s; the 240 s stuck watchdog for resupplying never fired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit (Sorceress and Paladin, fake clock): a crowd-abandon trip with the portal refused and no progress takes the breaker after the knob's minutes and not before
- [ ] #2 Progress inside the window resets it; knob 0 = today's behaviour
- [ ] #3 A test for the root cause of why stuckCheck did not fire (fails before the fix)
- [ ] #4 go vet and go test of internal/bot internal/combat internal/env; knobs.md, gates.json config hash, preflight clean
- [ ] #5 LIVE (lane-lab): zero mode-no-exit episodes over 1216 s in state resupplying in the next arm group
<!-- AC:END -->
