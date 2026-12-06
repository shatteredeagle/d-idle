---
id: TASK-2473
title: 'amazonfull: Amazon gear tiers, seeds, Andariel arena cells'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-06T13:05:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 2452000
card: "amazonfull"
no_milestone: "owner decision 2026-12-05: Amazon follows the Barbarian"
branch: agent/amazon
lane: next
verified: U
controls: TODO
owns:
  - "data/gearTiers/amazon.json"
  - "internal/scenario/geartier_amazon_test.go"
  - "data/seeds/heldout.d/amazon.json"
  - "docs/probes/amazon-andariel-2026-12-06.md"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/seed_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Amazon is the next class after the Barbarian. Done when: one default Normal bow build is audited, fixed kit tiers exist as data, and the Andariel kill rate is measured; a gate row is proposed, not written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Amazon gear tiers (data) with a two-class test
- [ ] #2 Andariel from town measured at clvl 18 and 22, 8 registered seeds per cell, A/A control, writes after start 0
<!-- AC:END -->
