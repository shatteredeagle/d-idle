---
id: TASK-2231
title: 'mercwire: let the town hire code read merc.AuraPlan (Prayer temporary in Normal, aura merc at Nightmare)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T20:36:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-15
dependencies: []
priority: low
ordinal: 2152000
card: "mercwire"
branch: agent/respecmerc
lane: parked
verified: U
result: "follow-up wiring card, not started; the pure part is on cards 1905 and 1906; not verified live"
partial: true
partial_reason: "wiring not started, filed as a follow-up"
lane_note: "parked by backlog cleanup 2026-12-20: Act 2 merc hire wiring (Prayer in Normal, aura merc at Nightmare); the pure plan internal/merc/auraplan.go is merged (TASK-1906 Verify) but no hire code reads it; unfreeze when a class plays earned into Act 2 (owner order of work 2026-12-14: earned Act 2 once Act 1 reads 5 of 10)"
owns:
  - "internal/town/mercplan_wire.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 hire code calls merc.AuraPlan, Normal default unchanged unless the owner picks Prayer
<!-- AC:END -->
