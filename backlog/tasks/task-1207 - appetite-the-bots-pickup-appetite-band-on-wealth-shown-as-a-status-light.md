---
id: TASK-1207
title: 'appetite: the bot''s pickup appetite band on wealth, shown as a status light'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T05:12:00Z'
updated_date: '2026-11-29T05:44:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 569000
card: "appetite"
lane: next
ship: on
evidence: GET /api/appetite returns state hungry|sated; unit tests TestHysteresisNoFlipFlopAtTheEdge; no looter change
owns:
  - "internal/appetite/"
  - "internal/town/appetitecosts.go"
  - "internal/town/appetitecosts_test.go"
  - "internal/watch/appetite.go"
  - "internal/watch/appetite_test.go"
exclusive: []
result: "Appetite band (hungry/sated, hysteresis on stash gold minus upcoming costs and the bot reserve) computed and served at GET /api/appetite as a status light; looter unchanged; not wired in d2bot yet, not verified live."
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 5 of docs/design/vault-tabs-2026-11-28.md (v1 card 4 unchanged). Only computes and shows the band; the looter is unchanged (Porter cards 14/15 use it later). Done when the endpoint and tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/appetite: band state machine with hysteresis, wealth with the bot reserve, starting numbers as data tagged U
- [x] #2 internal/town: read-only cost getters (upcoming and cycle costs, reserve, wealth)
- [x] #3 GET /api/appetite status light, no number or control
- [x] #4 tests: hysteresis, wealth with reserve, two cost inputs
<!-- AC:END -->
