---
id: TASK-76049
title: 'savingspot: per-hero savings pot filled from gold income, spendable only by automation buys (ADR 0046, owner pricing)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T03:17:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69464000
card: "savingspot"
serves: "player:unlock ladder"
branch: agent/savingspot
lane: next
verified: U
partial: true
partial_reason: "card only: not started, filed in order"
result: "card only, nothing built; not verified live"
evidence: "coordinator brief 2026-12-27, owner pricing (pricerule #4545), ADR 0046"
owns:
  - "internal/savingspot"
  - "docs/savings-pot.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision via the coordinator 2026-12-27 (pricerule #4545): gold buys come from a per-hero savings pot filled at 10 percent of gold income, upkeep protected first (ADR 0029 path). ladderpayer (TASK-76047) reads the pot; do ladderpayer after this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the bot sets aside a share of the hero's gold income (default 10 percent, a knob) into a per-hero pot after upkeep; ledgered, idempotent per income event, never in a measured run; only automation buys can spend it
- [ ] #2 the pot has a read for the Payer of ladderpayer (TASK-76047) and tests against two classes
<!-- AC:END -->
