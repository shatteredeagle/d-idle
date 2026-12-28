---
id: TASK-76048
title: 'pricerule: record the ADR 0046 pricing rule (time to afford, 10 percent savings pot, hours per row)'
status: Done
assignee:
  - user
created_date: '2026-12-28T03:13:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69464000
card: "pricerule"
serves: "player:unlock ladder and metaprogression"
no_milestone: "owner decision record"
branch: agent/pricerule
lane: next
verified: U
result: "pricing rule recorded in docs/decisions.md; docs only, not verified live"
evidence: "git diff of docs/decisions.md on this branch; tools/preflight-local.sh clean"
allow-adr: true
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 03:14'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-27/28 (popups): buy rows are priced by time to afford. Gold buys are paid from a per-hero savings pot filled at 10 percent of the hero's gold income (the bot's upkeep stays protected first, ADR 0029 path); Ether prices are set later from measured Ether income. Hours to afford after a row opens: vault tidy 2, route picker 3, merc swap 5, auto-cube 8, rotations 12, auto-gamble 18, auto-imbue 24, auto-runewords 24 (about 430 gold per game hour saved: 900, 1300, 2200, 3400, 5200, 7800, 10300, 10300). Amends ADR 0046 item 2 (gold per hero via the ADR 0029 path now through a savings pot) and settles its parked price question for the gold side.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md carries the one-line entry
<!-- AC:END -->
