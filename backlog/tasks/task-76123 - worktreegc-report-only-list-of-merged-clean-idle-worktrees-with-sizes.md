---
id: TASK-76123
title: 'worktreegc: report-only list of merged, clean, idle worktrees with sizes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:38:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69502000
card: "worktreegc"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: later
verified: U
owns:
  - "tools/worktreegc.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): about 600 worktrees exist across d2lod-wt and wg-wt, most merged and idle, using disk and slowing git. Fix: tools/worktreegc.sh lists worktrees whose branch is merged into origin/main, with a clean tree and no recent activity or process, with sizes; it NEVER deletes. Done proves: the report matches git worktree list and lists nothing dirty or unmerged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Report lists merged, clean, idle worktrees with sizes and a total
- [ ] #2 Script has no delete path; test on a fixture repo
<!-- AC:END -->
