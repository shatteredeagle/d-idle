---
id: TASK-1219
title: >-
  shopwire: vault tab shop wired in d2bot (Shop hooks, Resume at the bot step,
  /api/vault/shop routes), shop ledger reason, orphan-shop-order finding
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T07:03:00Z'
updated_date: '2026-11-29T07:44:00Z'
labels:
  - bot
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1216
priority: medium
parent_task_id: TASK-1333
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
  - "internal/watch/vaultshopmount_test.go"
exclusive: []
contracts: []
result: "Built, offline only (not verified live): cmd/d2bot builds the hero's vaultkeep.Shop next to the Keep queue (upkeep town.CycleCosts plus BotReserve of a fresh snapshot, revealed = ladder row vaultshop, measured D2BOT_RUN, confirm loot.vaultRevealGoldConfirm, journal <vault dir>/shop.json, log 'vault shop:'); bot.Deps.VaultKeep resumes an open order at the vault step; watch.Fun.VaultShop mounts GET (viewer) and POST (answer) /api/vault/shop; d2dctl.Pay.ReasonPrefix makes the ledger say 'player vault shop order vs-<key>' (reveals unchanged); ops vault check reports orphan-shop-order. Tests: go test ./cmd/d2bot -run 'TestShop|TestOpsVault', ./internal/watch -run VaultShop, ./internal/d2dctl -run PayGold, ./internal/vaultkeep -run CheckShop. Build-specific: none (two heroes in TestShopWire). Flip: with the loot.vaultTabs bundle (row data/darklaunch/loot.vaultTabs.json)."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Wiring left by card tabshop (TASK-1216 result). Done when the fake tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shop built in cmd/d2bot: Upkeep from town.CycleCosts plus BotReserve, Revealed from the vaultshop ladder row, Measured, Confirm, Journal, Log
- [x] #2 Shop.Resume runs at the bot's vault step
- [x] #3 GET and POST /api/vault/shop mounted (viewer and answer listener)
- [x] #4 d2dctl.Pay ledgers the shop reason 'player vault shop order vs-<key>'; reveals keep theirs
- [x] #5 ops vault check reports orphan-shop-order
- [x] #6 docs/vault.md section
<!-- AC:END -->
