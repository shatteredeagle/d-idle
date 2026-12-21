---
id: TASK-44901
title: 'w-tidy1: Vault Tidy is a single press'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T22:42:00Z'
updated_date: '2026-12-15T20:53:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 44201000
card: "w-tidy1"
no_milestone: "owner request 0.1.8"
branch: agent/w-tidy1
lane: next
verified: offline
evidence: "go test -p 1 -count=1 -run TestVaultTidy ./internal/watch ok"
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/testdata/vault_tidy.mjs"
  - "internal/watch/vaultapi_tidy.go"
  - "docs/automation-unlocks.md"
result: "offline-verified on main 2026-12-17 (card result) and again 2026-12-20: go test ./internal/watch ok incl. TestVaultTidy; ADR 0031 (synthetic proof replaces a user look)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One press tidies, no preview or confirm sheet
- [x] #2 Result summary Tidied N items
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified on main 2026-12-17 (card result) and again 2026-12-20: go test ./internal/watch ok incl. TestVaultTidy; ADR 0031 (synthetic proof replaces a user look).
