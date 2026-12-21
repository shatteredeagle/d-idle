---
id: TASK-54002
title: "capdata2: reorder the remaining plan tables to the game.exe skill cap (0.1.9, hash-changing, held)"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T03:43:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 36903000
card: "capdata2"
no_milestone: "owner cap fix for 0.1.9"
branch: agent/land019-p2
lane: later
verified: offline
evidence: "go test -p 1 -count=1 ./internal/buildlint ./internal/plandata ./internal/agency ok"
owns:
  - "internal/plandata/"
  - "internal/buildlint/allowlist.json"
  - "internal/buildfile/"
  - "data/build-cap-ratchet.json"
  - "docs/plan/data/"
  - "internal/agency/testdata/agreement.json"
  - "internal/leveler/"
  - "internal/points/tables_test.go"
  - "internal/combat/testdata/"
  - "backlog/tasks/task-41301 - capdata-legal-per-skill-cap-for-hammerdin-x3-and-sorceress_normal30_atk-0.1.8-do-not-queue.md"
exclusive: []
contracts: []
result: "offline-verified: B8 lint green on all seven tables (go test ./internal/buildlint ./internal/plandata ./internal/agency ok 2026-12-20); Amazon, Assassin, Druid and Necromancer tables are data for classes behind the class freeze, nothing to run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Stacked on agent/capdata (4 tables done there). Reorders the 7 other B8 tables by deferring overspend to the first legal level and drops their allowlist and ratchet entries.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B8 clean for 7 tables, allowlist entries removed
- [x] #2 per-package tests pass
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: B8 lint green on all seven tables (go test ./internal/buildlint ./internal/plandata ./internal/agency ok 2026-12-20); Amazon, Assassin, Druid and Necromancer tables are data for classes behind the class freeze, nothing to run live.
