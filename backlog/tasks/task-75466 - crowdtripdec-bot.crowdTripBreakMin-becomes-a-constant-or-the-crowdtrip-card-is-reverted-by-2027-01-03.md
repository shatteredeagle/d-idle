---
id: TASK-75466
title: 'crowdtripdec: bot.crowdTripBreakMin becomes a constant or the crowdtrip card is reverted by 2027-01-03'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T23:13:00Z'
labels:
  - docs
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69251000
card: "crowdtripdec"
no_milestone: "owner freeze exemption of 2026-12-20; trigcheck TASK-75360 (weekly tick 2026-12-28)"
branch: agent/crowdtripdec
lane: next
due: 2027-01-03
verified: U
owns:
  - "docs/probes/postponed-triggers-2026-12-22.md"
exclusive: []
contracts: []
result: "card only: decision due 2026-12-28 tick, removal date 2027-01-03; nothing decided or built; not verified live"
partial: true
partial_reason: "decision card: waits for the 2026-12-28 weekly tick and the bot lane"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/postponed-triggers-2026-12-22.md (card trigcheck): the one knob the freeze exempted merged 2026-12-20 (git ef7de74410), so the 14-day removal date is 2027-01-03, not 2027-01-05. Decide at the 2026-12-28 weekly tick: make it a constant, or revert crowdtrip. Owner lane: bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 By 2027-01-03 bot.crowdTripBreakMin is a constant in code (the knob deleted) or the crowdtrip change (merge ef7de74410, 2026-12-20) is reverted; decision recorded on this card
<!-- AC:END -->
