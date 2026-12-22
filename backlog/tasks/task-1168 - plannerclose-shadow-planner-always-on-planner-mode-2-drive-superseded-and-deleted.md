---
id: TASK-1168
title: >-
  plannerclose: shadow planner always on, planner mode 2 drive superseded and
  deleted
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T23:49:00Z'
updated_date: '2026-11-29T00:30:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 555000
card: "plannerclose"
lane: next
ship: on
evidence: "the planner shadow: log line once a minute (scenario agency.plan-matches-profile, d2shadow planner family)"
result: "Shadow always on, knob agency.planner retired, mode 2 drive deleted; offline tests only, NOT verified live."
owns:
  - "cmd/d2bot/"
  - "internal/agency/"
  - "internal/combat/"
  - "internal/env/"
  - "internal/shadowlog/"
  - "data/darklaunch/agency.planner.json"
  - "docs/agency.md"
  - "docs/knobs.md"
  - "tools/provingground/scenarios/"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-28: mode 2 is superseded by a future player-built combat loadout. Done when the checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 agency.planner graduated: shadow always on, knob retired (RetiredKnobs), ledger row default-on
- [x] #2 mode 2 drive path and its tests deleted (DriveOf, Fighter.Drive); table, planner, /api/hero/plan, Points line, build files kept
- [x] #3 docs/knobs.md regenerated, docs/agency.md status note
<!-- AC:END -->
