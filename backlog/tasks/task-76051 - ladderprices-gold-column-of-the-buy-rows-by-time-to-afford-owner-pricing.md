---
id: TASK-76051
title: 'ladderprices: gold column of the buy rows by time to afford (owner pricing)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T03:18:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69464000
card: "ladderprices"
serves: "player:unlock ladder"
branch: agent/ladderprices
lane: next
verified: U
partial: true
partial_reason: "card only: not started, filed in order"
result: "card only, nothing built; not verified live"
evidence: "coordinator brief 2026-12-27, owner pricing (pricerule #4545), ADR 0046"
owns:
  - "data/unlocks/automations.json"
  - "release/gates.json"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner pricing, coordinator 2026-12-27: hours to afford 2/3/5/8/12/18/24/24 at about 430 gold per game hour saved. Do after ladderspend (the Buy test reads the price from the catalog) is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 gold prices set: vault tidy 900, route picker 1300, merc swap 2200, auto-cube 3400, rotations 5200, auto-gamble 7800, auto-imbue 10300, auto-runewords 10300; Ether stays PLACEHOLDER and marked
- [ ] #2 effcfg --app hash checked before and after (prices are outside the hash: expected unmoved); if it moves, re-pin gates.json and ask lane-lab for the verdict (CFG alone)
<!-- AC:END -->
