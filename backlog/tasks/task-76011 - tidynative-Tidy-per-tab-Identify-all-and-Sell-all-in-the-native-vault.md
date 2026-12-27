---
id: TASK-76011
title: 'tidynative: Tidy, per-tab Identify all and Sell all in the native vault'
status: Proposed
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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check what the native vault already has (U in the draft: grep did not show Tidy); add the missing vault Orders using the existing endpoints (cards 1210, 1216, 1219, 1224 delivered the bot side). Player outcome: you keep the vault in order yourself. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 native vault offers Tidy, Identify all and Sell all per tab, gated by the bot's existing orders; tests and goldens
<!-- AC:END -->
