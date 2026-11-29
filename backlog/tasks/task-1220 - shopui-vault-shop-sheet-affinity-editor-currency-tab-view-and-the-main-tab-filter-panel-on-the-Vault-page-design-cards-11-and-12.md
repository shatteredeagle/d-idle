---
id: TASK-1220
title: 'shopui: vault shop sheet, affinity editor, currency tab view and the main-tab filter panel on the Vault page (design cards 11 and 12)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T07:12:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-1219
priority: medium
ordinal: 574000
card: "shopui"
lane: now
ship: dark
evidence: "go test ./internal/watch -run 'VaultShopUI|VaultTabAffinity|VaultCurrencyTabCap'; on the page: the [+] Shop button and the funnel exist only after the reveal"
owns:
  - "internal/watch/web/vault-shop.js"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.css"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault.html"
  - "internal/watch/vaultapi_tabs.go"
  - "internal/watch/vaultapi_aff.go"
  - "internal/watch/vaultapi_aff_test.go"
  - "internal/watch/vaultshopui_test.go"
  - "internal/watch/testdata/vault_shop.mjs"
  - "internal/watch/assetbudget_test.go"
  - "docs/vault.md"
exclusive: []
contracts: []
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Design cards 11 and 12 of docs/design/vault-tabs-2026-11-28.md, one agent (shared internal/watch/web/vault*).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Shop sheet: plain tab, affinity tier, currency tab, cap tier with prices and typed refusals; locked until the reveal; ?shop=1 opens it
- [ ] #2 Affinity editor (POST /api/vault/tabs affinity within the owned tier)
- [ ] #3 Currency tab view: named slots with counts and the per-type cap
- [ ] #4 Filter panel on the main tab: ON/OFF, type by rarity grid, name lists, gem type by grade; no affix, usability, hints or counts; backed by /api/lootfilter
- [ ] #5 [?] explanation texts on the shop, affinity and filter
- [ ] #6 Knob off: today's page
- [ ] #7 Synthetic proof: headless browser click run against a fake API
<!-- AC:END -->
