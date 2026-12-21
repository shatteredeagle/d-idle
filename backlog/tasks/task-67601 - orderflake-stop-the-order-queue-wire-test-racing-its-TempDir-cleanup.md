---
id: TASK-67601
title: 'orderflake: stop the order-queue wire test racing its TempDir cleanup'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T22:04:00Z'
updated_date: '2026-12-15T21:09:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 67301000
card: "orderflake"
no_milestone: "CI flake fix"
branch: agent/orderflake
lane: next
verified: offline
evidence: "merged via queue #2995 (commit 90079fc, 2026-12-11); not verified live. Closed 2026-12-20 (backlog cleanup verify6): test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved"
owns:
  - "cmd/d2bot/unlockwire_test.go"
  - "cmd/d2bot/ladder.go"
result: "Cause: newWireRig registered the cancel cleanup before goalManager created its TempDir, so LIFO removed the dir first while the feed loop could still place orders through the manager (goals.json). Fix: manager first, cancel plus a new ladderRig.Wait join after. Not reproduced in 30 loaded runs; unproven, not verified live. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI e53059aa: TestOrderQueueWiredThroughTheOrdersPath/Paladin failed with directory not empty.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TempDir cleanup runs after the rig loops are joined
<!-- AC:END -->
