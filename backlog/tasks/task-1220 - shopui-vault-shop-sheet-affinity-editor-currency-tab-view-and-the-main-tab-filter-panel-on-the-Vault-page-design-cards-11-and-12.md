---
id: TASK-1220
title: >-
  shopui: vault shop sheet, affinity editor, currency tab view and the main-tab
  filter panel on the Vault page (design cards 11 and 12)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T07:12:00Z'
updated_date: '2026-11-29T07:48:00Z'
labels:
  - watch
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1219
  - TASK-1212
  - TASK-1216
  - TASK-1206
priority: medium
parent_task_id: TASK-1333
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
  - "docs/ui-design-system.md"
  - "internal/watch/funwire.go"
exclusive: []
contracts: []
result: "Built, proven synthetically (ADR 0031), NOT verified live. New page module internal/watch/web/vault-shop.js (served at /watch/vault-shop.js with the Vault page) hangs on vault.js's tab bar through the event d2:vault-tabs: shop sheet (+ Shop; plain tab, affinity tier per plain tab, gem and rune tabs, cap tiers; price and stash-after on each button, second tap at loot.vaultRevealGoldConfirm, typed refusals in words, key kept while pending), affinity editor (grid from the new tabs.affinity block, page needTier equal to the placer's NeedTier on seven shapes; save via the new POST /api/vault/tabs {ver, affinity:{id, aff}} within the owned tier: aff_kind, aff, aff_tier), currency tab view (slots grouped by the new places[].key with 'Sapphire: 4 of 30' from tabs[].cap, grades listed, next cap price), filter panel on Main (ON/OFF first, type by rarity, gem type by grade with column toggles, Always/Never names; no affix, usability, count or hint; PUT /api/lootfilter); [?] on all three shows the reveal text; ?shop=1 opens the shop; nothing shows before the reveal; knob off is today's page. Proof: go test ./internal/watch -run 'VaultShopUI|VaultTabAffinity|VaultCurrencyTabCap|VaultTabsUI|AssetBudget'; a headless Chromium click run (Python Playwright, scratch, not committed) against the real VaultAPI, VaultShopAPI and LootFilterAPI over a temp vault and a PayFake stash passed 44 checks with no dialog and no page error: locked page has no button, funnel or price (shot 1); after the reveal ?shop=1 opened the sheet with 'Stash gold: 30,000', 'Buy for 1,500 gold' and [?] text (shot 2); a plain tab bought with one tap (stash 28,500, 5 tabs, shot 3); the 5,000 gem tab needed the second tap and paid once; affinity tier 1 bought; the 20,000 cap tier disabled with 'costs 20,000 gold, the stash holds 18,500' (shot 4); a rare column saved as Tab 1's affinity and its label marked; rare gloves only named tier C and its 15,000 price with Save disabled (shot 5); filter switched on, a cell and the chipped column unticked, 'El Rune' kept, saved and read back, the funnel lit (shot 6); the gem tab read 'Sapphire: 4 of 30', 'Ruby: 1 of 30', 'Chipped Sapphire: 3' (shot 7); 360 by 640 shop and filter without sideways scroll and buttons of 44 px (shots 8, 9); knob off made no shop or filter request (shot 10). Asset budget of the Vault page 86,000 to 96,000 gzip bytes (89,719 measured, docs/ui-design-system.md). Build-specific: none (no class or skill data). Not done: slot pictures and the game's table order (U), Gather, a separate vaultaffinity gate on the page (the editor follows the shop's)."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Design cards 11 and 12 of docs/design/vault-tabs-2026-11-28.md, one agent (shared internal/watch/web/vault*).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shop sheet: plain tab, affinity tier, currency tab, cap tier with prices and typed refusals; locked until the reveal; ?shop=1 opens it
- [x] #2 Affinity editor (POST /api/vault/tabs affinity within the owned tier)
- [x] #3 Currency tab view: named slots with counts and the per-type cap
- [x] #4 Filter panel on the main tab: ON/OFF, type by rarity grid, name lists, gem type by grade; no affix, usability, hints or counts; backed by /api/lootfilter
- [x] #5 [?] explanation texts on the shop, affinity and filter
- [x] #6 Knob off: today's page
- [x] #7 Synthetic proof: headless browser click run against a fake API
<!-- AC:END -->
