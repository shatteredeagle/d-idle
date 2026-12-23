---
id: TASK-75547
title: 'potiontier: the shop buys the best healing tier the vendor stocks'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T13:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69300000
card: "potiontier"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazoncards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run buys Light Healing or better once the vendor stocks it"
started: 2026-12-23
owns:
  - "internal/loot/potionplan.go"
  - "internal/loot/potionplan_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 3 (the shop bought only Minor Healing for a clvl 19 hero; check Light Healing at the vendor and belt use). Study first: vendor stock per act and level; owns is a first guess. Hero lane.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doc line or test says which tier the vendor stocks and why only Minor was bought
- [ ] #2 plan buys the highest useful tier; tests on two classes; hash effect stated
- [ ] #3 Live check: an earned Amazon run buys Light Healing or better once the vendor stocks it (live check)
<!-- AC:END -->
