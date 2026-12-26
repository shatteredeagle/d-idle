---
id: TASK-75854
title: 'tslogsoakparse: permanent ParseMinuteLines test on the extended minute line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T00:17:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75814
priority: low
ordinal: 69396000
card: "tslogsoakparse"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/lanecards1225
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: test only; go test ./cmd/d2soak is the proof"
started: 2026-12-25
owns:
  - "cmd/d2soak/minutelines_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of tslogminute 75814 (owner popup YES 2026-12-25: a small card owning cmd/d2soak/ is allowed). Test only, no knob, no production change. Line format: internal/bot/counters.go (weaponKV, refusalTally.minuteKV). Widen owns to other cmd/d2soak files only if a parser change is needed (then STOP and report).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A d2soak test feeds a minute line with weapon, ammo, refusedStep, refusedHold, refusedBy (and escBlocked) and asserts ParseMinuteLines still reads every key it read before
- [ ] #2 go vet and go test -p 1 ./cmd/d2soak pass
- [ ] #3 Live check: none: test only; go test ./cmd/d2soak is the proof (live check)
<!-- AC:END -->
