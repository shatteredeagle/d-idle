---
id: TASK-76011
title: 'tidynative: Tidy, per-tab Identify all and Sell all in the native vault'
status: Done
assignee:
  - live-agent
created_date: '2026-12-27T21:03:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69453000
card: "tidynative"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/tidynative
lane: next
verified: U
owns:
  - "ui/lib/panels/vault_actions.dart"
  - "ui/lib/panels/vault.dart"
  - "ui/test/vault_bulk_test.dart"
  - "ui/test/fixtures/vault_act.json"
  - "ui/test/goldens/linux/vault_bulk_bar.png"
  - "ui/test/goldens/linux/vault_bulk_armed.png"
exclusive: []
contracts: []
result: "VaultBulkBar (Tidy, Identify all, Sell all for the open tab) gated by act of GET /api/vault; widget tests + Linux golden; verified live: no (fixture-backed, Mac goldens not run)"
evidence: "cd ui; flutter test test/vault_*.dart test/uiresp4_vault_test.dart; flutter analyze"
updated_date: '2026-12-28 01:22'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check what the native vault already has (U in the draft: grep did not show Tidy); add the missing vault Orders using the existing endpoints (cards 1210, 1216, 1219, 1224 delivered the bot side). Player outcome: you keep the vault in order yourself. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 native vault offers Tidy, Identify all and Sell all per tab, gated by the bot's existing orders; tests and goldens
<!-- AC:END -->
