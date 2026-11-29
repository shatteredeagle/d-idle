---
id: TASK-1219
title: 'shopwire: vault tab shop wired in d2bot (Shop hooks, Resume at the bot step, /api/vault/shop routes), shop ledger reason, orphan-shop-order finding'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T07:03:00Z'
labels:
  - bot
  - feature
dependencies:
  - TASK-1216
priority: medium
ordinal: 573000
card: "shopwire"
lane: now
ship: dark
evidence: "log line 'vault shop: order vs-<key>' and the cheat ledger reason 'player vault shop order vs-<key>'; go test ./cmd/d2bot -run TestShopWire"
owns:
  - "cmd/d2bot/shopwire.go"
  - "cmd/d2bot/shopwire_test.go"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/tabwire.go"
  - "cmd/d2bot/opscmd.go"
  - "cmd/d2bot/opsvault_test.go"
  - "internal/d2dctl/"
  - "internal/watch/funwire.go"
  - "internal/vaultkeep/shopcheck.go"
  - "internal/vaultkeep/shopcheck_test.go"
  - "docs/vault.md"
exclusive: []
contracts: []
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Wiring left by card tabshop (TASK-1216 result). Done when the fake tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Shop built in cmd/d2bot: Upkeep from town.CycleCosts plus BotReserve, Revealed from the vaultshop ladder row, Measured, Confirm, Journal, Log
- [ ] #2 Shop.Resume runs at the bot's vault step
- [ ] #3 GET and POST /api/vault/shop mounted (viewer and answer listener)
- [ ] #4 d2dctl.Pay ledgers the shop reason 'player vault shop order vs-<key>'; reveals keep theirs
- [ ] #5 ops vault check reports orphan-shop-order
- [ ] #6 docs/vault.md section
<!-- AC:END -->
