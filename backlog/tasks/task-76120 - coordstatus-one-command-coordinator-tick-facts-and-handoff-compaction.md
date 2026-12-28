---
id: TASK-76120
title: 'coordstatus: one-command coordinator tick facts and handoff compaction'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:37:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69499000
card: "coordstatus"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: later
verified: U
owns:
  - "tools/coordstatus.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): each coordinator tick runs many separate commands (fetch state, mergeq list, main CI, load, labalerts); the handoff file ~/.cache/tick/coordinator-handoff.md is 484 KB because it grows by appends. Fix: tools/coordstatus.sh prints git fetch state, mergeq queued/running/last failures, main CI state, load, labalerts output and, if cheap, the open lane message count in one block; plus a compact mode that keeps the last N headings of the handoff and archives the rest. Done proves: one command replaces the tick checklist and the handoff stays under about 40 lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 coordstatus prints the tick facts in one block
- [ ] #2 handoff compaction keeps last N headings and archives the rest, with a test
<!-- AC:END -->
