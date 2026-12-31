---
id: TASK-76123
title: 'worktreegc: report-only list of merged, clean, idle worktrees with sizes'
status: Done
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
branch: agent/worktreegc
lane: later
verified: offline
result: "tools/worktreegc.sh: report-only table (size, verdict, age) of worktrees of the bot and ops repos, candidates = merged into origin/main|master, clean, idle; lane-* and lanesup protected; remove commands printed as text only; no delete path. Not verified live (run in report mode on the real repos only)."
evidence: "tools/worktreegc_test.sh on a synthetic repo: ok (merged, dirty, unmerged, busy, protected, detached, main checkout, no deletion)"
owns:
  - "tools/worktreegc.sh"
  - "tools/worktreegc_test.sh"
exclusive: []
contracts: []
updated_date: '2026-12-29 14:28'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): about 600 worktrees exist across d2lod-wt and wg-wt, most merged and idle, using disk and slowing git. Fix: tools/worktreegc.sh lists worktrees whose branch is merged into origin/main, with a clean tree and no recent activity or process, with sizes; it NEVER deletes. Done proves: the report matches git worktree list and lists nothing dirty or unmerged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Report lists merged, clean, idle worktrees with sizes and a total
- [x] #2 Script has no delete path; test on a fixture repo
<!-- AC:END -->
