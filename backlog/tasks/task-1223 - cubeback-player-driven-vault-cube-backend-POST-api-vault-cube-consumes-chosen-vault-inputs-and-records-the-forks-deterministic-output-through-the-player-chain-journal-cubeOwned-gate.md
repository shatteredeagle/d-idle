---
id: TASK-1223
title: 'cubeback: player-driven vault cube backend, POST /api/vault/cube consumes chosen vault inputs and records the fork''s deterministic output through the player chain, journal, cubeOwned gate'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-11-29T08:52:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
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
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 16 of docs/design/vault-tabs-2026-11-28.md (section 12.1) and v1 section 8. Done when the fake tests pass; the d2bot wiring follows in a card that owns cmd/d2bot and internal/watch/funwire.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Combine of three equal gems from a stack and of a rune upgrade consumes the inputs (archived) and records one output through the player chain
- [ ] #2 A random-roll recipe answers CubeCannotYet and a missing cube answers nocube; nothing is consumed
- [ ] #3 Crash after every step: inputs consumed once, output recorded once, idempotent key
- [ ] #4 POST/GET /api/vault/cube handler with typed refusals
<!-- AC:END -->
