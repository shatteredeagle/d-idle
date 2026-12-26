---
id: TASK-75853
title: 'tslogescape: escBlocked on the minute line (Fighter counter wiring)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T00:17:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75814
priority: medium
ordinal: 69395000
card: "tslogescape"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/lanecards1225
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a lab arm minute line carries escBlocked=<n> with the n rising across a block"
started: 2026-12-25
owns:
  - "internal/bot/counters.go"
  - "internal/bot/minute_signals_test.go"
  - "cmd/d2bot/adapters.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of tslogminute 75814 (owner popup YES 2026-12-25, coordinator relay). Log only, no knob. Start only after escapetotal TASK-75850 (Fighter.EscapeBlockedTotal() int in internal/combat, hero lane) AND 75814 are on main: re-add the optional escapeCounter interface { EscapeBlockedTotal() int } and the 'escBlocked' kv in Runner.refusalKV (internal/bot/counters.go), the adapter forwarder in cmd/d2bot/adapters.go (fighterAdapter), and the escBlocked case in internal/bot/minute_signals_test.go (first 75814 commit had it: 9661a54198). The d2bot wiring test fails if the interface is asserted without the forwarder.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Minute line carries escBlocked=<n> (cumulative) when the Fighter has EscapeBlockedTotal(); absent otherwise
- [ ] #2 cmd/d2bot fighterAdapter forwards EscapeBlockedTotal; TestProductionTypesSatisfyTheRunnersOptionalInterfaces passes
- [ ] #3 go vet and go test -p 1 ./internal/bot ./cmd/d2bot pass
- [ ] #4 Live check: a lab arm minute line carries escBlocked=<n> with the n rising across a block (live check)
<!-- AC:END -->
