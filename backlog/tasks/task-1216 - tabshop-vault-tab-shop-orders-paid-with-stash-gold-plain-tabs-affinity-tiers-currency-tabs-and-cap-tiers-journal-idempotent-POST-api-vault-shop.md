---
id: TASK-1216
title: 'tabshop: vault tab shop orders paid with stash gold (plain tabs, affinity tiers, currency tabs and cap tiers), journal, idempotent POST /api/vault/shop'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T06:52:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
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
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 10 of docs/design/vault-tabs-2026-11-28.md (section 9), ADR 0029 amended 2026-11-28. Done when the shop and its API pass the fake tests; the wiring follows in a card that owns cmd/d2bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Shop orders: plain tab, affinity tier, currency tab, cap tier; prices from data/vault/tabs.json (U placeholders), none in Go
- [ ] #2 Guard rails: knob loot.vaultTabs, locked until the vaultshop reveal row, measured run refused, bot upkeep reserve protected, stash-gold path only (never the purse)
- [ ] #3 Crash-safe journal: pay once and create the tab once across a crash after every step; idempotent order key
- [ ] #4 POST/GET /api/vault/shop with typed refusals (broke, reserve, unknown_tab, max_tier, locked)
- [ ] #5 Wiring in cmd/d2bot and the route lists (not owned here) named in the result
<!-- AC:END -->
