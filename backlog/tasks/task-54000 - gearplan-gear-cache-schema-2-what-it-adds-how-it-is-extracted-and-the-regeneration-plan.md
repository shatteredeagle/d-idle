---
id: TASK-54000
title: >-
  gearplan: gear cache schema 2, what it adds, how it is extracted and the
  regeneration plan
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T22:40:00Z'
updated_date: '2026-12-10T22:40:00Z'
labels:
  - ops
  - research
  - lane-bot
milestone: m-23
dependencies: []
priority: medium
card: "gearplan"
branch: agent/gearplan
lane: next
owns:
  - "docs/research/gear-cache-schema2-plan-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only. Plan for the gear cache schema-2 re-extraction: itypeb/etypeb, fallback, extraction timing (V run 1.3 s), hash neutrality, cards. Nothing verified live."
verified: offline
evidence: "merged on origin/main, commit efd07b1df (Merge agent/gearplan: gearplan: gear cache schema 2 plan (docs only)); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Consumer: the 0.1.9 stack plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc states what the gear cache is, schema 2 additions, extraction command, hash impact, migration, tests, card list
<!-- AC:END -->
