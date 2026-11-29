---
id: TASK-1224
title: 'cubewire: wire the vault cube desk into d2bot (Desk, Observe from snapshots, Resume at the vault step, /api/vault/cube routes) and close the Release-then-Discard gap with Store.Consume'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T09:04:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 576000
card: "cubewire"
lane: now
ship: dark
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
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 16 (cubeback, TASK-1223) left the wiring. Done when the fake tests pass; evidence line 'vault cube:'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cmd/d2bot builds the vaultcube.Desk over the hero's vault and the fork client, binds it to /api/vault/cube (GET viewer, POST answer listener)
- [ ] #2 Deps.OnSnapshot feeds Desk.Observe(loot.HasCube) without blocking the snapshot path; the vault step resumes an open cube order
- [ ] #3 vault.Store.Consume(order, ids, reason) archives the held inputs and releases the rest in one logged batch; the desk uses it, so no input is ever free between release and discard
- [ ] #4 Unit tests with fakes for the wiring and for Consume (crash replay)
<!-- AC:END -->
