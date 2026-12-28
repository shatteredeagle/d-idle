---
id: TASK-76049
title: 'savingspot: per-hero savings pot filled from gold income, spendable only by automation buys (ADR 0046, owner pricing)'
status: Verify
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
partial_reason: "engine built and tested; feeding Observe from the bot's snapshot and the Payer that reads the pot are card ladderpayer (TASK-76047)"
result: "internal/savingspot: per-hero ledger (savings-pot.jsonl, append-only, idempotent by key, balance replayed), Pot.Credit and Pot.Spend (ErrInsufficient), Feed.Observe sets aside ratePct of income above the upkeep reserve with a rounding carry, falls credit nothing, a measured run is inert. Rate is DATA (data/savingspot/savingspot.json, 10), not a Tuning knob: a Tuning knob would move the effcfg hash and make this a CFG card; say so if a knob is wanted. The engine is class-agnostic (no class input), so the two-build test does not apply. Not wired into the bot yet. Not verified live."
evidence: "go test -count=1 -p 1 ./internal/savingspot ok (rate, idempotent credit and spend, income feed with reserve and carry, measured run inert)"
owns:
  - "internal/savingspot"
  - "docs/savings-pot.md"
  - "data/savingspot"
  - "tools/areas/areas.tsv"
exclusive: []
contracts: []
updated_date: '2026-12-28 03:37'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision via the coordinator 2026-12-27 (pricerule #4545): gold buys come from a per-hero savings pot filled at 10 percent of gold income, upkeep protected first (ADR 0029 path). ladderpayer (TASK-76047) reads the pot; do ladderpayer after this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the bot sets aside a share of the hero's gold income (default 10 percent, a knob) into a per-hero pot after upkeep; ledgered, idempotent per income event, never in a measured run; only automation buys can spend it
- [ ] #2 the pot has a read for the Payer of ladderpayer (TASK-76047) and tests against two classes
<!-- AC:END -->
