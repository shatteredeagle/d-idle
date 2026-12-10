---
id: TASK-1224
title: >-
  cubewire: wire the vault cube desk into d2bot (Desk, Observe from snapshots,
  Resume at the vault step, /api/vault/cube routes) and close the
  Release-then-Discard gap with Store.Consume
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T09:04:00Z'
updated_date: '2026-11-29T10:01:00Z'
labels:
  - bot
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1223
priority: medium
parent_task_id: TASK-1333
ordinal: 576000
card: "cubewire"
lane: now
ship: dark
evidence: go test ./cmd/d2bot -run TestCubeWire (desk built over the hero's vault, flag from a snapshot, three gems combined, an open order resumed by the vault step); go test ./internal/vault -run TestConsume; log line 'vault cube:'
owns:
  - "cmd/d2bot/cubewire.go"
  - "cmd/d2bot/cubewire_test.go"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/shopwire.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/tabwire.go"
  - "internal/watch/funwire.go"
  - "internal/vault/"
  - "internal/vaultcube/"
exclusive: []
contracts: []
result: "Built, offline only (not verified live): cmd/d2bot builds the hero's vaultcube.Desk next to the Keep queue (Store = the hero's vault, Maker = the fork client's cube make, Placer = data/vault/tabs.json, Size, Chain and Namer from the game tables, Measured = D2BOT_RUN, Journal <vault dir>/cube.json, Log 'vault cube:'); Deps.OnSnapshot (d2d backend) feeds Observe(loot.HasCube) and stops after the flag is set; bot.Deps.VaultKeep counts and resumes an open cube order (Desk.Pending never waits on a running Combine); watch.Fun.VaultCube mounts GET (viewer) and POST (answer listener) /api/vault/cube. vault.Store.Consume(order, ids, reason) archives the held inputs and releases the rest of the order in ONE logged batch (discard events carry hold; a live input not held by the order refuses all), and the desk uses it, so an input is never free between its hold and its discard. Tests: go test ./internal/vault -run TestConsume, ./internal/vaultcube (TestCrashAfterEveryStep steps now journaled, reserved, made, consumed, recorded-0; TestInputsStayHeldUntilConsumed), ./cmd/d2bot -run 'TestCubeWire|TestBindVaultTabsMountsTheCube'. Build-specific: none (two heroes). Flip: with the loot.vaultTabs bundle (row data/darklaunch/loot.vaultTabs.json)."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 16 (cubeback, TASK-1223) left the wiring. Done when the fake tests pass; evidence line 'vault cube:'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/d2bot builds the vaultcube.Desk over the hero's vault and the fork client, binds it to /api/vault/cube (GET viewer, POST answer listener)
- [x] #2 Deps.OnSnapshot feeds Desk.Observe(loot.HasCube) without blocking the snapshot path; the vault step resumes an open cube order
- [x] #3 vault.Store.Consume(order, ids, reason) archives the held inputs and releases the rest in one logged batch; the desk uses it, so no input is ever free between release and discard
- [x] #4 Unit tests with fakes for the wiring and for Consume (crash replay)
<!-- AC:END -->
