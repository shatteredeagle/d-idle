---
id: TASK-1321
title: >-
  vaultfilterbase: vault filter base item list replaces the Always and Never
  name lists
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T20:22:00Z'
updated_date: '2026-11-29T21:49:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 621000
card: "vaultfilterbase"
branch: agent/vaultfilterbase
lane: next
ship: on
evidence: scenario loot.filter-reveal still passes and the hourly vault fill line (ignored/h by the filter) judges it; no new knob, gated by loot.vaultTabs
wireframe: https://claude.ai/artifact/GehbBuxV1yKrB1BeJT4ZDe
owns:
  - "internal/lootrules/"
  - "internal/loot/basecatalog.go"
  - "internal/loot/vaultfilterbase_test.go"
  - "internal/loot/vaulttabs_test.go"
  - "internal/watch/lootfilterapi.go"
  - "internal/watch/lootfilterapi_test.go"
  - "internal/watch/vaultfilterui.go"
  - "internal/watch/vaultfilterui_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/tabwire_test.go"
  - "internal/watch/web/vault-filter.js"
  - "internal/watch/web/vault-filter.css"
  - "internal/watch/web/vault-shop.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/testdata/vault_filter.mjs"
  - "internal/watch/testdata/vault_shop.mjs"
  - "cmd/d2bot/ladder.go"
  - "tools/uishots/fixtures_lootfilter.go"
  - "tools/uishots/fixtures_vault.go"
  - "docs/lootrules.md"
  - "docs/contracts/vault-tabs.md"
exclusive: []
result: "Vault filter v2 built offline, not verified live (no game). Base item list (slot, family, type, tier, base; Default/Keep/Skip per hero) replaces the Always and Never lists; v1 documents migrate with names dropped and a note; door ignores skipped bases (kept only when base row AND rarity box say keep); GET/PUT lootfilter v2 with typed refusals; panel in web/vault-filter.js. Tests: go test -p 1 -short ./internal/lootrules ./internal/loot ./internal/watch ./internal/scenario ./tools/uishots ./cmd/d2bot (node stub-DOM TestVaultFilterUIJS); tools/ci/check.sh ok. Build-specific data: class items per class come from the item type table's class column via loot.BaseCatalog; nothing is keyed to one class."
contracts:
  - vault-tabs
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Size: L. Replaces the Always and Never name lists of the vault filter with a base item list built from the bot's own item tables (names only). Wireframe approved by the user.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Filter v2: per-hero base states (Default/Keep/Skip) replace the Always and Never lists; v1 documents migrate with the names dropped and a one-time note
- [x] #2 Door honours base rows: kept only when base row AND rarity box both say keep; Default counts as keep; gems and runes unaffected
- [x] #3 API: GET carries the base list, PUT refuses unknown bases, bad states, old version and name lists with typed errors
- [x] #4 Panel: base list with bulk Keep all/Skip all/Default, Mixed word, collapse, search; works with an older bot that sends no list
- [x] #5 Tests: two classes, executor, API refusals, stub-DOM bulk/search/collapse; contract and lootrules doc updated
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
