---
id: TASK-1319
title: >-
  vaultrecipes: recipe book over the vault cube (hidden ingredients until
  discovered, earned Can make now filter)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T20:10:00Z'
updated_date: '2026-11-29T21:13:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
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
  - "internal/vaultcube/ondone_test.go"
  - "tools/uishots/fixtures_vaultrecipes.go"
  - "tools/uishots/fixtures_vaultrecipes_test.go"
  - "tools/uishots/serve.go"
  - "docs/vault.md"
  - "cmd/d2bot/cubewire.go"
  - "cmd/d2bot/recipewire.go"
  - "cmd/d2bot/recipewire_test.go"
  - "cmd/d2bot/tabwire.go"
exclusive: []
contracts: []
result: "Built, proven synthetically (ADR 0031), NOT verified live, no picture taken. internal/cuberecipes lists the loaded cubemain (data.DB.Cube) grouped by data/vault/recipebook.json, stable ids, per-hero recipes.json (atomic); vaultcube.Desk.OnDone (small seam, wired in cmd/d2bot/recipewire.go) files a recipe when a Combine finishes (matched by output and inputs); hidden ingredients (the server sends none; hide_name data flag false); Can make now is ladder row cuberecipesnow (seen cube_recipes_5 after 5 worked-out recipes), locked shows a lock and earned unlock, open marks makeable recipes and a hidden one says only You hold everything it needs; GET /api/vault/recipes with typed errors; web/vault-recipes.js window.VaultRecipes.open(ctx), stub-DOM test; uishots fixture and preview page. Tests: go test ./internal/cuberecipes ./internal/vaultcube ./internal/watch -run Recipes ./cmd/d2bot -run RecipeWire ./tools/uishots -run VaultRecipes. Not loaded by vault.html yet: the cube drawer owner adds the Recipes button and imports the module (asset budget). Build-specific: none (recipes are class-agnostic; two heroes tested)."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the vault cube drawer says nothing of what the cube can do; the player works recipes out and the book remembers them. Done when: the book lists the loaded recipes, hides undiscovered ingredients, files a recipe on a finished Combine, and Can make now is an earned unlock.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Recipe list derived at runtime from the loaded cubemain (no game data in the repo), grouped, stable ids, per-hero discovered set (atomic file); discovery hooked to a Combine success
- [x] #2 Hidden-ingredients mode: undiscovered shows name and output with ingredients ???; hide_name data flag
- [x] #3 CAN MAKE NOW is an earned unlock (ladder row), locked by default, no ingredient leak in hidden mode
- [x] #4 vault-recipes.js exposes window.VaultRecipes.open(ctx); stub-DOM test; GET /api/vault/recipes typed errors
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
