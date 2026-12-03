---
id: TASK-1225
title: >-
  cubeui: the cube panel in the vault page (pick vault items and stacks,
  Combine, the fork's deterministic result or The cube cannot do this one yet,
  typed refusals), revealed by ladder row uicube when the hero holds the
  Horadric Cube
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T09:11:00Z'
updated_date: '2026-11-29T10:01:00Z'
labels:
  - watch
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1224
  - TASK-1212
  - TASK-1223
priority: medium
parent_task_id: TASK-1333
ordinal: 577000
card: "cubeui"
lane: now
ship: dark
evidence: go test ./internal/watch -run 'VaultCube|AssetBudget' (node helpers, no-hint check); headless Chromium click run against the real VaultAPI and VaultCubeAPI over a temp vault and a VaultFake cube (21 checks); log line 'vault cube:'
owns:
  - "internal/watch/web/vault-cube.js"
  - "internal/watch/web/vault.html"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault.css"
  - "internal/watch/vaultcubeui.go"
  - "internal/watch/vaultcubeui_test.go"
  - "internal/watch/testdata/vault_cube.mjs"
  - "internal/watch/assetbudget_test.go"
  - "internal/watch/funwire.go"
  - "data/unlocks/ladder.json"
  - "cmd/d2bot/cubewire.go"
  - "cmd/d2bot/cubewire_test.go"
  - "docs/vault.md"
  - "docs/ui-design-system.md"
exclusive: []
contracts: []
result: "Built, proven synthetically (ADR 0031), NOT verified live. New module internal/watch/web/vault-cube.js (served at /watch/vault-cube.js with the Vault page) hangs on the tab bar through d2:vault-tabs: a Cube button opens a panel under the bar with the cube's contents (chips, a tap takes one out, n of 12), what the open tab offers (one unit per tap, x3 for a place of three or more, pinned and busy records left out), Empty the cube and Combine (POST /api/vault/cube {ids, key, ver}); the reply in words: The cube made <name> (in <tab>), The cube cannot do this one yet, Nothing happens, typed refusals from vault.json cube.refusals; every reply but pending re-reads the vault. No recipe list or hint (test). Hidden with loot.vaultTabs 0 (no request) and before GET says owned. Ladder row uicube (seen cube_owned, sent by cmd/d2bot when the cubeOwned flag is set and once after a restart) and overlay cube (how: It unlocks when you find the Horadric Cube., Show me /watch/vault?cube=1); its text is the [?]. Vault asset budget 96,000 -> 101,000 (94,288 measured, docs/ui-design-system.md). Click run (Python Playwright, headless Chromium, scratch, not committed) against the real VaultAPI and VaultCubeAPI over a temp vault with a VaultFake cube: 21 checks, no dialog, no page error. Shots: 1 locked, tab bar Main/Tab 1-3/All tabs and no Cube button; 2 open, Horadric Cube panel with [?] text, In the cube: 0 of 12, Put in from Main: Chipped Sapphire (4) x3, Cap, Ring; 3 after x3 and Combine, green The cube made Flawed Sapphire (in Main)., cube empty, the grid shows one Chipped and one Flawed Sapphire; 4 Cap in, The cube cannot do this one yet, the Cap still on the grid; 5 stale after a pin elsewhere, red The vault changed: look again and press Combine.; 6 at 360 px one column, no sideways scroll, the bar scrolls; 7 knob off, today's page, no /api/vault/cube request. Tests: go test ./internal/watch -run 'VaultCube|AssetBudget', ./cmd/d2bot -run TestCubeWire, ./internal/unlock ./internal/pact. Build-specific: none."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 17 of docs/design/vault-tabs-2026-11-28.md. Done when the node helper tests and the click run pass; evidence line 'vault cube:'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cube panel on the vault page: pick items and stack units of the vault, Combine posts /api/vault/cube, the recorded result or The cube cannot do this one yet, typed refusals in plain words; no recipe list anywhere
- [x] #2 Hidden with loot.vaultTabs 0 and before the hero holds the Horadric Cube; the page works as before
- [x] #3 Ladder row uicube opened by the seen event cube_owned (fed by the cubeOwned flag), overlay entry with how and a findable [?]
- [x] #4 Headless-browser click run against a fake API, screenshots described in the result; no alert dialogs
<!-- AC:END -->
