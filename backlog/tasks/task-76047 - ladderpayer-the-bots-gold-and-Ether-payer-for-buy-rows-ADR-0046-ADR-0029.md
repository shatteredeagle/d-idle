---
id: TASK-76047
title: 'ladderpayer: the bot''s gold and Ether payer for buy rows (ADR 0046, ADR 0029)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T03:08:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69464000
card: "ladderpayer"
serves: "player:unlock ladder"
branch: agent/ladderpayer
lane: next
verified: U
partial: true
partial_reason: "card only: not started, filed in order after ladderspend"
result: "card only, nothing built; not verified live"
evidence: "coordinator brief 2026-12-27, ADR 0046"
owns:
  - "cmd/d2bot/automationpay.go"
  - "cmd/d2bot/automationpay_test.go"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Order: savingspot (TASK-76049) first; the gold Payer reads the savings pot, not the stash gold directly (owner pricing, 2026-12-27).
Split from ladderspend (coordinator 2026-12-27): 1a. Needs ladderspend (TASK-76045) merged first. 1b POST /api/automation/buy is lane-api's, 1c the Buy button is lane-ui's tree build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a Payer for automation.Gate.Buy in the bot: PayGold through the ADR 0029 path (stash gold read, bot reserve first, once per order id, never in a measured run) and SpendEther through ether.Wallet.SpendKey; tests with fakes for both
- [ ] #2 vault tidy auto stays off by default until the buy route (lane-api) and the Buy button (lane-ui) land
<!-- AC:END -->
