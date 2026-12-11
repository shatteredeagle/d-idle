---
id: TASK-67601
title: 'orderflake: stop the order-queue wire test racing its TempDir cleanup'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T22:04:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 67301000
card: "orderflake"
no_milestone: "CI flake fix"
branch: agent/orderflake
lane: next
verified: U
owns:
  - "cmd/d2bot/unlockwire_test.go"
  - "cmd/d2bot/ladder.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI e53059aa: TestOrderQueueWiredThroughTheOrdersPath/Paladin failed with directory not empty.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TempDir cleanup runs after the rig loops are joined
<!-- AC:END -->
