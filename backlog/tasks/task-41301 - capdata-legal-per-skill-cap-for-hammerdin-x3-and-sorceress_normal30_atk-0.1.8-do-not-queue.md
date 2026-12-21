---
id: TASK-41301
title: "capdata: legal per-skill cap for hammerdin x3 and sorceress_normal30_atk (0.1.8, do not queue)"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T20:48:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 36902000
card: "capdata"
no_milestone: "owner cap fix for 0.1.8"
branch: agent/land019-p2
lane: later
verified: offline
evidence: "go test -p 1 -count=1 ./internal/buildlint ./internal/plandata ./internal/agency ok"
owns:
  - "internal/plandata/"
  - "internal/buildfile/"
  - "internal/buildlint/allowlist.json"
  - "internal/agency/testdata/agreement.json"
  - "internal/leveler/"
  - "internal/points/tables_test.go"
  - "internal/combat/testdata/"
  - "data/build-cap-ratchet.json"
  - "docs/plan/data/"
exclusive: []
contracts: []
result: "offline-verified: the B8 legal-cap lint and the ratchet run in CI and pass (go test ./internal/buildlint ./internal/plandata ./internal/agency ok 2026-12-20); data order, no behaviour to watch live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Data fix for decomp71 per-skill cap. Changes the effcfg hash: for 0.1.8, must NOT be queued.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B8 clean for the four tables, allowlist entries removed
- [x] #2 per-package tests pass
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: the B8 legal-cap lint and the ratchet run in CI and pass (go test ./internal/buildlint ./internal/plandata ./internal/agency ok 2026-12-20); data order, no behaviour to watch live.
