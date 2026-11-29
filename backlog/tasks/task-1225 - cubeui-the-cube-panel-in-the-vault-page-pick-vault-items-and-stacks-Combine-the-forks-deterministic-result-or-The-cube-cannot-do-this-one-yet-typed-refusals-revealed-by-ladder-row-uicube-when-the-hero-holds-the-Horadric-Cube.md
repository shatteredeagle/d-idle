---
id: TASK-1225
title: 'cubeui: the cube panel in the vault page (pick vault items and stacks, Combine, the fork''s deterministic result or The cube cannot do this one yet, typed refusals), revealed by ladder row uicube when the hero holds the Horadric Cube'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T09:11:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-1224
priority: medium
ordinal: 577000
card: "cubeui"
lane: now
ship: dark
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
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 17 of docs/design/vault-tabs-2026-11-28.md. Done when the node helper tests and the click run pass; evidence line 'vault cube:'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cube panel on the vault page: pick items and stack units of the vault, Combine posts /api/vault/cube, the recorded result or The cube cannot do this one yet, typed refusals in plain words; no recipe list anywhere
- [ ] #2 Hidden with loot.vaultTabs 0 and before the hero holds the Horadric Cube; the page works as before
- [ ] #3 Ladder row uicube opened by the seen event cube_owned (fed by the cubeOwned flag), overlay entry with how and a findable [?]
- [ ] #4 Headless-browser click run against a fake API, screenshots described in the result; no alert dialogs
<!-- AC:END -->
