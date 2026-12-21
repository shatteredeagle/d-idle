---
id: TASK-25773
title: 'vaultwords: Vault refusals say cause and fix in plain words'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T00:13:00Z'
updated_date: '2026-12-10T00:57:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-5
dependencies: []
priority: medium
ordinal: 25633000
card: "vaultwords"
branch: agent/vaultwords
lane: next
ship: on
evidence: "go test -p 1 -count=1 ./internal/watch ok (DOM goldens)"
verified: offline
wireframe: n/a
result: "offline-verified: go test ./internal/watch ok 2026-12-20 (DOM goldens vault_identall and vault_cube); page text, ADR 0031 (synthetic proof replaces a user look)."
owns:
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/web/vault.js"
  - "internal/vaultkeep"
  - "internal/watch/vaultapi_gold.go"
  - "internal/watch/vaultcache.go"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/vaultact_test.go"
  - "internal/watch/testdata"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Audit card A (docs/research/vault-actions-audit-2026-12-09.md, ranks 1, 6, 10 and quick wins 1-7). Done when every vault refusal names cause and fix in player words and Keep no longer refuses a twin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Vault reasons and page sentences have no knob or flag names and name cause and fix
- [x] #2 Identify all off sentence is per cause (setup, lab, no payer) from a why code
- [x] #3 Sell prompt row sends ack and no longer says next town visit when the stash gets the gold now
- [x] #4 Numbers on stash short, shop broke, room cap; cube, shelf and cancel sentences
- [x] #5 Keep with an identical item on the hero proceeds (ADR 0036 item 8), test updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/watch ok 2026-12-20 (DOM goldens vault_identall and vault_cube); page text, ADR 0031 (synthetic proof replaces a user look).
