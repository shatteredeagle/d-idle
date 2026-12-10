---
id: TASK-25771
title: 'vaulttab: per-tab Identify all and Sell all, manual Tidy, earned auto Tidy'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T00:07:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
ordinal: 25633000
card: "vaulttab"
branch: agent/vaulttab
lane: next
ship: on
evidence: vault ledger move lines (manual Tidy); town-visit tidy log line
verified: U
owns:
  - "internal/vault/tabs.go"
  - "internal/vaulttabs"
  - "internal/automation"
  - "internal/vaultkeep"
  - "internal/bulkid"
  - "internal/watch"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/vaultpage.go"
  - "cmd/d2bot/vaulttidy.go"
  - "internal/env/tuning_loot.go"
  - "data/unlocks/automations.json"
  - "data/darklaunch/loot.vaultTidyAuto.json"
  - "release/features.json"
  - "docs/automation-unlocks.md"
  - "docs/knobs.md"
  - "tools/uishots"
  - "docs/ui-design-system.md"
  - "docs/vault.md"
  - "data/vault/tabs.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Card C of docs/research/vault-actions-audit-2026-12-09.md; owner decisions 2026-12-09. Done when the four boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Identify all and Sell all take scope tab (per-tab Orders)
- [ ] #2 Manual Tidy: previewed Order, one planner shared with the record-time chain, idempotent, never sells or deletes
- [ ] #3 auto_vault_tidy unlock row (locked by default) and its town-visit runner
- [ ] #4 Tests and DOM goldens pass
<!-- AC:END -->
