---
id: TASK-1248
title: 'boardfix: card-first board, 14-day stale reaper'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:21:00Z'
updated_date: '2026-11-29T17:36:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 589000
card: "boardfix"
branch: agent/boardfix
lane: next
ship: on
evidence: tools/backlog/test_board.py and test_drift.py pass; drift.py --json on this repo shows E for TASK-28 before the triage
owns:
  - "tools/backlog/"
  - "backlog/config.yml"
  - "docs/backlog-howto.md"
  - "docs/probes/"
  - "backlog/tasks/"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
result: "Offline tools, not verified live. 1 of 32 In Progress cards moved (testerlicence to Deferred); the other 31 are under 14 days idle or merged with boxes left and are listed in docs/probes/backlog-inprogress-2026-11-29.md. config max_column_width 60 (TUI not rendered here, needs a terminal). New board.py, drift E, reap_stale.py with tests."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 In Progress triage listed in docs/probes/backlog-inprogress-2026-11-29.md
- [x] #2 backlog/config.yml max_column_width 60; tools/backlog/board.py card-first board with --json
- [x] #3 drift.py category E and reap_stale.py (dry run default) with tests; docs/backlog-howto.md updated
<!-- AC:END -->
