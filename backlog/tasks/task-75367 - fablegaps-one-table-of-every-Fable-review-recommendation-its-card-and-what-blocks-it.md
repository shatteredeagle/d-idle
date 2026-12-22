---
id: TASK-75367
title: >-
  fablegaps: one table of every Fable review recommendation, its card and what
  blocks it
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:03:00Z'
updated_date: '2026-12-22T14:28:00Z'
labels:
  - docs
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69225000
card: "fablegaps"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/fablegaps
lane: next
verified: U
result: "docs only, not verified live: table docs/probes/fable-gaps-2026-12-22.md (133 rows) and 14 cards filed (75352 to 75364, 75366); statuses read from origin/main and the ops repo, counts by keyword script"
evidence: "tools/preflight-local.sh and python3 -I tools/backlog/check.py clean on branch agent/fablegaps"
controls: "free: read-only table of review recommendations; no run, no hero, no measurement; every status cites a file, card or git command"
owns:
  - "docs/probes/fable-gaps-2026-12-22.md"
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-22: every Fable recommendation implemented, none half done. This card owns the table; TASK-75278 stays the tracker.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/fable-gaps-2026-12-22.md has one row per recommendation of the 2026-12-20 architecture review, the 2026-12-21 process review and its three merge-risk reviews, the five 2026-12-18 Fable reviews, the 2026-12-18 project review and the 2026-12-20 ScenarioRunner review
- [x] #2 Every row with offline work and no card points at a card filed in this branch; owner questions are listed once
<!-- AC:END -->
