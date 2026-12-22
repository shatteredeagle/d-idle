---
id: TASK-1223
title: >-
  cubeback: player-driven vault cube backend, POST /api/vault/cube consumes
  chosen vault inputs and records the fork's deterministic output through the
  player chain, journal, cubeOwned gate
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T08:52:00Z'
updated_date: '2026-11-29T09:17:00Z'
labels:
  - bot
  - feature
  - dark
  - merged-not-verified
milestone: m-5
dependencies:
  - TASK-1204
  - TASK-1205
  - TASK-1208
priority: medium
parent_task_id: TASK-1333
ordinal: 575000
card: "cubeback"
lane: now
ship: dark
evidence: go test ./internal/vaultcube -run TestCrashAfterEveryStep (journal replay consumes the inputs once and records the output once); log line 'vault cube:'
owns:
  - "internal/vaultcube/"
  - "internal/loot/"
  - "internal/bot/"
  - "internal/watch/vaultcubeapi.go"
  - "internal/watch/vaultcubeapi_test.go"
exclusive: []
contracts: []
result: "Built, offline only (not verified live): vaultcube.Desk.Combine holds the chosen vault records (store Reserve), asks the fork's read-only cube make (d2dctl.CubeMaker), and on a deterministic row archives the consumed inputs (Discard, reason cubed: order vc-<key>) and records each output as a new vault record through the player chain (vaulttabs.AddPlayer: claimers, main, plain, any grid tab, then the shelf), Found.Zone cube, prov empty (vanilla); a random row answers CubeCannotYet, no row Nothing happens, both consume nothing. Gated by loot.vaultTabs, the sticky cubeOwned flag (Desk.Observe fed by loot.HasCube, the test town.sellLowGems uses; kept in cube.json), measured runs. Journal cube.json fsynced per step, idempotent key; tests kill the order after every step (go test ./internal/vaultcube, ./internal/watch -run TestVaultCube, ./internal/loot -run TestHasCube). Build-specific: none. Not wired yet: cmd/d2bot must build the Desk, feed Observe(loot.HasCube) from Deps.OnSnapshot, call Resume at the vault step and mount VaultCubeRoute in funwire.go."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 16 of docs/design/vault-tabs-2026-11-28.md (section 12.1) and v1 section 8. Done when the fake tests pass; the d2bot wiring follows in a card that owns cmd/d2bot and internal/watch/funwire.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Combine of three equal gems from a stack and of a rune upgrade consumes the inputs (archived) and records one output through the player chain
- [x] #2 A random-roll recipe answers CubeCannotYet and a missing cube answers nocube; nothing is consumed
- [x] #3 Crash after every step: inputs consumed once, output recorded once, idempotent key
- [x] #4 POST/GET /api/vault/cube handler with typed refusals
<!-- AC:END -->
