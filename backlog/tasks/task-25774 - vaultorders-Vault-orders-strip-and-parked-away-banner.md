---
id: TASK-25774
title: 'vaultorders: Vault orders strip and parked/away banner'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T00:22:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
ordinal: 25634000
card: "vaultorders"
branch: agent/vaultorders
lane: now
ship: on
evidence: DOM goldens vault_orders; page and order list only, no change to what orders do
verified: U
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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One Your orders strip lists every order kind with state, wait reason, age and Cancel only while it can cancel
- [ ] #2 Parked / away banner and the clock sentence on the page
- [ ] #3 Keeper.Run while parked traced and the banner says it truthfully
- [ ] #4 DOM goldens: parked, away, running, failed, done, cancelled; lifecycle unit tests on two classes
<!-- AC:END -->
