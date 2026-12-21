---
id: TASK-25774
title: 'vaultorders: Vault orders strip and parked/away banner'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T00:22:00Z'
updated_date: '2026-12-10T01:29:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-5
dependencies: []
priority: medium
ordinal: 25634000
card: "vaultorders"
branch: agent/vaultorders
lane: now
ship: on
evidence: "go test -p 1 -count=1 ./internal/watch ./cmd/d2bot ok; docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md"
verified: offline
result: "offline-verified: go test ./internal/watch ./cmd/d2bot ok 2026-12-20 (DOM golden vault_orders, parked banner from the playcap state); the park itself was seen live in the 0.1.6 Mac soak (docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md); ADR 0031 (synthetic proof replaces a user look)."
wireframe: n/a
owns:
  - "internal/vaultkeep"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault.css"
  - "internal/watch/vaultorders.go"
  - "internal/watch/vaultapi.go"
  - "internal/watch/vaultorders_ui_test.go"
  - "internal/watch/testdata"
  - "cmd/d2bot/vaultkeep.go"
  - "docs/vault.md"
  - "internal/watch/assetbudget_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One Your orders strip lists every order kind with state, wait reason, age and Cancel only while it can cancel
- [x] #2 Parked / away banner and the clock sentence on the page
- [x] #3 Keeper.Run while parked traced and the banner says it truthfully
- [x] #4 DOM goldens: parked, away, running, failed, done, cancelled; lifecycle unit tests on two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/watch ./cmd/d2bot ok 2026-12-20 (DOM golden vault_orders, parked banner from the playcap state); the park itself was seen live in the 0.1.6 Mac soak (docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md); ADR 0031 (synthetic proof replaces a user look).
