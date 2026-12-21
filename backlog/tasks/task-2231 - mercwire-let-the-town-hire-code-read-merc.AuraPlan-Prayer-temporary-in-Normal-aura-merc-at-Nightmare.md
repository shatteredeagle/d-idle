---
id: TASK-2231
title: 'mercwire: let the town hire code read merc.AuraPlan (Prayer temporary in Normal, aura merc at Nightmare)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T20:36:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-15
dependencies:
  - TASK-75182
priority: low
ordinal: 2152000
card: "mercwire"
branch: agent/respecmerc
lane: later
verified: U
result: "follow-up wiring card, not started; the pure part is on cards 1905 and 1906; not verified live"
partial: true
partial_reason: "wiring not started, filed as a follow-up"
lane_note: "waits for act2merc (TASK-75182): its recommendation for the Act 2 hire of the earned Paladin (Normal rows are Prayer, Defiance, Blessed Aim) says whether this wiring is wanted as filed (backlog cleanup 2026-12-20)"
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
