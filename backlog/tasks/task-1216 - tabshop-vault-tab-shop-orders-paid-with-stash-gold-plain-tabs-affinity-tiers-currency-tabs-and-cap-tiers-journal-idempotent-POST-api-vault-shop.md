---
id: TASK-1216
title: >-
  tabshop: vault tab shop orders paid with stash gold (plain tabs, affinity
  tiers, currency tabs and cap tiers), journal, idempotent POST /api/vault/shop
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T06:52:00Z'
updated_date: '2026-11-29T07:17:00Z'
labels:
  - bot
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1204
priority: medium
parent_task_id: TASK-1333
ordinal: 572000
card: "tabshop"
lane: now
ship: dark
evidence: go test ./internal/vaultkeep -run TestShopCrashAfterEveryStep (journal replay pays once and creates the tab once); shop log line 'vault shop:' and the tab line reason 'player vault shop order <id>'
owns:
  - "internal/vaultkeep/shop.go"
  - "internal/vaultkeep/shop_test.go"
  - "internal/watch/vaultshopapi.go"
  - "internal/watch/vaultshopapi_test.go"
  - "data/vault/"
exclusive: []
contracts: []
result: "Built, offline only (not verified live): vaultkeep.Shop sells a plain tab, the next affinity tier, a currency tab and its next cap tier from data/vault/tabs.json prices (U placeholders, no number in Go), paid once through ShopPayer.PayGold (d2dctl.Pay, stash only) after the knob, the vaultshop reveal, measured-run and reserve guards (appetite.Wealth over one upkeep round plus the bot reserve); journal shop.json fsynced per step, order key idempotent; tests kill the order after every step for a grid and a currency tab (go test ./internal/vaultkeep -run TestShop, ./internal/watch -run TestVaultShop). Build-specific: none. Not wired yet: cmd/d2bot must build the Shop (Store, Payer, Upkeep from town.CycleCosts plus BotReserve, Revealed from the ladder row vaultshop, Measured, Confirm, Journal, Log), call Resume at the bot step, and register VaultShopRoute (GET Handler, POST PostHandler); d2dctl.Pay still ledgers the reveal reason for every paygold."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 10 of docs/design/vault-tabs-2026-11-28.md (section 9), ADR 0029 amended 2026-11-28. Done when the shop and its API pass the fake tests; the wiring follows in a card that owns cmd/d2bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shop orders: plain tab, affinity tier, currency tab, cap tier; prices from data/vault/tabs.json (U placeholders), none in Go
- [x] #2 Guard rails: knob loot.vaultTabs, locked until the vaultshop reveal row, measured run refused, bot upkeep reserve protected, stash-gold path only (never the purse)
- [x] #3 Crash-safe journal: pay once and create the tab once across a crash after every step; idempotent order key
- [x] #4 POST/GET /api/vault/shop with typed refusals (broke, reserve, unknown_tab, max_tier, locked)
- [x] #5 Wiring in cmd/d2bot and the route lists (not owned here) named in the result
<!-- AC:END -->
