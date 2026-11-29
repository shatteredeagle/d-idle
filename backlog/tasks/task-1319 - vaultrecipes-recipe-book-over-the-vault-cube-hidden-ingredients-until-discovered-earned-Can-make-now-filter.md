---
id: TASK-1319
title: 'vaultrecipes: recipe book over the vault cube (hidden ingredients until discovered, earned Can make now filter)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T20:10:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
ordinal: 621000
card: "vaultrecipes"
branch: agent/vaultrecipes
lane: next
ship: on
evidence: go test ./internal/cuberecipes ./internal/watch -run Recipes; log line 'vault recipes:'
wireframe: https://claude.ai/artifact/GehbBuxV1yKrB1BeJT4ZDe
owns:
  - "internal/cuberecipes/"
  - "internal/watch/web/vault-recipes.js"
  - "internal/watch/vaultrecipesapi.go"
  - "internal/watch/vaultrecipesapi_test.go"
  - "internal/watch/vaultrecipesui_test.go"
  - "internal/watch/testdata/vault_recipes.mjs"
  - "data/vault/"
  - "data/unlocks/ladder.json"
  - "internal/vaultcube/cube.go"
  - "internal/watch/funwire.go"
  - "internal/watch/web/vault.html"
  - "cmd/d2bot/cubewire.go"
  - "cmd/d2bot/recipewire.go"
  - "cmd/d2bot/recipewire_test.go"
  - "cmd/d2bot/tabwire.go"
exclusive: []
contracts: []
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Recipe list derived at runtime from the loaded cubemain (no game data in the repo), grouped, stable ids, per-hero discovered set (atomic file); discovery hooked to a Combine success
- [ ] #2 Hidden-ingredients mode: undiscovered shows name and output with ingredients ???; hide_name data flag
- [ ] #3 CAN MAKE NOW is an earned unlock (ladder row), locked by default, no ingredient leak in hidden mode
- [ ] #4 vault-recipes.js exposes window.VaultRecipes.open(ctx); stub-DOM test; GET /api/vault/recipes typed errors
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
